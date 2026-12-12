package satisfaction

import (
	"fmt"

	"media-manager/internal/storage"
	"media-manager/internal/subtitleformats"
	"media-manager/internal/targets"
)

type SubtitleEvaluation struct {
	Results    []SubtitleResult
	Candidates []targets.Candidate
}

type SubtitleResult struct {
	Target             targets.Target
	FailedRequirements []string
}

type subtitleCandidateFact struct {
	Candidate targets.Candidate
	Format    string
}

func EvaluateSubtitleTargets(
	item storage.MediaItem,
	profile *storage.MediaProfile,
	fact storage.MediaFileFact,
) SubtitleEvaluation {
	if profile == nil || len(profile.SubtitleTargets) == 0 {
		return SubtitleEvaluation{}
	}
	embedded := tracksByType(fact, "subtitle")
	evaluation := SubtitleEvaluation{}
	targetLanguages := map[string]struct{}{}
	for _, target := range profile.SubtitleTargets {
		targetLanguages[languageMatchKey(target.LanguageID)] = struct{}{}
		result, candidates := evaluateSubtitleTarget(item, profile, fact, target, embedded)
		evaluation.Results = append(evaluation.Results, result)
		evaluation.Candidates = append(evaluation.Candidates, candidates...)
	}
	if profile.RemoveUnwantedSubtitles {
		evaluation.Candidates = append(evaluation.Candidates, unwantedSubtitleCandidates(item, fact, embedded, targetLanguages)...)
	}
	return evaluation
}

func evaluateSubtitleTarget(
	item storage.MediaItem,
	profile *storage.MediaProfile,
	fact storage.MediaFileFact,
	target storage.MediaProfileSubtitleTarget,
	embedded []storage.MediaFileTrackFact,
) (SubtitleResult, []targets.Candidate) {
	targetID := "subtitle:" + fact.ID.String() + ":" + target.LanguageID
	result := SubtitleResult{Target: targets.Target{
		ID:          targetID,
		Type:        targets.TypeSubtitle,
		State:       targets.StateMissing,
		MediaItemID: item.ID.String(),
		MediaFileID: fact.ID.String(),
		LanguageID:  target.LanguageID,
	}}
	candidateFacts := subtitleCandidates(item, fact, targetID, target.LanguageID, embedded)
	candidates := subtitleTargetCandidates(candidateFacts)
	if len(candidates) == 0 {
		result.Target.Reasons = []string{"No persisted subtitle candidate for language " + target.LanguageID + "."}
		return result, nil
	}
	for index := range candidateFacts {
		failures, operation, blocked := subtitleCandidateFailures(profile, target, candidateFacts[index])
		if len(failures) == 0 {
			candidates[index].VisualState = targets.VisualMatching
			result.Target.State = targets.StateSatisfied
			result.Target.RequiredOperation = nil
			result.FailedRequirements = nil
			result.Target.Reasons = []string{"Subtitle target is satisfied by persisted subtitle facts."}
			return result, candidates
		}
		candidates[index].VisualState = targets.VisualPartial
		if result.Target.RequiredOperation != nil {
			continue
		}
		if operation != nil {
			candidates[index].VisualState = targets.VisualPendingOperation
			candidates[index].Operation = operation
			result.Target.State = targets.StatePending
			result.Target.RequiredOperation = operation
			result.Target.Reasons = []string{operation.Reason}
			result.FailedRequirements = failures
			continue
		}
		if len(result.FailedRequirements) == 0 || len(failures) < len(result.FailedRequirements) {
			result.FailedRequirements = failures
		}
		if blocked {
			result.Target.State = targets.StateBlocked
		}
	}
	if result.Target.RequiredOperation != nil {
		return result, candidates
	}
	if result.Target.State != targets.StateBlocked {
		result.Target.State = targets.StatePartial
	}
	result.Target.Reasons = result.FailedRequirements
	return result, candidates
}

func subtitleCandidates(
	item storage.MediaItem,
	fact storage.MediaFileFact,
	targetID string,
	languageID string,
	embedded []storage.MediaFileTrackFact,
) []subtitleCandidateFact {
	candidates := []subtitleCandidateFact{}
	for _, track := range embedded {
		if !LanguageMatches(stringPtrValue(track.LanguageID), languageID) {
			continue
		}
		candidates = append(candidates, subtitleCandidateFact{
			Candidate: targets.Candidate{
				ID:          candidateID(fact, track),
				Type:        targets.CandidateEmbeddedSubtitle,
				VisualState: targets.VisualPartial,
				TargetIDs:   []string{targetID},
				LanguageID:  languageID,
			},
			Format: subtitleformats.TrackFormat(track.Format, track.Codec),
		})
	}
	addExternal := func(id, format, path string) {
		candidates = append(candidates, subtitleCandidateFact{
			Candidate: targets.Candidate{
				ID:          id,
				Type:        targets.CandidateExternalSubtitle,
				VisualState: targets.VisualPartial,
				TargetIDs:   []string{targetID},
				LanguageID:  languageID,
			},
			Format: subtitleformats.FileFormat(format, path),
		})
	}
	known := map[string]bool{}
	for _, subtitle := range item.ExternalSubtitles {
		known[subtitle.FilePath] = true
		if subtitle.Selected && LanguageMatches(subtitle.LanguageID, languageID) {
			addExternal(subtitle.ID.String(), subtitle.Format, subtitle.FilePath)
		}
	}
	for _, sidecar := range item.Sidecars {
		if sidecar.MediaFilePath == fact.FilePath && sidecar.SidecarType == storage.MediaSidecarSubtitle &&
			!known[sidecar.FilePath] && LanguageMatches(stringPtrValue(sidecar.LanguageID), languageID) {
			addExternal(sidecar.ID.String(), stringPtrValue(sidecar.Format), sidecar.FilePath)
		}
	}
	return candidates
}

func subtitleCandidateFailures(
	profile *storage.MediaProfile,
	target storage.MediaProfileSubtitleTarget,
	candidate subtitleCandidateFact,
) ([]string, *targets.Operation, bool) {
	plan := subtitleformats.Resolve(candidate.Format, target.Formats)
	if plan.BlockedReason != "" {
		return []string{plan.BlockedReason}, nil, true
	}
	mode := profile.SubtitleMode
	if mode == "" {
		mode = "mixed"
	}
	if candidate.Candidate.Type == targets.CandidateExternalSubtitle && mode == "embedded" {
		return []string{"subtitle must be embedded"}, &targets.Operation{
			Type:      targets.OperationSubtitleEmbed,
			Manual:    true,
			Automatic: true,
			Reason:    "Embed external subtitle for embedded subtitle mode.",
		}, false
	}
	if candidate.Candidate.Type == targets.CandidateEmbeddedSubtitle && mode == "external" {
		return []string{"subtitle must be external"}, &targets.Operation{
			Type:      targets.OperationSubtitleExtraction,
			Manual:    true,
			Automatic: true,
			Reason:    "Extract embedded subtitle for external subtitle mode.",
		}, false
	}
	if plan.Convert {
		return []string{"subtitle format does not meet the profile target"}, &targets.Operation{
			Type:      targets.OperationSubtitleConversion,
			Manual:    true,
			Automatic: true,
			Reason:    fmt.Sprintf("Convert subtitle to %s.", plan.Format),
		}, false
	}
	return nil, nil, false
}

func subtitleTargetCandidates(facts []subtitleCandidateFact) []targets.Candidate {
	candidates := make([]targets.Candidate, 0, len(facts))
	for _, fact := range facts {
		candidates = append(candidates, fact.Candidate)
	}
	return candidates
}

func unwantedSubtitleCandidates(
	item storage.MediaItem,
	fact storage.MediaFileFact,
	embedded []storage.MediaFileTrackFact,
	targetLanguages map[string]struct{},
) []targets.Candidate {
	candidates := []targets.Candidate{}
	for _, track := range embedded {
		language := stringPtrValue(track.LanguageID)
		if _, ok := targetLanguages[languageMatchKey(language)]; !ok {
			candidates = append(candidates, unwantedSubtitleCandidate(candidateID(fact, track), targets.CandidateEmbeddedSubtitle, language))
		}
	}
	for _, subtitle := range item.ExternalSubtitles {
		if _, ok := targetLanguages[languageMatchKey(subtitle.LanguageID)]; !ok {
			candidates = append(candidates, unwantedSubtitleCandidate(subtitle.ID.String(), targets.CandidateExternalSubtitle, subtitle.LanguageID))
		}
	}
	return candidates
}

func unwantedSubtitleCandidate(id string, candidateType targets.CandidateType, language string) targets.Candidate {
	return targets.Candidate{
		ID:            id,
		Type:          candidateType,
		VisualState:   targets.VisualUnwanted,
		LanguageID:    language,
		UnwantedRules: []string{"remove-unwanted-subtitles"},
	}
}
