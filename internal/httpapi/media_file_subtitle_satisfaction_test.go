package httpapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"media-manager/internal/storage"
)

func TestMediaFileSubtitleSatisfactionUsesEmbeddedTracks(t *testing.T) {
	result := mediaFileSubtitleSatisfaction([]MediaFileTrack{
		{Type: Subtitle, Language: stringPtr("eng"), Codec: stringPtr("srt")},
	}, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english", Formats: []string{"srt"}},
	}, "mixed", nil)

	if result.State != MediaFileSubtitleSatisfactionStateSatisfied {
		t.Fatalf("expected satisfied subtitle state, got %#v", result)
	}
	if len(result.MatchedLanguages) != 1 || result.MatchedLanguages[0] != "english" {
		t.Fatalf("expected english match, got %#v", result.MatchedLanguages)
	}
}

func TestMediaFileSubtitleSatisfactionRejectsWrongEmbeddedFormat(t *testing.T) {
	result := mediaFileSubtitleSatisfaction([]MediaFileTrack{
		{Type: Subtitle, Language: stringPtr("eng"), Codec: stringPtr("hdmv_pgs_subtitle")},
	}, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english", Formats: []string{"srt"}},
	}, "mixed", nil)

	if result.State != MediaFileSubtitleSatisfactionStateMissing {
		t.Fatalf("expected missing subtitle state, got %#v", result)
	}
	if len(result.MissingLanguages) != 1 || result.MissingLanguages[0] != "english" {
		t.Fatalf("expected english missing, got %#v", result.MissingLanguages)
	}
}

func TestExternalSubtitleLanguagesForPathUsesStoredSidecarLanguage(t *testing.T) {
	root := t.TempDir()
	mediaPath := filepath.Join(root, "Movie.mkv")
	subtitlePath := filepath.Join(root, "English.srt")
	if err := os.WriteFile(subtitlePath, []byte("subtitle"), 0o600); err != nil {
		t.Fatal(err)
	}
	language := "english"

	languages := externalSubtitleLanguagesForPath(nil, []storage.MediaItemSidecar{{
		MediaFilePath: mediaPath,
		FilePath:      subtitlePath,
		SidecarType:   storage.MediaSidecarSubtitle,
		LanguageID:    &language,
	}}, mediaPath)

	if len(languages) != 1 || len(languages["en"]) == 0 {
		t.Fatalf("expected stored sidecar language, got %#v", languages)
	}
	result := mediaFileSubtitleSatisfaction(nil, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english"},
	}, "external", languages)
	if result.State != MediaFileSubtitleSatisfactionStateSatisfied {
		t.Fatalf("expected sidecar subtitle to satisfy external target, got %#v", result)
	}
}

func TestExternalSubtitleLanguagesForPathUsesAvailableSidecarLanguage(t *testing.T) {
	root := t.TempDir()
	mediaPath := filepath.Join(root, "Movie.mkv")
	subtitlePath := filepath.Join(root, "English.srt")
	if err := os.WriteFile(subtitlePath, []byte("subtitle"), 0o600); err != nil {
		t.Fatal(err)
	}

	languages := externalSubtitleLanguagesForPath(nil, nil, mediaPath)

	if len(languages) != 1 || len(languages["en"]) == 0 {
		t.Fatalf("expected available sidecar language, got %#v", languages)
	}
	result := mediaFileSubtitleSatisfaction(nil, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english"},
	}, "external", languages)
	if result.State != MediaFileSubtitleSatisfactionStateSatisfied {
		t.Fatalf("expected available sidecar subtitle to satisfy external target, got %#v", result)
	}
}

func TestMediaFileSubtitleSatisfactionRequiresImportForEmbeddedModeExternalSidecar(t *testing.T) {
	result := mediaFileSubtitleSatisfaction(nil, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english"},
	}, "embedded", map[string][]string{"en": {"srt"}})

	if result.State != MediaFileSubtitleSatisfactionStateMissing {
		t.Fatalf("expected external sidecar source to require embedded import, got %#v", result)
	}
	if len(result.MissingLanguages) != 1 || result.MissingLanguages[0] != "english" {
		t.Fatalf("expected english missing until import, got %#v", result.MissingLanguages)
	}
}

func TestMediaFileSubtitleSatisfactionReportsMissingTargets(t *testing.T) {
	result := mediaFileSubtitleSatisfaction([]MediaFileTrack{
		{Type: Subtitle, Language: stringPtr("jpn")},
	}, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english"},
	}, "embedded", nil)

	if result.State != MediaFileSubtitleSatisfactionStateMissing {
		t.Fatalf("expected missing subtitle state, got %#v", result)
	}
	if len(result.MissingLanguages) != 1 || result.MissingLanguages[0] != "english" {
		t.Fatalf("expected english missing, got %#v", result.MissingLanguages)
	}
}

func TestMediaFileSubtitleSatisfactionDeduplicatesTargets(t *testing.T) {
	result := mediaFileSubtitleSatisfaction(nil, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english"},
		{LanguageID: "eng"},
	}, "external", nil)

	if len(result.MissingLanguages) != 1 || result.MissingLanguages[0] != "english" {
		t.Fatalf("expected one missing english target, got %#v", result.MissingLanguages)
	}
	if len(result.WantedLanguages) != 1 || result.WantedLanguages[0] != "english" {
		t.Fatalf("expected one wanted english target, got %#v", result.WantedLanguages)
	}
}

func TestMediaFileSubtitleSatisfactionUsesExternalRecords(t *testing.T) {
	result := mediaFileSubtitleSatisfaction(nil, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english"},
	}, "external", map[string][]string{"en": {"srt"}})

	if result.State != MediaFileSubtitleSatisfactionStateSatisfied {
		t.Fatalf("expected satisfied subtitle state, got %#v", result)
	}
}

func TestMediaFileSubtitleSatisfactionReportsEveryTargetMissing(t *testing.T) {
	result := mediaFileSubtitleSatisfaction(nil, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english"},
	}, "external", nil)

	if result.State != MediaFileSubtitleSatisfactionStateMissing {
		t.Fatalf("expected missing subtitle state, got %#v", result)
	}
	if len(result.MissingLanguages) != 1 || result.MissingLanguages[0] != "english" {
		t.Fatalf("expected missing target subtitles, got %#v", result.MissingLanguages)
	}
}

func TestSubtitleFormatAliasesAndBitmapReview(t *testing.T) {
	mediaPath := filepath.Join(t.TempDir(), "Movie.mkv")
	sup := filepath.Join(filepath.Dir(mediaPath), "Movie.eng.sup")
	if err := os.WriteFile(sup, []byte("PG"), 0o600); err != nil {
		t.Fatal(err)
	}
	external := externalSubtitleLanguagesForPath(nil, nil, mediaPath)
	track := MediaFileTrack{Type: Subtitle, Language: stringPtr("eng"), Codec: stringPtr("hdmv_pgs_subtitle")}
	sidecar := availableOtherFile(mediaPath, sup)
	for _, mode := range []string{"mixed", "external", "embedded"} {
		item := storage.MediaItem{
			SubtitleMode:    mode,
			SubtitleTargets: []storage.MediaProfileSubtitleTarget{{LanguageID: "english", Formats: []string{"srt"}}},
		}
		for _, state := range []*MediaFileDetailState{trackDetailState(item, mediaPath, track), otherFileDetailState(item, sidecar)} {
			if state == nil || state.StatusLabel != "Manual review" || state.OperationLabel != nil || len(state.Details) != 1 || !strings.Contains(state.Details[0], "OCR") {
				t.Fatalf("%s review = %#v", mode, state)
			}
		}
		check := func(want MediaFileSubtitleSatisfactionState) {
			t.Helper()
			got := mediaFileSubtitleSatisfaction([]MediaFileTrack{track}, item.SubtitleTargets, mode, external)
			if got.State != want {
				t.Fatalf("%s target %v satisfaction = %#v", mode, item.SubtitleTargets, got)
			}
		}
		check(MediaFileSubtitleSatisfactionStateMissing)
		item.SubtitleTargets[0].Formats = []string{"pgs"}
		check(MediaFileSubtitleSatisfactionStateSatisfied)
	}
	track.Codec = stringPtr("subrip")
	result := mediaFileSubtitleSatisfaction([]MediaFileTrack{track}, []storage.MediaProfileSubtitleTarget{
		{LanguageID: "english", Formats: []string{"srt"}},
	}, "embedded", nil)
	if result.State != MediaFileSubtitleSatisfactionStateSatisfied {
		t.Fatalf("SubRip alias = %#v", result)
	}
}
