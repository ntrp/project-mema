package imports

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"media-manager/internal/storage"
	"media-manager/internal/testdb"
)

func TestAutomaticImportSkipsManualLibraryFolder(t *testing.T) {
	ctx := context.Background()
	databaseURL := testdb.Create(t)
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := storage.EnsureSchema(ctx, databaseURL); err != nil {
		t.Fatal(err)
	}
	store := storage.NewSettingsStore(pool)
	folder, err := store.CreateLibraryFolderWithManual(ctx, t.TempDir(), "movie", true)
	if err != nil {
		t.Fatal(err)
	}
	item, err := store.CreateMediaItem(ctx, storage.MediaItemInput{
		Type: "movie", Title: "Manual Movie", Monitored: true, LibraryFolderID: &folder.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = NewService(store).ImportCompletedDownload(ctx, storage.DownloadActivity{
		ID: uuid.New(), MediaItemID: item.ID,
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "only allows manual operations") {
		t.Fatalf("automatic import error = %v", err)
	}
}

func TestAnimeManualImportUsesEffectiveNumberAndKeepsEpisodeIdentity(t *testing.T) {
	store := importTestStore(t)
	root := t.TempDir()
	folder := createImportFolder(t, store, filepath.Join(root, "library"))
	strategy := "manual"
	item := createImportMediaItem(t, store, storage.MediaItemInput{
		Type: "serie", ContentKind: "anime", Title: "Cloud", NumberingStrategy: &strategy, Monitored: true, LibraryFolderID: &folder.ID,
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{Seasons: []storage.MediaSeason{{
			Name: "Specials", SeasonNumber: 0, Episodes: []storage.MediaEpisode{{Name: "OVA", EpisodeNumber: 1}},
		}}},
	})
	season := item.Seasons[0]
	episode := season.Episodes[0]
	override := storage.EpisodeNumberOverride{SeasonID: *season.ID, EpisodeID: *episode.ID, AbsoluteNumber: int32Ptr(1045)}
	ctx := t.Context()
	if _, err := store.SetEpisodeNumberOverride(ctx, item.ID, override); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "source.mkv")
	if err := os.WriteFile(source, []byte("video"), 0600); err != nil {
		t.Fatal(err)
	}
	input := ManualImportInput{SourcePath: source, SeasonNumber: int32Ptr(0), EpisodeNumber: int32Ptr(1), EpisodeTitle: "OVA"}
	err := NewService(store).ImportManualDownload(ctx, storage.DownloadActivity{ID: uuid.New(), MediaItemID: item.ID}, input)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := store.GetMediaItem(ctx, item.ID)
	if err != nil || len(imported.FilePaths) != 1 || filepath.Base(imported.FilePaths[0]) != "Cloud - E1045 - OVA.mkv" {
		t.Fatalf("imported %v, %v", imported.FilePaths, err)
	}
	id, err := store.ImportedMediaFileEpisodeID(ctx, item.ID, imported.FilePaths[0])
	if err != nil || id == nil || *id != *episode.ID {
		t.Fatalf("linked to %v, %v", id, err)
	}
	override.AbsoluteNumber = nil
	override.SeasonNumber, override.EpisodeNumber = int32Ptr(3), int32Ptr(8)
	item, err = store.SetEpisodeNumberOverride(ctx, item.ID, override)
	if err != nil {
		t.Fatal(err)
	}
	name, err := manualTargetFileName(item, input, source)
	if err != nil || name != "Cloud - S03E08 - OVA.mkv" {
		t.Fatalf("seasonal import %q, %v", name, err)
	}
	item, err = store.ClearEpisodeNumberOverride(ctx, item.ID, *season.ID, *episode.ID)
	if err != nil {
		t.Fatal(err)
	}
	item.EpisodeNumbering = []storage.MediaEpisodeNumbering{{ProviderName: "anidb", EpisodeID: *episode.ID, NumberingScheme: "absolute", AbsoluteNumber: int32Ptr(27)}}
	name, err = manualTargetFileName(item, input, source)
	if err != nil || name != "Cloud - E027 - OVA.mkv" {
		t.Fatalf("provider fallback %q, %v", name, err)
	}
	input.SeasonNumber = nil
	input.EpisodeNumber = int32Ptr(1045)
	if _, err := manualTargetFileName(item, input, source); err == nil {
		t.Fatal("obsolete number still accepted")
	}
}
