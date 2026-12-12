package jobs

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"media-manager/internal/decisions"
	"media-manager/internal/numbering"
	"media-manager/internal/storage"
)

type releaseSearchBranch struct {
	criteria decisions.ReleaseSearchCriteria
	queries  []string
}

var seasonNumberPattern = regexp.MustCompile(`\d+`)

// A manual series may split a library season across different releases.
// In that case a season pack cannot stand in for all its episodes.
func hasManualNumbers(item storage.MediaItem) bool {
	return item.ManualNumbering() && (len(item.EpisodeNumberOverrides) != 0 || len(item.EpisodeNumbering) != 0)
}

func releaseSearchBranches(
	item storage.MediaItem,
	criteria decisions.ReleaseSearchCriteria,
	query string,
) []releaseSearchBranch {
	if hasManualNumbers(item) && (criteria.Kind == "serie" || criteria.Kind == "season") {
		episodes := monitoredAiredEpisodes(item.Seasons)
		if criteria.SeasonNumber != nil {
			episodes = episodesForSeason(episodes, *criteria.SeasonNumber)
		}
		if len(episodes) != 0 {
			return episodeSearchBranches(item, criteria, episodes)
		}
	}
	criteria = withSeasonName(item, criteria)
	if item.Type != "serie" || criteria.Kind != "serie" {
		return []releaseSearchBranch{{criteria: criteria, queries: decisions.SearchQueriesForCriteria(criteria, query)}}
	}
	seasons := monitoredSeasons(item.Seasons)
	if len(seasons) > 0 {
		branches := make([]releaseSearchBranch, 0, len(seasons))
		for _, season := range seasons {
			seasonCriteria := criteria
			seasonCriteria.Kind = "season"
			seasonCriteria.SeasonID = season.id
			seasonCriteria.SeasonName = season.name
			seasonCriteria.SeasonNumber = &season.number
			branches = append(branches, releaseSearchBranch{
				criteria: seasonCriteria,
				queries:  decisions.SearchQueriesForCriteria(seasonCriteria, ""),
			})
		}
		return branches
	}
	episodes := monitoredAiredEpisodes(item.Seasons)
	if len(episodes) == 0 {
		return []releaseSearchBranch{{criteria: criteria, queries: decisions.SearchQueriesForCriteria(criteria, query)}}
	}
	return episodeSearchBranches(item, criteria, episodes)
}

func episodeSearchBranches(item storage.MediaItem, criteria decisions.ReleaseSearchCriteria, episodes []monitoredEpisode) []releaseSearchBranch {
	branches := make([]releaseSearchBranch, 0, len(episodes))
	var index *numbering.Index
	if item.ManualNumbering() {
		index = item.Numbering()
	}
	for _, episode := range episodes {
		episodeCriteria := criteria
		episodeCriteria.Kind = "episode"
		episodeCriteria.SeasonID = episode.seasonID
		episodeCriteria.EpisodeID = episode.episodeID
		episodeCriteria.SeasonNumber = &episode.season
		episodeCriteria.EpisodeNumber = &episode.episode
		if index != nil {
			episodeCriteria = episodeCriteria.ResolveEpisode(index)
		}
		queries := decisions.SearchQueriesForCriteria(episodeCriteria, "")
		if title := strings.TrimSpace(episode.title); title != "" {
			queries = append(queries, fmt.Sprintf("%s %s", criteria.Title, title))
		}
		branches = append(branches, releaseSearchBranch{criteria: episodeCriteria, queries: queries})
	}
	return branches
}

type monitoredSeason struct {
	id     *uuid.UUID
	name   string
	number int32
}

func monitoredSeasons(seasons []storage.MediaSeason) []monitoredSeason {
	values := []monitoredSeason{}
	for _, season := range seasons {
		number, ok := seasonNumber(season)
		if !ok || !season.Monitored {
			continue
		}
		values = append(values, monitoredSeason{id: season.ID, name: distinctSeasonName(season.Name, number), number: number})
	}
	return values
}

func withSeasonName(item storage.MediaItem, criteria decisions.ReleaseSearchCriteria) decisions.ReleaseSearchCriteria {
	if criteria.SeasonNumber == nil || criteria.SeasonName != "" {
		return criteria
	}
	for _, season := range item.Seasons {
		number, ok := seasonNumber(season)
		if ok && number == *criteria.SeasonNumber {
			criteria.SeasonName = distinctSeasonName(season.Name, number)
			break
		}
	}
	return criteria
}

func distinctSeasonName(name string, number int32) string {
	name = strings.TrimSpace(name)
	if strings.EqualFold(name, fmt.Sprintf("Season %d", number)) ||
		strings.EqualFold(name, fmt.Sprintf("Season %02d", number)) {
		return ""
	}
	return name
}

type monitoredEpisode struct {
	seasonID  *uuid.UUID
	episodeID *uuid.UUID
	season    int32
	episode   int32
	title     string
}

func monitoredAiredEpisodes(seasons []storage.MediaSeason) []monitoredEpisode {
	values := []monitoredEpisode{}
	for _, season := range seasons {
		number, ok := seasonNumber(season)
		if !ok {
			continue
		}
		for _, episode := range season.Episodes {
			if !episode.Monitored || !episodeAired(episode) {
				continue
			}
			values = append(values, monitoredEpisode{
				seasonID:  season.ID,
				episodeID: episode.ID,
				season:    number,
				episode:   episode.EpisodeNumber,
				title:     episode.Name,
			})
		}
	}
	return values
}

func seasonNumber(season storage.MediaSeason) (int32, bool) {
	if season.SeasonNumber != 0 {
		return season.SeasonNumber, true
	}
	if season.ID != nil || strings.EqualFold(strings.TrimSpace(season.Name), "specials") {
		return 0, true
	}
	match := seasonNumberPattern.FindString(season.Name)
	if match == "" {
		return 0, false
	}
	value, err := strconv.ParseInt(match, 10, 32)
	if err != nil {
		return 0, false
	}
	return int32(value), true
}

func episodeAired(episode storage.MediaEpisode) bool {
	if episode.AirDate == nil || *episode.AirDate == "" {
		return true
	}
	value, err := time.Parse("2006-01-02", *episode.AirDate)
	return err != nil || !value.After(time.Now())
}
