package satisfaction

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"media-manager/internal/storage"
	"media-manager/internal/targets"
)

func TestSubtitleTargetsReturnEmptyWhenNoTargetConfigured(t *testing.T) {
	if got := EvaluateSubtitleTargets(mediaItem(), &storage.MediaProfile{}, subtitleFact()); len(got.Results) != 0 {
		t.Fatalf("evaluation = %#v", got)
	}
}

func TestExternalSubtitleSatisfiesMixedAndExternalModes(t *testing.T) {
	item := mediaItem()
	item.ExternalSubtitles = []storage.MediaItemSubtitle{externalSubtitle("english", "srt")}
	for _, mode := range []string{"mixed", "external"} {
		profile := subtitleProfile(mode)
		evaluation := EvaluateSubtitleTargets(item, profile, subtitleFact())
		if evaluation.Results[0].Target.State != targets.StateSatisfied {
			t.Fatalf("mode %s evaluation = %#v", mode, evaluation)
		}
	}
}

func TestExternalSubtitlePendingInEmbeddedMode(t *testing.T) {
	item := mediaItem()
	item.ExternalSubtitles = []storage.MediaItemSubtitle{externalSubtitle("english", "srt")}
	evaluation := EvaluateSubtitleTargets(item, subtitleProfile("embedded"), subtitleFact())

	result := evaluation.Results[0]
	if result.Target.State != targets.StatePending || result.Target.RequiredOperation == nil {
		t.Fatalf("result = %#v", result)
	}
	if result.Target.RequiredOperation.Type != targets.OperationSubtitleEmbed {
		t.Fatalf("operation = %#v", result.Target.RequiredOperation)
	}
}

func TestEmbeddedSubtitlePendingInExternalMode(t *testing.T) {
	evaluation := EvaluateSubtitleTargets(mediaItem(), subtitleProfile("external"), subtitleFact(
		subtitleTrack(0, "english"),
	))

	result := evaluation.Results[0]
	if result.Target.State != targets.StatePending || result.Target.RequiredOperation.Type != targets.OperationSubtitleExtraction {
		t.Fatalf("result = %#v", result)
	}
}

func TestSubtitleFormatMismatchNamesConversion(t *testing.T) {
	profile := subtitleProfile("mixed")
	profile.SubtitleTargets[0].Formats = []string{"srt"}
	evaluation := EvaluateSubtitleTargets(mediaItem(), profile, subtitleFact(
		subtitleTrackWithFormat(0, "english", "ass"),
	))

	result := evaluation.Results[0]
	if result.Target.State != targets.StatePending || result.Target.RequiredOperation.Type != targets.OperationSubtitleConversion {
		t.Fatalf("result = %#v", result)
	}
}

func TestSubtitleFormatAliasesSatisfyTarget(t *testing.T) {
	profile := subtitleProfile("mixed")
	profile.SubtitleTargets[0].Formats = []string{"srt"}
	evaluation := EvaluateSubtitleTargets(mediaItem(), profile, subtitleFact(
		subtitleTrackWithFormat(0, "english", "subrip"),
	))

	result := evaluation.Results[0]
	if result.Target.State != targets.StateSatisfied {
		t.Fatalf("result = %#v", result)
	}
}

func TestSubtitleFormatMismatchBlocksNonTextConversion(t *testing.T) {
	profile := subtitleProfile("mixed")
	profile.SubtitleTargets[0].Formats = []string{"srt"}
	evaluation := EvaluateSubtitleTargets(mediaItem(), profile, subtitleFact(
		subtitleTrackWithFormat(0, "english", "pgs"),
	))

	result := evaluation.Results[0]
	if result.Target.State != targets.StateBlocked || result.Target.RequiredOperation != nil {
		t.Fatalf("result = %#v", result)
	}
	if !strings.Contains(result.Target.Reasons[0], "OCR") {
		t.Fatalf("reasons = %#v", result.Target.Reasons)
	}
}

func TestSubtitleFormatMismatchBlocksBitmapTargetConversion(t *testing.T) {
	profile := subtitleProfile("mixed")
	profile.SubtitleTargets[0].Formats = []string{"pgs"}
	evaluation := EvaluateSubtitleTargets(mediaItem(), profile, subtitleFact(
		subtitleTrackWithFormat(0, "english", "srt"),
	))

	result := evaluation.Results[0]
	if result.Target.State != targets.StateBlocked || result.Target.RequiredOperation != nil {
		t.Fatalf("result = %#v", result)
	}
	if !strings.Contains(result.Target.Reasons[0], "cannot create bitmap") {
		t.Fatalf("reasons = %#v", result.Target.Reasons)
	}
}

func TestSubtitleUnwantedCandidatesDoNotChangeTargetState(t *testing.T) {
	profile := subtitleProfile("mixed")
	profile.RemoveUnwantedSubtitles = true
	evaluation := EvaluateSubtitleTargets(mediaItem(), profile, subtitleFact(
		subtitleTrack(0, "english"),
		subtitleTrack(1, "japanese"),
	))

	if evaluation.Results[0].Target.State != targets.StateSatisfied {
		t.Fatalf("result = %#v", evaluation.Results[0])
	}
	found := false
	for _, candidate := range evaluation.Candidates {
		if candidate.VisualState == targets.VisualUnwanted {
			found = true
		}
	}
	if !found {
		t.Fatalf("candidates = %#v", evaluation.Candidates)
	}
}

func subtitleProfile(mode string) *storage.MediaProfile {
	return &storage.MediaProfile{
		SubtitleMode: mode,
		SubtitleTargets: []storage.MediaProfileSubtitleTarget{{
			LanguageID: "english",
		}},
	}
}

func subtitleFact(tracks ...storage.MediaFileTrackFact) storage.MediaFileFact {
	factID := uuid.New()
	for index := range tracks {
		tracks[index].MediaFileFactID = factID
	}
	return storage.MediaFileFact{ID: factID, FilePath: "/media/movie.mkv", Tracks: tracks}
}

func subtitleTrack(index int32, language string) storage.MediaFileTrackFact {
	return subtitleTrackWithFormat(index, language, "srt")
}

func subtitleTrackWithFormat(index int32, language string, format string) storage.MediaFileTrackFact {
	return storage.MediaFileTrackFact{
		ID:          uuid.New(),
		StreamIndex: index,
		TrackType:   "subtitle",
		LanguageID:  &language,
		Format:      &format,
	}
}

func externalSubtitle(language string, format string) storage.MediaItemSubtitle {
	return storage.MediaItemSubtitle{
		ID:           uuid.New(),
		LanguageID:   language,
		Format:       format,
		FilePath:     "/media/" + language + "." + format,
		Selected:     true,
		DownloadedAt: time.Now().UTC(),
	}
}

func TestBitmapTargetsAcrossModesAndSources(t *testing.T) {
	track := subtitleTrack(1, "eng")
	codec := "hdmv_pgs_subtitle"
	track.Format, track.Codec = nil, &codec
	for _, mode := range []string{"mixed", "external", "embedded"} {
		for _, external := range []bool{false, true} {
			profile := subtitleProfile(mode)
			item := mediaItem()
			fact := subtitleFact(track)
			if external {
				fact = subtitleFact()
				item.ExternalSubtitles = []storage.MediaItemSubtitle{externalSubtitle("english", "sup")}
			}
			for _, target := range []string{"srt", "webvtt", "ass", "ssa"} {
				profile.SubtitleTargets[0].Formats = []string{target}
				evaluation := EvaluateSubtitleTargets(item, profile, fact)
				result := evaluation.Results[0].Target
				if result.State != targets.StateBlocked || result.RequiredOperation != nil || evaluation.Candidates[0].Operation != nil || !strings.Contains(result.Reasons[0], "OCR") {
					t.Fatalf("%s external=%t target=%s: %#v", mode, external, target, evaluation)
				}
			}
			profile.SubtitleTargets[0].Formats = []string{"srt", "pgs"}
			result := EvaluateSubtitleTargets(item, profile, fact).Results[0].Target
			if (external && mode == "embedded") || (!external && mode == "external") {
				if result.State != targets.StatePending || result.RequiredOperation == nil || result.RequiredOperation.Type == targets.OperationSubtitleConversion {
					t.Fatalf("expected a mode change without conversion: %#v", result)
				}
			} else if result.State != targets.StateSatisfied || result.RequiredOperation != nil {
				t.Fatalf("expected compatible bitmap target: %#v", result)
			}
		}
	}
}

func TestSubtitlePrefersAnAlreadyCompatibleCandidate(t *testing.T) {
	profile := subtitleProfile("mixed")
	profile.SubtitleTargets[0].Formats = []string{"srt", "pgs"}
	result := EvaluateSubtitleTargets(mediaItem(), profile, subtitleFact(
		subtitleTrackWithFormat(0, "english", "ass"),
		subtitleTrackWithFormat(1, "english", "sup"),
	)).Results[0]
	if result.Target.State != targets.StateSatisfied || result.Target.RequiredOperation != nil || len(result.FailedRequirements) != 0 {
		t.Fatalf("expected existing bitmap track to satisfy mixed target: %#v", result)
	}
}

func TestScannedBitmapSidecarRespectsLocationAndFormat(t *testing.T) {
	profile := subtitleProfile("external")
	fact := subtitleFact()
	item := mediaItem()
	language := "eng"
	sidecar := storage.MediaItemSidecar{
		ID: uuid.New(), MediaFilePath: fact.FilePath, FilePath: "/media/movie.eng.sup", LanguageID: &language, SidecarType: storage.MediaSidecarSubtitle,
	}
	item.Sidecars = []storage.MediaItemSidecar{sidecar}
	check := func(want targets.State) {
		t.Helper()
		result := EvaluateSubtitleTargets(item, profile, fact).Results[0].Target
		if result.State != want || result.RequiredOperation != nil {
			t.Fatalf("want %s, got %#v", want, result)
		}
	}
	profile.SubtitleTargets[0].Formats = []string{"srt"}
	check(targets.StateBlocked)
	profile.SubtitleTargets[0].Formats = []string{"pgs"}
	check(targets.StateSatisfied)
	item.Sidecars[0].MediaFilePath = "/media/other.mkv"
	check(targets.StateMissing)
	item.Sidecars[0].MediaFilePath = fact.FilePath
	item.ExternalSubtitles = []storage.MediaItemSubtitle{{FilePath: sidecar.FilePath, LanguageID: language, Selected: false}}
	check(targets.StateMissing)
}
