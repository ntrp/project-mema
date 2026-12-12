package decisions

import (
	"fmt"
	"strings"

	"media-manager/internal/episodepath"
	"media-manager/internal/numbering"
	"media-manager/internal/storage"
)

func SearchCriteriaForQuery(item storage.MediaItem, query string) ReleaseSearchCriteria {
	criteria := ReleaseSearchCriteria{Title: item.Title, Aliases: releaseAliasTexts(item.Aliases), Year: item.Year}
	if item.Type == "movie" {
		criteria.Kind = "movie"
		return criteria
	}
	query = strings.TrimSpace(query)
	if item.ManualNumbering() && (strings.EqualFold(query, item.Title) || strings.EqualFold(query, SearchQueryForMediaItem(item))) {
		criteria.Kind = "serie"
		return criteria
	}
	criteria.SeasonNumber, criteria.EpisodeNumber = detectSeasonEpisode(query)
	if criteria.SeasonNumber == nil && query != "" {
		switch {
		case item.ManualNumbering():
			criteria.EpisodeNumber = episodepath.AbsoluteNumber(query)
		case item.ContentKind == "anime" && item.NumberingStrategy != nil && *item.NumberingStrategy == "anidb_absolute":
			criteria.EpisodeNumber = detectAbsoluteEpisode(query)
		}
	}
	switch {
	case criteria.EpisodeNumber != nil:
		criteria.Kind = "episode"
		if item.ManualNumbering() {
			criteria = criteria.ResolveEpisode(item.Numbering())
		}
	case criteria.SeasonNumber != nil:
		criteria.Kind = "season"
	default:
		criteria.Kind = "serie"
	}
	return criteria
}

// ResolveEpisode translates requested library coordinates to the effective
// release coordinates. The original IDs remain attached to the candidate.
func (c ReleaseSearchCriteria) ResolveEpisode(index *numbering.Index) ReleaseSearchCriteria {
	if c.EpisodeID == nil {
		c.SeasonID, c.EpisodeID = index.LibraryIDs(c.SeasonNumber, c.EpisodeNumber)
		if c.EpisodeID == nil {
			c.SeasonID, c.EpisodeID = index.EffectiveIDs(c.SeasonNumber, c.EpisodeNumber)
		}
	}
	n := index.Resolve(c.SeasonID, c.EpisodeID, c.SeasonNumber, c.EpisodeNumber)
	c.SeasonNumber, c.EpisodeNumber = n.SeasonNumber, n.EpisodeNumber
	if n.AbsoluteNumber != nil {
		c.EpisodeNumber = n.AbsoluteNumber
	}
	c.manualEpisode = true
	return c
}

func releaseCriteria(item storage.MediaItem, release storage.ReleaseCandidate, parsed ParsedRelease) ReleaseSearchCriteria {
	criteria := SearchCriteriaForQuery(item, "")
	if release.SearchKind != "" {
		criteria.Kind = release.SearchKind
	}
	criteria.SeasonID = release.SeasonID
	criteria.EpisodeID = release.EpisodeID
	criteria.SeasonNumber = release.RequestedSeason
	criteria.EpisodeNumber = release.RequestedEpisode
	if !item.ManualNumbering() {
		return criteria
	}
	if criteria.EpisodeID != nil || (criteria.Kind == "episode" && criteria.EpisodeNumber != nil) {
		criteria.Kind = "episode"
		criteria = criteria.ResolveEpisode(item.Numbering())
	} else if parsed.EpisodeNumber != nil {
		// RSS and whole-series searches have no library address. Look up the
		// actual release number, never the number superseded by an override.
		criteria.SeasonID, criteria.EpisodeID = item.Numbering().EffectiveIDs(parsed.SeasonNumber, parsed.EpisodeNumber)
	} else {
		return criteria
	}
	criteria.unknownEpisode = criteria.EpisodeID == nil && len(item.Seasons) > 0
	return criteria
}

func parsedResourceTitle(mediaType string, parsed ParsedRelease) string {
	if mediaType == "serie" && parsed.SeriesTitle != "" {
		return parsed.SeriesTitle
	}
	return parsed.MovieTitle
}

func criteriaMismatch(criteria ReleaseSearchCriteria, parsed ParsedRelease) string {
	if criteria.unknownEpisode {
		return "Release number does not identify a current episode."
	}
	if criteria.manualEpisode && (parsed.SeasonPack || (criteria.SeasonNumber == nil && parsed.SeasonNumber != nil)) {
		return "Release does not use this episode's numbering."
	}
	switch criteria.Kind {
	case "season":
		if criteria.SeasonNumber != nil && !sameInt32(criteria.SeasonNumber, parsed.SeasonNumber) {
			return fmt.Sprintf("Release season does not match S%s.", padded(*criteria.SeasonNumber, 2))
		}
	case "episode":
		if criteria.SeasonNumber != nil && !sameInt32(criteria.SeasonNumber, parsed.SeasonNumber) {
			return fmt.Sprintf("Release season does not match S%s.", padded(*criteria.SeasonNumber, 2))
		}
		if parsed.SeasonPack {
			return ""
		}
		if criteria.EpisodeNumber != nil && !sameInt32(criteria.EpisodeNumber, parsed.EpisodeNumber) {
			return fmt.Sprintf("Release episode does not match E%s.", padded(*criteria.EpisodeNumber, 2))
		}
	}
	return ""
}

func releaseMatch(severity string, parsed ParsedRelease, score int32, details ...string) ReleaseMatch {
	return ReleaseMatch{
		Severity:  severity,
		Details:   append([]string{}, details...),
		Parsed:    parsed,
		QualityID: parsed.QualityID,
		Quality:   parsed.Quality,
		Score:     score,
		Languages: append([]string{}, parsed.Languages...),
	}
}

func scoredReleaseMatch(
	severity string,
	parsed ParsedRelease,
	matchedMedia string,
	customScore int32,
	customContributors []ReleaseScoreContributor,
	languageScore int32,
	languageContributors []ReleaseScoreContributor,
	targetScore int32,
	targetContributors []ReleaseScoreContributor,
	details ...string,
) ReleaseMatch {
	match := releaseMatch(severity, parsed, customScore+languageScore+targetScore, details...)
	match.MatchedMedia = matchedMedia
	match.CustomFormatScore = customScore
	match.CustomFormatContributors = customContributors
	match.LanguageScore = languageScore
	match.LanguageContributors = languageContributors
	match.TargetScore = targetScore
	match.TargetContributors = targetContributors
	match.ScoreContributors = append([]ReleaseScoreContributor{}, customContributors...)
	match.ScoreContributors = append(match.ScoreContributors, languageContributors...)
	match.ScoreContributors = append(match.ScoreContributors, targetContributors...)
	return match
}

func decisionMatch(
	severity string,
	parsed ParsedRelease,
	score int32,
	matchedMedia string,
	customScore int32,
	customContributors []ReleaseScoreContributor,
	languageScore int32,
	languageContributors []ReleaseScoreContributor,
	targetScore int32,
	targetContributors []ReleaseScoreContributor,
	meta releaseMeta,
	details ...string,
) ReleaseMatch {
	match := scoredReleaseMatch(
		severity,
		parsed,
		matchedMedia,
		customScore,
		customContributors,
		languageScore,
		languageContributors,
		targetScore,
		targetContributors,
		details...,
	)
	match.RankContributors = rankContributors(parsed, score, customScore, languageScore, targetScore, meta)
	return match
}

func qualityRejection(parsed ParsedRelease, profile *storage.MediaProfile) string {
	if profile == nil {
		return ""
	}
	if parsed.QualityID == "" {
		return "Release quality could not be identified."
	}
	for _, qualityID := range profile.QualityIDs {
		if qualityID == parsed.QualityID {
			return ""
		}
	}
	return fmt.Sprintf("Quality %s is not enabled in the profile.", parsed.Quality)
}
