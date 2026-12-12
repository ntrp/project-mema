package httpapi

import (
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"media-manager/internal/library"
	"media-manager/internal/storage"
)

func TestLibraryScanGroupsOnlyMatchingAnimeNumberingSchemes(t *testing.T) {
	root := t.TempDir()
	record := storage.ActiveImportedPath{MediaItemID: uuid.New(), MatchedTitle: "The Journey", MatchedSource: "library"}
	var files []library.DiscoveredFile
	for _, name := range []string{"first.mkv", "second.mkv", "special.mkv", "unknown.mkv"} {
		files = append(files, library.DiscoveredFile{
			FileName: name, Path: name, DetectedTitle: record.MatchedTitle,
			DetectedKind: library.MediaKindAnimeSeries, EpisodeNumber: int32Ptr(123),
		})
	}
	files[2].SeasonNumber = int32Ptr(0)
	files[3].EpisodeNumber = nil
	// Older scans stored relative paths. Reconcile them with absolute imported
	// paths before comparing the actual anime episode coordinates.
	known := map[string]storage.ActiveImportedPath{
		"first.mkv": record, filepath.Join(root, "second.mkv"): record, "special.mkv": record, "unknown.mkv": record,
	}
	rows := (&Server{}).libraryScanInputs(t.Context(), root, files, known)
	assignLibraryScanDuplicateGroups(rows)
	for i, row := range rows {
		if !row.Imported || row.MediaItemID == nil || *row.MediaItemID != record.MediaItemID ||
			row.DuplicateRemovalAllowed != (i < 2) || (row.DuplicateGroupID != nil) != (i < 2) {
			t.Fatalf("incorrect duplicate classification: %+v", row)
		}
	}
	if *rows[0].DuplicateGroupID != *rows[1].DuplicateGroupID {
		t.Fatal("two imports of the same absolute episode should share a group")
	}
}

func TestLibraryScanLocalAnimeMatchPreservesAbsoluteNumber(t *testing.T) {
	store := testSettingsStore(t)
	item, err := store.CreateMediaItem(t.Context(), storage.MediaItemInput{
		Title: "Series with local numbering", Type: "serie", ContentKind: "anime", NumberingStrategy: stringPtr("manual"),
	})
	if err != nil {
		t.Fatal(err)
	}
	input := storage.LibraryScanItemInput{
		DetectedTitle: item.Title, DetectedMediaKind: "anime_series", EpisodeNumber: int32Ptr(123),
	}
	(&Server{settings: store}).applyLibraryScanMatch(t.Context(), &input)
	if input.MediaItemID == nil || *input.MediaItemID != item.ID || input.MatchSource == nil || *input.MatchSource != "library" ||
		input.SeasonNumber != nil || input.EpisodeNumber == nil || *input.EpisodeNumber != 123 || input.SelectedMetadataProviderID != nil {
		t.Fatalf("local match lost the absolute episode or requested provider metadata: %+v", input)
	}
}

func TestLibraryScanDuplicateKeyScopesSeriesMatchesToEpisodes(t *testing.T) {
	mediaID := uuid.New()
	season := int32(2)
	episode11 := int32(11)
	episode21 := int32(21)
	base := storage.LibraryScanItemInput{
		DetectedTitle:     "The Apothecary Diaries",
		DetectedMediaKind: "series",
		MediaItemID:       &mediaID,
		SeasonNumber:      &season,
	}

	first := base
	first.EpisodeNumber = &episode11
	second := base
	second.EpisodeNumber = &episode21
	if libraryScanDuplicateKey(first) == libraryScanDuplicateKey(second) {
		t.Fatal("different series episodes must not share a duplicate key")
	}
	absolute := first
	absolute.SeasonNumber = nil
	if libraryScanDuplicateKey(absolute) != "" {
		t.Fatal("ordinary series needs a season")
	}
	absolute.DetectedMediaKind = "anime_series"
	if got := libraryScanDuplicateKey(absolute); got == "" || got == libraryScanDuplicateKey(first) {
		t.Fatal("absolute and seasonal numbers must remain separate")
	}

	unknown := base
	if key := libraryScanDuplicateKey(unknown); key != "" {
		t.Fatalf("unidentified series episode duplicate key = %q, want empty", key)
	}
}
