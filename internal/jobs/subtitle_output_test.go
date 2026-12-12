package jobs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"media-manager/internal/storage"
	"media-manager/internal/subtitles"
	"media-manager/internal/targets"
)

func bitmapSubtitleItem(path string) storage.MediaItem {
	return storage.MediaItem{
		ID: uuid.New(), Monitored: true, FilePaths: []string{path}, SubtitleMode: "external",
		SubtitleTargets: []storage.MediaProfileSubtitleTarget{{LanguageID: "english", Formats: []string{"srt"}}},
		FileFacts: []storage.MediaFileFact{{
			ID: uuid.New(), FilePath: path, Tracks: []storage.MediaFileTrackFact{{
				ID: uuid.New(), TrackType: "subtitle", FilePath: path, LanguageID: stringPtr("eng"), Codec: stringPtr("hdmv_pgs_subtitle"),
			}},
		}},
	}
}

func TestBitmapSubtitleBlocksAutomaticAndDirectJobs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "movie.mkv")
	item := bitmapSubtitleItem(path)
	for _, mode := range []string{"external", "mixed", "embedded"} {
		item.SubtitleMode = mode
		n, err := enqueueSubtitleFulfillmentJobs(t.Context(), nil, nil, func(_ context.Context, operation string, args FulfillmentActionArgs) (int64, error) {
			t.Fatalf("unexpected %s for %v", operation, args)
			return 0, nil
		}, item)
		if n != 0 || err != nil {
			t.Fatalf("%s queued %d jobs: %v", mode, n, err)
		}
	}
	args := FulfillmentActionArgs{FilePath: path, LanguageID: "english"}
	for _, operation := range []targets.OperationType{targets.OperationSubtitleExtraction, targets.OperationSubtitleConversion, targets.OperationSubtitleEmbed} {
		if operation == targets.OperationSubtitleEmbed {
			item.ExternalSubtitles = []storage.MediaItemSubtitle{{FilePath: filepath.Join(dir, "movie.eng.sup"), LanguageID: "eng", Format: "subrip"}}
		}
		err := executeSubtitleFulfillmentOperation(t.Context(), nil, nil, operation, item, args)
		if err == nil || !strings.Contains(err.Error(), "OCR") {
			t.Fatalf("%s: %v", operation, err)
		}
	}
	err := executeSubtitleFulfillmentOperation(t.Context(), nil, nil, targets.OperationSubtitleConversion, item, args)
	if err == nil || !strings.Contains(err.Error(), "OCR") {
		t.Fatalf("sidecar conversion: %v", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected output: %v, %v", entries, err)
	}
}

func TestBitmapSubtitleSearchUsesAvailableFormat(t *testing.T) {
	path := "/media/movie.mkv"
	item := bitmapSubtitleItem(path)
	item.SubtitleMode = "mixed"
	item.ComponentSources = []storage.MediaComponentSource{{StreamInventory: `{"streams":[{"type":"subtitle","language":"english","codec":"hdmv_pgs_subtitle"}]}`}}
	item.Sidecars = []storage.MediaItemSidecar{{FilePath: "/media/movie.eng.sup", MediaFilePath: path, SidecarType: storage.MediaSidecarSubtitle, LanguageID: stringPtr("eng")}}
	item.ExternalSubtitles = []storage.MediaItemSubtitle{{FilePath: "/media/movie.eng.pgs", LanguageID: "english"}}
	for _, mode := range []string{"mixed", "external", "embedded"} {
		item.SubtitleMode = mode
		for _, test := range []struct {
			format     string
			wantSearch bool
		}{{"vtt", true}, {"sup", false}} {
			item.SubtitleTargets[0].Formats = []string{test.format}
			_, ok := subtitleSearchRequest(item, SubtitleSearchArgs{LanguageID: "eng"})
			if ok != test.wantSearch || (len(subtitleSearchRequestsForItem(item)) > 0) != ok {
				t.Fatalf("mode %s format %s search=%v", mode, test.format, ok)
			}
		}
	}
}

func TestSubtitleDownloadRejectsBitmapBeforePublishing(t *testing.T) {
	dir := t.TempDir()
	request := subtitles.SearchRequest{FilePath: filepath.Join(dir, "movie.mkv"), LanguageID: "english"}
	item := bitmapSubtitleItem(request.FilePath)
	for _, source := range []string{"sup", "pgs", "hdmv_pgs_subtitle", "srt"} {
		content := []byte("PG\x00\x00\x00\x00\x00\x00\x00\x00\x16\x00\x01x")
		artifact, err := writeSubtitleFile(item, request, content, source)
		if err == nil || !strings.Contains(err.Error(), "OCR") || artifact.Path != "" {
			t.Fatalf("source %q artifact=%#v error=%v", source, artifact, err)
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected output: %v %v", entries, err)
	}
	item.SubtitleTargets[0].Formats = []string{"pgs", "webvtt"}
	artifact, err := writeSubtitleFile(item, request, []byte("1\n00:00:01,000 --> 00:00:02,000\nHello\n"), "srt")
	if err != nil || artifact.Format != "vtt" {
		t.Fatalf("text alternative: %v %v", artifact, err)
	}
	if content, err := os.ReadFile(artifact.Path); err != nil || !strings.HasPrefix(string(content), "WEBVTT") {
		t.Fatalf("text output %q, %v", content, err)
	}
}

func TestSubtitleExtractFailurePreservesExistingOutput(t *testing.T) {
	dir := t.TempDir()
	writeRunnerTool(t, dir, "ffmpeg", "for output do :; done\nprintf partial > \"$output\"\nexit 1\n")
	t.Setenv("PATH", dir)
	path := filepath.Join(dir, "movie.english.srt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runSubtitleExtractCommand(t.Context(), filepath.Join(dir, "movie.mkv"), 0, path); err == nil {
		t.Fatal("expected tool error")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "original" {
		t.Fatalf("output %q, %v", data, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 2 {
		t.Fatalf("left temporary file: %v %v", entries, err)
	}
}

func TestSubtitleExtractCopiesCompatibleBitmap(t *testing.T) {
	ctx, store := jobsTestStore(t)
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	writeRunnerTool(t, dir, "ffmpeg", fmt.Sprintf("printf '%%s\\n' \"$@\" > %q\nfor output do :; done\nprintf PG > \"$output\"\n", argsFile))
	t.Setenv("PATH", dir)
	saved, err := store.CreateMediaItem(ctx, storage.MediaItemInput{Type: "movie", Title: "Test Movie", Monitored: true})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "movie.mkv")
	item := bitmapSubtitleItem(path)
	item.ID = saved.ID
	item.SubtitleTargets[0].Formats = []string{"srt", "sup"}
	args := FulfillmentActionArgs{FilePath: path, LanguageID: "english"}
	if err := executeSubtitleFulfillmentOperation(ctx, store, nil, targets.OperationSubtitleExtraction, item, args); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(argsFile)
	if err != nil || !hasArgPair(strings.Split(string(data), "\n"), "-c:s", "copy") {
		t.Fatalf("expected stream copy: %q, %v", data, err)
	}
	records, err := store.ListMediaItemSubtitles(ctx, saved.ID)
	if err != nil || len(records) != 1 || records[0].Format != "pgs" || filepath.Ext(records[0].FilePath) != ".sup" {
		t.Fatalf("records %#v err=%v", records, err)
	}
	content, err := os.ReadFile(records[0].FilePath)
	if err != nil || string(content) != "PG" {
		t.Fatalf("bitmap output %q err=%v", content, err)
	}
}

func TestSubtitleSearchWorkersSkipSatisfiedOrMissingFile(t *testing.T) {
	ctx, store := jobsTestStore(t)
	item, err := store.CreateMediaItem(ctx, storage.MediaItemInput{Type: "movie", Title: "No files", Monitored: true})
	if err != nil {
		t.Fatal(err)
	}
	service := subtitles.NewService(nil)
	search := SubtitleSearchWorker{settings: store, subtitles: service}
	retry := SubtitleRetryWorker{settings: store, subtitles: service}
	args := SubtitleSearchArgs{MediaItemID: item.ID.String()}
	if err := search.Work(ctx, &river.Job[SubtitleSearchArgs]{JobRow: &rivertype.JobRow{ID: 1, Kind: args.Kind()}, Args: args}); err != nil {
		t.Fatal(err)
	}
	if err := retry.Work(ctx, &river.Job[SubtitleRetryArgs]{JobRow: &rivertype.JobRow{ID: 2, Kind: SubtitleRetryArgs{}.Kind()}}); err != nil {
		t.Fatal(err)
	}
	if records, err := store.ListMediaItemSubtitles(ctx, item.ID); err != nil || len(records) != 0 {
		t.Fatalf("records %#v err=%v", records, err)
	}
}

func TestSubtitleWorkerUsesCompatibleTextWhenBitmapAlsoExists(t *testing.T) {
	ctx, store := jobsTestStore(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "movie.mkv")
	saved, err := store.CreateMediaItem(ctx, storage.MediaItemInput{Type: "movie", Title: "Test Movie", Monitored: true})
	if err != nil {
		t.Fatal(err)
	}
	item := bitmapSubtitleItem(path)
	item.ID = saved.ID
	item.SubtitleTargets[0].Formats = []string{"webvtt"}
	args := FulfillmentActionArgs{FilePath: path, LanguageID: "english"}
	bitmap := storage.MediaItemSubtitle{
		ID: uuid.New(), LanguageID: "english", FilePath: filepath.Join(dir, "movie.eng.sup"), Format: "pgs", Selected: true,
	}
	item.ExternalSubtitles = []storage.MediaItemSubtitle{bitmap}
	sidecar := storage.MediaItemSidecar{
		ID: uuid.New(), FilePath: filepath.Join(dir, "movie.eng.srt"), MediaFilePath: path,
		SidecarType: storage.MediaSidecarSubtitle, LanguageID: stringPtr("eng"), Format: stringPtr("srt"),
	}
	item.Sidecars = []storage.MediaItemSidecar{sidecar}
	if err := os.WriteFile(sidecar.FilePath, []byte("1\n00:00:01,000 --> 00:00:02,000\nHello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := executeSubtitleFulfillmentOperation(ctx, store, nil, targets.OperationSubtitleConversion, item, args); err != nil {
		t.Fatal(err)
	}
	records, err := store.ListMediaItemSubtitles(ctx, saved.ID)
	if err != nil || len(records) != 1 || records[0].Format != "vtt" {
		t.Fatalf("records %#v err=%v", records, err)
	}
	content, err := os.ReadFile(records[0].FilePath)
	if err != nil || !strings.HasPrefix(string(content), "WEBVTT") || !strings.Contains(string(content), "Hello") {
		t.Fatalf("subtitle output %q err=%v", content, err)
	}
	args.OtherFileID = bitmap.ID.String()
	if err := executeSubtitleFulfillmentOperation(ctx, store, nil, targets.OperationSubtitleConversion, item, args); err == nil || !strings.Contains(err.Error(), "OCR") {
		t.Fatalf("expected explicit bitmap choice to fail: %v", err)
	}
	args.OtherFileID = uuid.NewString()
	if err := executeSubtitleFulfillmentOperation(ctx, store, nil, targets.OperationSubtitleConversion, item, args); err == nil || !strings.Contains(err.Error(), "sidecar not found") {
		t.Fatalf("unexpected missing sidecar result: %v", err)
	}
}

func TestSubtitleExtractionUsesCompatibleTrack(t *testing.T) {
	item := bitmapSubtitleItem("/movie.mkv")
	fact := &item.FileFacts[0]
	text := fact.Tracks[0]
	text.ID = uuid.New()
	text.Codec = stringPtr("ass")
	fact.Tracks = append(fact.Tracks, text)
	args := FulfillmentActionArgs{FilePath: fact.FilePath, LanguageID: "english"}
	selected, ok := subtitleTrackCandidate(item, args)
	if !ok || selected.ID != text.ID || subtitleOrdinal(item, selected) != 1 {
		t.Fatalf("expected second, convertible track, got %#v", selected)
	}
	args.TrackID = fact.Tracks[0].ID.String()
	if err := executeSubtitleFulfillmentOperation(t.Context(), nil, nil, targets.OperationSubtitleExtraction, item, args); err == nil || !strings.Contains(err.Error(), "OCR") {
		t.Fatalf("expected explicit blocked choice to fail: %v", err)
	}
}

func TestSubtitleWorkerSkipsAnUnconvertibleExternalBitmapForEmbeddedText(t *testing.T) {
	ctx, store := jobsTestStore(t)
	dir := t.TempDir()
	writeRunnerTool(t, dir, "ffmpeg", "for output do :; done\nprintf converted > \"$output\"\n")
	t.Setenv("PATH", dir)
	saved, err := store.CreateMediaItem(ctx, storage.MediaItemInput{Type: "movie", Title: "Test Movie", Monitored: true})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "movie.mkv")
	item := bitmapSubtitleItem(path)
	item.ID = saved.ID
	item.SubtitleMode = "mixed"
	item.FileFacts[0].Tracks[0].Codec = stringPtr("ass")
	item.ExternalSubtitles = []storage.MediaItemSubtitle{{
		FilePath: filepath.Join(dir, "movie.eng.sup"), LanguageID: "english", Format: "pgs", Selected: true,
	}}
	args := FulfillmentActionArgs{FilePath: path, LanguageID: "english"}
	if err := executeSubtitleFulfillmentOperation(ctx, store, nil, targets.OperationSubtitleConversion, item, args); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "movie.english.srt")); err != nil || string(data) != "converted" {
		t.Fatalf("expected embedded text conversion: %q, %v", data, err)
	}
}
