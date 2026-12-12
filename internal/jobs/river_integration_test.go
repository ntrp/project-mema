package jobs

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"media-manager/internal/downloadclients"
	"media-manager/internal/events"
	"media-manager/internal/indexers"
	"media-manager/internal/storage"
	"media-manager/internal/subtitles"
	"media-manager/internal/testdb"
)

func TestPreviewRiverWorkersWithSkippedIntegrations(t *testing.T) {
	ctx := t.Context()
	dsn := testdb.Create(t)
	if err := storage.EnsureSchema(ctx, dsn); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := EnsureSchema(ctx, pool); err != nil {
		t.Fatal(err)
	}
	store := storage.NewSettingsStore(pool)
	client, err := NewClient(pool, store, indexers.NewService(nil), downloadclients.NewService(nil),
		subtitles.NewServiceForEnvironment(nil, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	item := rssSyncMedia(t, ctx, store, "Preview")
	activity, args := riverGrabFixture(t, store, item.ID, "queued", "usenet")
	searchID, err := client.EnqueueReleaseSearch(ctx, item.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	grabID, err := client.EnqueueGrabRelease(ctx, args)
	if err != nil {
		t.Fatal(err)
	}
	updates, unsubscribe := client.river.Subscribe(river.EventKindJobCompleted, river.EventKindJobFailed)
	defer unsubscribe()
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		stopCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if err := client.Stop(stopCtx); err != nil {
			t.Error(err)
		}
	}()
	pending := map[int64]bool{searchID: true, grabID: true}
	timeout := time.After(15 * time.Second)
	for len(pending) > 0 {
		select {
		case update, ok := <-updates:
			if !ok {
				t.Fatal("worker events closed before both jobs finished")
			}
			if update.Kind != river.EventKindJobCompleted {
				t.Fatalf("unexpected failure for %s: %v", update.Job.Kind, update.Job.Errors)
			}
			delete(pending, update.Job.ID)
		case <-timeout:
			t.Fatalf("jobs still pending: %v", pending)
		}
	}

	results, err := store.ListReleaseSearchResults(ctx, item.ID)
	if err != nil || len(results.Releases) != 0 || len(results.Errors) != 1 ||
		!strings.Contains(results.Errors[0], "No eligible indexer") {
		t.Fatalf("release results = %#v, err = %v", results, err)
	}
	assertGrabFailure(t, store, activity.ID, "No enabled download client is configured")
}

func TestRiverGrabReleaseOutcomes(t *testing.T) {
	for _, tt := range []struct {
		name, status, protocol, wantStatus, wantFailure string
	}{
		{"cancelled", "cancelled", "usenet", "cancelled", ""},
		{"wrong protocol", "queued", "torrent", "failed", "No enabled torrent download client is configured"},
		{"rejected", "queued", "usenet", "failed", "download rejected"},
		{"accepted", "queued", "usenet", "grabbed", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, store := jobsTestStore(t)
			item := rssSyncMedia(t, ctx, store, "Preview")
			server := rssSyncSAB(t, tt.name != "rejected")
			rssSyncDownloadClient(t, ctx, store, server)
			activity, args := riverGrabFixture(t, store, item.ID, tt.status, tt.protocol)
			worker := GrabReleaseWorker{
				settings: store, events: events.NewBroker(), downloadClients: downloadclients.NewService(server.Client()),
			}
			if err := worker.Work(ctx, riverFixtureJob(1, args)); err != nil {
				t.Fatal(err)
			}
			if tt.wantFailure != "" {
				assertGrabFailure(t, store, activity.ID, tt.wantFailure)
				return
			}
			updated, err := store.GetDownloadActivity(ctx, activity.ID)
			if err != nil || updated.Status != tt.wantStatus || updated.Error != nil {
				t.Fatalf("activity = %#v, err = %v", updated, err)
			}
			if tt.wantStatus == "grabbed" && (updated.DownloadID == nil || *updated.DownloadID != "nzo-wanted") {
				t.Fatalf("missing client download ID: %#v", updated)
			}
			if tt.wantStatus == "cancelled" && updated.DownloadID != nil {
				t.Fatal("cancelled download was sent to the client")
			}
		})
	}
}

func TestRiverWorkersDiscardInvalidReferences(t *testing.T) {
	ctx, store := jobsTestStore(t)
	search := ReleaseSearchWorker{settings: store}
	grab := GrabReleaseWorker{settings: store}
	for i, id := range []string{"invalid", uuid.NewString()} {
		searchJob := riverFixtureJob(int64(i*2+1), ReleaseSearchArgs{MediaItemID: id})
		grabJob := riverFixtureJob(int64(i*2+2), GrabReleaseArgs{ActivityID: id})
		if search.Work(ctx, searchJob) == nil || grab.Work(ctx, grabJob) == nil {
			t.Fatalf("worker accepted invalid reference %q", id)
		}
		for _, jobID := range []int64{searchJob.ID, grabJob.ID} {
			record, err := store.GetSystemJobExecution(ctx, jobID)
			if err != nil || record.Status != "discarded" {
				t.Fatalf("execution %d = %#v, err = %v", jobID, record, err)
			}
		}
	}
}

func riverFixtureJob[A river.JobArgs](id int64, args A) *river.Job[A] {
	return &river.Job[A]{JobRow: &rivertype.JobRow{ID: id, Kind: args.Kind()}, Args: args}
}

func riverGrabFixture(t *testing.T, store *storage.SettingsStore, mediaID uuid.UUID, status, protocol string) (storage.DownloadActivity, GrabReleaseArgs) {
	t.Helper()
	activity, err := store.CreateDownloadActivity(t.Context(), storage.DownloadActivityInput{
		MediaItemID: mediaID, ReleaseTitle: "Preview.2026", IndexerName: "Fixture", IndexerProtocol: protocol,
		DownloadClientName: "RSS SAB", DownloadURL: "https://indexer.test/download/preview", Status: status,
	})
	if err != nil {
		t.Fatal(err)
	}
	return activity, GrabReleaseArgs{
		ActivityID: activity.ID.String(), MediaItemID: mediaID.String(), Title: activity.ReleaseTitle,
		DownloadURL: activity.DownloadURL, IndexerName: activity.IndexerName, Protocol: activity.IndexerProtocol,
	}
}

func assertGrabFailure(t *testing.T, store *storage.SettingsStore, id uuid.UUID, message string) {
	t.Helper()
	activity, err := store.GetDownloadActivity(t.Context(), id)
	if err != nil || activity.Status != "failed" || activity.Error == nil || *activity.Error != message ||
		activity.FailureType == nil || *activity.FailureType != "download" {
		t.Fatalf("expected download failure %q, got %#v, err = %v", message, activity, err)
	}
	blocks, err := store.ListReleaseBlocklist(t.Context())
	if err != nil || len(blocks) != 1 || blocks[0].Reason != message || blocks[0].MediaItemID != activity.MediaItemID {
		t.Fatalf("blocklist = %#v, err = %v", blocks, err)
	}
}
