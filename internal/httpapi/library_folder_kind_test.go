package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func TestLibraryMatchInputKeepsManualAnimeCoordinates(t *testing.T) {
	id := uuid.New()
	base := LibraryScanItemMatchRequest{
		MediaItemId: &id, Title: "  Blue Journey  ", MediaKind: LibraryMediaKindAnimeSeries,
		QualityProfileId: "  any  ", MonitorMode: AllEpisodes, MinimumAvailability: Released,
		EpisodeNumber: int32Ptr(123),
	}
	for _, season := range []*int32{nil, int32Ptr(0), int32Ptr(4)} {
		request := base
		request.SeasonNumber = season
		got, ok := libraryMatchInput(httptest.NewRecorder(), request)
		if !ok || got.MediaItemID == nil || *got.MediaItemID != id || got.MediaKind != "anime_series" ||
			got.Title != "Blue Journey" || got.QualityProfileID != "any" || got.EpisodeNumber == nil ||
			*got.EpisodeNumber != 123 || (got.SeasonNumber == nil) != (season == nil) ||
			(season != nil && *got.SeasonNumber != *season) {
			t.Fatalf("lost imported anime coordinates: %+v", got)
		}
	}
	for _, tc := range []struct {
		name   string
		code   string
		change func(*LibraryScanItemMatchRequest)
	}{
		{"unlinked absolute", "invalid_episode", func(r *LibraryScanItemMatchRequest) { r.MediaItemId = nil }},
		{"zero absolute", "invalid_episode", func(r *LibraryScanItemMatchRequest) { r.EpisodeNumber = int32Ptr(0) }},
		{"out of range", "invalid_episode", func(r *LibraryScanItemMatchRequest) { r.EpisodeNumber = int32Ptr(100000) }},
		{"regular series", "invalid_episode", func(r *LibraryScanItemMatchRequest) { r.MediaKind = LibraryMediaKindSeries }},
		{"empty title", "invalid_title", func(r *LibraryScanItemMatchRequest) { r.Title = " " }},
		{"unknown kind", "invalid_media_kind", func(r *LibraryScanItemMatchRequest) { r.MediaKind = LibraryMediaKindUnknown }},
		{"missing profile", "invalid_quality_profile", func(r *LibraryScanItemMatchRequest) { r.QualityProfileId = " " }},
		{"missing options", "invalid_monitoring_options", func(r *LibraryScanItemMatchRequest) { r.MonitorMode = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := base
			tc.change(&request)
			response := httptest.NewRecorder()
			_, ok := libraryMatchInput(response, request)
			var body ErrorResponse
			if ok || response.Code != http.StatusBadRequest || json.Unmarshal(response.Body.Bytes(), &body) != nil || body.Code != tc.code {
				t.Fatalf("expected %s, got %d %s", tc.code, response.Code, response.Body)
			}
		})
	}
}

func TestLibraryFolderKindAllowsMediaKind(t *testing.T) {
	cases := []struct {
		folderKind string
		mediaKind  string
		want       bool
	}{
		{"movie", "movie", true},
		{"movie", "series", false},
		{"series", "series", true},
		{"series", "anime_series", true},
		{"series", "movie", false},
	}
	for _, tc := range cases {
		if got := libraryFolderKindAllowsMediaKind(tc.folderKind, tc.mediaKind); got != tc.want {
			t.Fatalf("allow %s/%s = %v, want %v", tc.folderKind, tc.mediaKind, got, tc.want)
		}
	}
}

func TestValidLibraryEpisodeNumbersRejectsInvalidValues(t *testing.T) {
	negative, episode := int32(-1), int32(2)
	var id ResourceId
	request := LibraryScanItemMatchRequest{MediaKind: LibraryMediaKindAnimeSeries, MediaItemId: &id, EpisodeNumber: &episode}
	if !validLibraryMatchNumbers(httptest.NewRecorder(), request) {
		t.Fatal("expected absolute anime number")
	}
	request.MediaKind = LibraryMediaKindSeries
	if validLibraryMatchNumbers(httptest.NewRecorder(), request) {
		t.Fatal("ordinary series requires seasonal coordinates")
	}
	for _, values := range [][2]*int32{{&episode, nil}, {&negative, &episode}} {
		response := httptest.NewRecorder()
		if validLibraryEpisodeNumbers(response, values[0], values[1]) || response.Code != http.StatusBadRequest {
			t.Fatalf("values %v accepted with status %d", values, response.Code)
		}
	}
}

func TestLibraryScanItemPathUsesFolderRoot(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "media", "movies")
	relative := filepath.ToSlash(filepath.Join("Movie (2026)", "Movie.2026.mkv"))
	want := filepath.Join(root, "Movie (2026)", "Movie.2026.mkv")
	if got := libraryScanItemPath(root, relative); got != want {
		t.Fatalf("libraryScanItemPath relative = %q, want %q", got, want)
	}

	absolute := filepath.Join(root, "Existing.mkv")
	if got := libraryScanItemPath(root, absolute); got != absolute {
		t.Fatalf("libraryScanItemPath absolute = %q, want %q", got, absolute)
	}
}

func TestSameMediaTitleStripsAccentsAndPunctuation(t *testing.T) {
	cases := [][2]string{
		{"Amelie", "Amélie"},
		{"Walle", "WALL-E"},
		{"Wall e", "Wall-e"},
	}
	for _, tc := range cases {
		if !sameMediaTitle(tc[0], tc[1]) {
			t.Fatalf("sameMediaTitle(%q, %q) = false", tc[0], tc[1])
		}
	}
}
