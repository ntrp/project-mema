package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImportedFilesUseCurrentManualEpisodeNumbers(t *testing.T) {
	ctx, store := testDBStore(t)
	folder, err := store.CreateLibraryFolder(ctx, t.TempDir(), "series")
	if err != nil {
		t.Fatal(err)
	}
	input, item := animeSeriesWithSpecial(t, store, "Star Festival")
	season := item.Seasons[0]
	episode := *season.Episodes[0].ID
	input.EpisodeNumbering = []MediaEpisodeNumberingInput{{
		SeasonID: season.ID, EpisodeID: episode, ProviderName: "anidb",
		NumberingScheme: "absolute", AbsoluteNumber: int32Ptr(27),
	}}
	if _, err := store.UpdateMediaItemMetadata(ctx, item.ID, input); err != nil {
		t.Fatal(err)
	}
	stale, err := store.UpdateMediaItemOptions(ctx, item.ID, MediaItemOptionsInput{LibraryFolderID: &folder.ID})
	if err != nil {
		t.Fatal(err)
	}
	override := EpisodeNumberOverride{SeasonID: *season.ID, EpisodeID: episode, AbsoluteNumber: int32Ptr(123)}
	if _, err := store.SetEpisodeNumberOverride(ctx, item.ID, override); err != nil {
		t.Fatal(err)
	}
	verifyLink := func(path string) {
		t.Helper()
		sid, eid, err := importedFileEpisodeReference(ctx, store.queries, item.ID, path)
		if err != nil || sid == nil || *sid != *season.ID || eid == nil || *eid != episode {
			t.Fatalf("wrong episode link for %s: %v %v %v", path, sid, eid, err)
		}
	}
	record := func(snapshot MediaItem, name string, accepted bool) {
		t.Helper()
		path := filepath.Join(folder.Path, name)
		writePreviewFile(t, path)
		err := store.RecordImportedMediaFile(ctx, snapshot, path)
		if (err == nil) != accepted {
			t.Fatalf("import %q, want accepted=%v: %v", name, accepted, err)
		}
		if accepted {
			verifyLink(path)
		} else if id, err := store.ImportedMediaFileEpisodeID(ctx, item.ID, path); id != nil || err == nil {
			t.Fatalf("failed import persisted %s", path)
		}
	}
	// A stored override does not change library numbering until manual is selected.
	record(stale, "Original.S00E01.mkv", true)
	record(stale, "Inactive.E123.mkv", false)
	absolute, err := store.SelectAnimeProvider(ctx, item.ID, "numberingStrategy", nil, "manual")
	if err != nil {
		t.Fatal(err)
	}
	record(stale, "Star Festival - E123.mkv", true)
	record(stale, "Disabled.E027.mkv", false)
	record(stale, "Disabled.S00E01.mkv", false)
	other := item.Seasons[1]
	if _, err := store.SetEpisodeNumberOverride(ctx, item.ID, EpisodeNumberOverride{
		SeasonID: *other.ID, EpisodeID: *other.Episodes[0].ID, AbsoluteNumber: int32Ptr(123),
	}); err != nil {
		t.Fatal(err)
	}
	record(absolute, "Ambiguous.E123.mkv", false)
	if _, err := store.ClearEpisodeNumberOverride(ctx, item.ID, *other.ID, *other.Episodes[0].ID); err != nil {
		t.Fatal(err)
	}

	override.SeasonNumber, override.EpisodeNumber, override.AbsoluteNumber = int32Ptr(4), int32Ptr(2), nil
	seasonal, err := store.SetEpisodeNumberOverride(ctx, item.ID, override)
	if err != nil {
		t.Fatal(err)
	}
	record(absolute, "Revised.S04E02.mkv", true)
	record(absolute, "Obsolete.E123.mkv", false)
	path := filepath.Join(folder.Path, "Mislabeled.S01E01.mkv")
	writePreviewFile(t, path)
	scan, err := store.CreateLibraryScan(ctx, folder, []LibraryScanItemInput{{
		Path: path, FileName: filepath.Base(path), DetectedTitle: item.Title, DetectedMediaKind: "series",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ImportLibraryScanItem(ctx, scan.ID, scan.Items[0].ID, LibraryMatchInput{
		MediaItemID: &item.ID, MediaKind: "series", Title: item.Title, SeasonNumber: int32Ptr(4), EpisodeNumber: int32Ptr(2),
	}); err != nil {
		t.Fatal(err)
	}
	verifyLink(path)

	if _, err := store.ClearEpisodeNumberOverride(ctx, item.ID, override.SeasonID, episode); err != nil {
		t.Fatal(err)
	}
	record(seasonal, "Provider.E027.mkv", true)
	record(seasonal, "Obsolete.S04E02.mkv", false)
	verifyLink(filepath.Join(folder.Path, "Star Festival - E123.mkv"))
}

func TestRecordImportedMediaFileRecordsParsedReleaseGroupProvenance(t *testing.T) {
	ctx, store := testDBStore(t)
	item := rescanMediaItem(t, ctx, store)
	target := filepath.Join(*item.MediaFolderPath, "Scenario.Movie.2026.1080p-ARR.mkv")
	source := filepath.Join(t.TempDir(), "download.mkv")

	if err := store.RecordImportedMediaFileWithHistory(ctx, item, source, target, "hardlink"); err != nil {
		t.Fatal(err)
	}

	provenance, err := store.ListMediaComponentProvenance(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(provenance) != 1 {
		t.Fatalf("provenance = %#v", provenance)
	}
	record := provenance[0]
	if record.ComponentType != "container" || record.ReleaseGroup != "ARR" || record.ReleaseName != "Scenario.Movie.2026.1080p" {
		t.Fatalf("provenance = %#v", record)
	}
	if record.SourceFilePath == nil || *record.SourceFilePath != target {
		t.Fatalf("source file path = %#v", record.SourceFilePath)
	}
	if len(record.TransformationChain) != 1 || record.TransformationChain[0]["originalPath"] != source {
		t.Fatalf("transformation chain = %#v", record.TransformationChain)
	}
}

func TestRecordImportedMediaFileRecordsSidecars(t *testing.T) {
	ctx, store := testDBStore(t)
	item := rescanMediaItem(t, ctx, store)
	target := filepath.Join(*item.MediaFolderPath, "Scenario.Movie.2026.1080p-ARR.mkv")
	poster := filepath.Join(*item.MediaFolderPath, "Scenario.Movie.2026.1080p-ARR-poster.jpg")
	subtitle := filepath.Join(*item.MediaFolderPath, "English.srt")
	notes := filepath.Join(*item.MediaFolderPath, "notes.bin")
	for _, path := range []string{poster, subtitle, notes} {
		if err := os.WriteFile(path, []byte("sidecar"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := store.RecordImportedMediaFileWithHistory(ctx, item, "", target, "hardlink"); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.GetMediaItem(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	metadataSidecar := mediaItemSidecar(loaded.Sidecars, MediaSidecarMetadata, poster)
	if metadataSidecar == nil || metadataSidecar.Subtype == nil || *metadataSidecar.Subtype != "poster" {
		t.Fatalf("metadata sidecar not recorded: %#v", loaded.Sidecars)
	}
	if !mediaItemHasSidecar(loaded.Sidecars, MediaSidecarSubtitle, subtitle) {
		t.Fatalf("subtitle sidecar not recorded: %#v", loaded.Sidecars)
	}
	sidecar := mediaItemSidecar(loaded.Sidecars, MediaSidecarSubtitle, subtitle)
	if sidecar == nil || sidecar.LanguageID == nil || *sidecar.LanguageID != "english" {
		t.Fatalf("subtitle sidecar language not recorded: %#v", sidecar)
	}
	if sidecar.Subtype == nil || *sidecar.Subtype != "subrip" {
		t.Fatalf("subtitle sidecar subtype not recorded: %#v", sidecar)
	}
	unknownSidecar := mediaItemSidecar(loaded.Sidecars, MediaSidecarUnknown, notes)
	if unknownSidecar == nil || unknownSidecar.Subtype == nil || *unknownSidecar.Subtype != "bin" {
		t.Fatalf("unknown sidecar subtype not recorded: %#v", loaded.Sidecars)
	}
	if len(loaded.ExternalSubtitles) != 1 || loaded.ExternalSubtitles[0].LanguageID != "english" || loaded.ExternalSubtitles[0].FilePath != subtitle {
		t.Fatalf("external subtitles = %#v", loaded.ExternalSubtitles)
	}
	if loaded.ExternalSubtitles[0].RetentionMode != SubtitleRetentionExternal {
		t.Fatalf("expected imported mixed-mode subtitle to stay external, got %#v", loaded.ExternalSubtitles[0])
	}
	if !stringSliceHas(loaded.MetadataFilePaths, poster) {
		t.Fatalf("metadata paths = %#v", loaded.MetadataFilePaths)
	}
}

func TestRecordImportedMediaFileMuxesSidecarSubtitlesForEmbeddedProfile(t *testing.T) {
	ctx, store := testDBStore(t)
	item := rescanMediaItem(t, ctx, store)
	item.SubtitleMode = "embedded"
	target := filepath.Join(*item.MediaFolderPath, "Scenario.Movie.2026.1080p-ARR.mkv")
	subtitle := filepath.Join(*item.MediaFolderPath, "English.srt")
	if err := os.WriteFile(subtitle, []byte("sidecar"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := store.RecordImportedMediaFileWithHistory(ctx, item, "", target, "hardlink"); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.GetMediaItem(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.ExternalSubtitles) != 1 {
		t.Fatalf("external subtitles = %#v", loaded.ExternalSubtitles)
	}
	if loaded.ExternalSubtitles[0].RetentionMode != SubtitleRetentionMux {
		t.Fatalf("expected mux retention for embedded profile, got %#v", loaded.ExternalSubtitles[0])
	}
}

func mediaItemHasSidecar(sidecars []MediaItemSidecar, sidecarType MediaSidecarType, path string) bool {
	return mediaItemSidecar(sidecars, sidecarType, path) != nil
}

func mediaItemSidecar(sidecars []MediaItemSidecar, sidecarType MediaSidecarType, path string) *MediaItemSidecar {
	for _, sidecar := range sidecars {
		if sidecar.SidecarType == sidecarType && sidecar.FilePath == path {
			return &sidecar
		}
	}
	return nil
}

func stringSliceHas(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
