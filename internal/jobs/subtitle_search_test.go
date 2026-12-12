package jobs

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"media-manager/internal/storage"
	"media-manager/internal/subtitles"
	"media-manager/internal/testmocks"
)

func TestSubtitleSearchRequestBuildsEpisodeContext(t *testing.T) {
	year := int32(2026)
	item := storage.MediaItem{
		ID:           uuid.New(),
		Type:         "serie",
		Title:        "Scenario Series",
		Year:         &year,
		FilePaths:    []string{"/library/Scenario.Series.S01E02.mkv"},
		SubtitleMode: "mixed",
		SubtitleTargets: []storage.MediaProfileSubtitleTarget{
			{LanguageID: "english"},
		},
	}

	request, ok := subtitleSearchRequest(item, SubtitleSearchArgs{})

	if !ok {
		t.Fatal("expected subtitle search request")
	}
	if request.Title != "Scenario Series" || request.LanguageID != "english" {
		t.Fatalf("request = %#v", request)
	}
	if request.SeasonNumber == nil || *request.SeasonNumber != 1 {
		t.Fatalf("season = %#v", request.SeasonNumber)
	}
	if request.EpisodeNumber == nil || *request.EpisodeNumber != 2 {
		t.Fatalf("episode = %#v", request.EpisodeNumber)
	}
}

func TestSubtitleSearchRequestIncludesProviderCoreContext(t *testing.T) {
	size := int64(128)
	item := storage.MediaItem{
		ID:           uuid.New(),
		Type:         "serie",
		Title:        "Context Series",
		Monitored:    true,
		FilePaths:    []string{"/library/Context.Series.S01E02.mkv"},
		SubtitleMode: "mixed",
		SubtitleTargets: []storage.MediaProfileSubtitleTarget{
			{LanguageID: "english"},
		},
		ProviderMappings: []storage.MediaProviderMapping{
			{ProviderName: "imdb", ExternalID: "tt1234567", EntityType: "media"},
			{ProviderName: "anidb", ExternalID: "999", EntityType: "episode"},
		},
		EpisodeNumbering: []storage.MediaEpisodeNumbering{{
			EpisodeID: uuid.New(), ProviderName: "anidb", NumberingScheme: "absolute", AbsoluteNumber: int32Ptr(12),
		}},
		FileFacts: []storage.MediaFileFact{{FilePath: "/library/Context.Series.S01E02.mkv", SizeBytes: &size}},
	}
	request, ok := subtitleSearchRequest(item, SubtitleSearchArgs{LanguageID: "english"})
	if !ok {
		t.Fatal("expected request")
	}
	if request.MediaContext.ExternalIDs["imdb"] != "tt1234567" {
		t.Fatalf("external IDs = %#v", request.MediaContext.ExternalIDs)
	}
	if request.MediaContext.EpisodeExternalIDs["anidb"] != "999" {
		t.Fatalf("episode IDs = %#v", request.MediaContext.EpisodeExternalIDs)
	}
	if request.MediaContext.File.SizeBytes != 128 || request.MediaContext.File.Extension != "mkv" {
		t.Fatalf("file context = %#v", request.MediaContext.File)
	}
	if len(request.MediaContext.EpisodeNumbering) != 1 || *request.MediaContext.EpisodeNumbering[0].AbsoluteNumber != 12 {
		t.Fatalf("numbering = %#v", request.MediaContext.EpisodeNumbering)
	}
}

func TestSubtitleRecordMuxesProviderSubtitle(t *testing.T) {
	for _, mode := range []string{"embedded", "mixed"} {
		record := subtitleRecord(
			storage.MediaItem{ID: uuid.New(), SubtitleMode: mode},
			storage.SubtitleProvider{ID: uuid.New(), Name: "Scenario Subtitles"},
			subtitles.Candidate{Format: "srt"},
			subtitles.SearchRequest{LanguageID: "english"},
			subtitleArtifact{Path: "/library/Scenario.Movie.english.srt", Format: "srt"},
			"",
		)
		if record.RetentionMode != storage.SubtitleRetentionMux {
			t.Fatalf("expected mux retention for %s profile, got %#v", mode, record.RetentionMode)
		}
	}
}

func TestSubtitleJobsSkipStoredDevelopmentFixtureInProduction(t *testing.T) {
	ctx, store := jobsTestStore(t)
	item, provider := testmocks.SubtitleMedia(t, store, "vtt")
	svc := subtitles.NewService(nil)
	results, logs, err := SearchManualSubtitles(ctx, store, svc, item, item.Title, "english", item.FilePaths[0])
	if err != nil || len(results) != 0 || !strings.Contains(strings.Join(logs, " "), "Skipping Mock Subtitles") {
		t.Fatalf("manual search results=%v logs=%v err=%v", results, logs, err)
	}
	input := ManualSubtitleGrabInput{ProviderID: provider.ID, FilePath: item.FilePaths[0], LanguageID: "english"}
	if err := GrabManualSubtitle(ctx, store, svc, item, input); err == nil || !strings.Contains(err.Error(), "cannot run") {
		t.Fatalf("manual download error=%v", err)
	}
	if _, _, err := bestSubtitleCandidate(ctx, store, svc, subtitles.SearchRequest{LanguageID: "english"}); err == nil || !strings.Contains(err.Error(), "skipped") {
		t.Fatalf("automatic search error=%v", err)
	}
}

func TestSubtitleSearchDownloadsAndRecordsSubtitle(t *testing.T) {
	ctx, store := jobsTestStore(t)
	item, _ := testmocks.SubtitleMedia(t, store, "")
	svc := subtitles.NewService(testmocks.SubtitleProviderClient(t, http.StatusOK))
	err := subtitleSearchDownload(ctx, store, svc, nil, item, SubtitleSearchArgs{LanguageID: "english"})

	if err != nil {
		t.Fatalf("subtitleSearchDownload returned error: %v", err)
	}
	subtitlePath := filepath.Join(filepath.Dir(item.FilePaths[0]), "Scenario.Movie.2026.english.srt")
	content, err := os.ReadFile(subtitlePath)
	if err != nil {
		t.Fatalf("read subtitle: %v", err)
	}
	if string(content) != "1\n00:00:00,000 --> 00:00:01,000\nScenario\n" {
		t.Fatalf("subtitle content = %q", content)
	}
	records, err := store.ListMediaItemSubtitles(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].LanguageID != "english" || records[0].FilePath != subtitlePath {
		t.Fatalf("records = %#v", records)
	}
	events, err := store.ListSystemEvents(ctx, 20, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasSystemEvent(events, "Subtitle downloaded") {
		t.Fatalf("events = %#v", events)
	}
}

func TestSubtitleSearchConvertsDownloadedSubtitleToTargetFormat(t *testing.T) {
	ctx, store := jobsTestStore(t)
	item, _ := testmocks.SubtitleMedia(t, store, "")
	item.SubtitleTargets[0].Formats = []string{"vtt"}
	svc := subtitles.NewService(testmocks.SubtitleProviderClient(t, http.StatusOK))
	err := subtitleSearchDownload(ctx, store, svc, nil, item, SubtitleSearchArgs{LanguageID: "english"})

	if err != nil {
		t.Fatalf("subtitleSearchDownload returned error: %v", err)
	}
	subtitlePath := filepath.Join(filepath.Dir(item.FilePaths[0]), "Scenario.Movie.2026.english.vtt")
	content, err := os.ReadFile(subtitlePath)
	if err != nil {
		t.Fatalf("read subtitle: %v", err)
	}
	if !strings.HasPrefix(string(content), "WEBVTT") {
		t.Fatalf("subtitle content = %q", content)
	}
	records, err := store.ListMediaItemSubtitles(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Format != "vtt" || records[0].FilePath != subtitlePath {
		t.Fatalf("records = %#v", records)
	}
}

func TestSubtitleSearchDownloadsMockProviderSubtitle(t *testing.T) {
	ctx, store := jobsTestStore(t)
	item, _ := testmocks.SubtitleMedia(t, store, "vtt")
	svc := subtitles.NewServiceForEnvironment(nil, true)
	err := subtitleSearchDownload(ctx, store, svc, nil, item, SubtitleSearchArgs{LanguageID: "english"})

	if err != nil {
		t.Fatalf("subtitleSearchDownload returned error: %v", err)
	}
	subtitlePath := filepath.Join(filepath.Dir(item.FilePaths[0]), "Scenario.Movie.2026.english.vtt")
	content, err := os.ReadFile(subtitlePath)
	if err != nil {
		t.Fatalf("read subtitle: %v", err)
	}
	if !strings.Contains(string(content), "00:00:03.000 --> 00:00:04.000\nmock") {
		t.Fatalf("subtitle content = %q", content)
	}
}

func TestManualSubtitleSearchReturnsMockProviderCandidate(t *testing.T) {
	ctx, store := jobsTestStore(t)
	item, provider := testmocks.SubtitleMedia(t, store, "srt")
	mediaPath := item.FilePaths[0]
	svc := subtitles.NewServiceForEnvironment(nil, true)
	results, logs, err := SearchManualSubtitles(ctx, store, svc, item, "Scenario Movie", "english", mediaPath)

	if err != nil {
		t.Fatalf("SearchManualSubtitles returned error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %#v logs = %#v", results, logs)
	}
	result := results[0]
	if result.Provider.ID != provider.ID || result.Protocol != "HTTP" || result.Candidate.Format != "subrip" {
		t.Fatalf("result = %#v", result)
	}
	if result.Match.Severity != "success" || !strings.Contains(result.Match.Details[0], "english") {
		t.Fatalf("match = %#v", result.Match)
	}
}

func TestManualSubtitleGrabDownloadsSelectedMockCandidate(t *testing.T) {
	ctx, store := jobsTestStore(t)
	item, provider := testmocks.SubtitleMedia(t, store, "vtt")
	mediaPath := item.FilePaths[0]
	svc := subtitles.NewServiceForEnvironment(nil, true)
	err := GrabManualSubtitle(ctx, store, svc, item, ManualSubtitleGrabInput{
		ProviderID: provider.ID,
		FilePath:   mediaPath,
		LanguageID: "english",
		Title:      "Scenario Movie",
		Format:     "vtt",
	})

	if err != nil {
		t.Fatalf("GrabManualSubtitle returned error: %v", err)
	}
	subtitlePath := filepath.Join(filepath.Dir(item.FilePaths[0]), "Scenario.Movie.2026.english.vtt")
	content, err := os.ReadFile(subtitlePath)
	if err != nil {
		t.Fatalf("read subtitle: %v", err)
	}
	if !strings.Contains(string(content), "00:00:03.000 --> 00:00:04.000\nmock") {
		t.Fatalf("subtitle content = %q", content)
	}
	records, err := store.ListMediaItemSubtitles(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].ProviderID == nil || *records[0].ProviderID != provider.ID || records[0].FilePath != subtitlePath {
		t.Fatalf("records = %#v", records)
	}
}

func TestSubtitleSearchRejectsUnsupportedBitmapTargetFormat(t *testing.T) {
	ctx, store := jobsTestStore(t)
	item, _ := testmocks.SubtitleMedia(t, store, "")
	item.SubtitleTargets[0].Formats = []string{"pgs"}
	svc := subtitles.NewService(testmocks.SubtitleProviderClient(t, http.StatusOK))
	err := subtitleSearchDownload(ctx, store, svc, nil, item, SubtitleSearchArgs{LanguageID: "english"})

	if err == nil || !strings.Contains(err.Error(), "pgs") {
		t.Fatalf("expected pgs conversion error, got %v", err)
	}
}

func TestSubtitleSearchProviderFailureSurfacesEvent(t *testing.T) {
	ctx, store := jobsTestStore(t)
	item, _ := testmocks.SubtitleMedia(t, store, "")
	svc := subtitles.NewService(testmocks.SubtitleProviderClient(t, http.StatusBadGateway))
	err := subtitleSearchDownload(ctx, store, svc, nil, item, SubtitleSearchArgs{LanguageID: "english"})

	if err == nil {
		t.Fatal("expected provider failure")
	}
	events, err := store.ListSystemEvents(ctx, 20, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasSystemEvent(events, "Subtitle search failed") {
		t.Fatalf("events = %#v", events)
	}
}

func hasSystemEvent(events []storage.SystemEvent, message string) bool {
	for _, event := range events {
		if event.Message == message {
			return true
		}
	}
	return false
}
