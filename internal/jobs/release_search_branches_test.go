package jobs

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"media-manager/internal/decisions"
	"media-manager/internal/storage"
)

func TestAnimeSeriesSearchBranchesKeepOnlyEnabledAliases(t *testing.T) {
	item := automaticPlanSeries(1)
	item.ContentKind = "anime"
	item.Aliases = []storage.MediaItemAlias{
		{Alias: "Other", Kind: "romaji", Disabled: true},
		{Alias: "Local", Kind: "release_title", Local: true},
	}
	assertQueries := func(queries []string, expected string) {
		t.Helper()
		if !slices.Contains(queries, expected) {
			t.Fatalf("missing query %q in %v", expected, queries)
		}
		for _, query := range queries {
			if strings.Contains(query, "Other") {
				t.Fatalf("expanded a disabled alias in %q", query)
			}
		}
	}
	series := decisions.SearchCriteriaForQuery(item, "")
	assertQueries(releaseSearchBranches(item, series, "")[0].queries, "Local S01")
	assertQueries(automaticMissingEpisodeBranches(item, nil, nil, nil, nil)[0].queries, "Local S01E01")
	item.Seasons[0].Monitored = false
	assertQueries(releaseSearchBranches(item, series, "")[0].queries, "Local S01E01")
	episode := decisions.SearchCriteriaForQuery(item, "The Show S01E01")
	assertQueries(decisions.SearchQueriesForCriteria(seasonFallbackCriteria(episode), ""), "Local S01")
}

func TestReleaseSearchBranchesExpandsMonitoredSeasons(t *testing.T) {
	item := storage.MediaItem{
		Type:  "serie",
		Title: "The Show",
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{
			Seasons: []storage.MediaSeason{
				{Name: "Season 1", Monitored: true},
				{Name: "Season 2", Monitored: false},
			},
		},
	}
	branches := releaseSearchBranches(item, decisions.SearchCriteriaForQuery(item, ""), "")
	if len(branches) != 1 {
		t.Fatalf("len(branches) = %d, want 1", len(branches))
	}
	if branches[0].criteria.Kind != "season" || *branches[0].criteria.SeasonNumber != 1 || branches[0].criteria.SeasonName != "" {
		t.Fatalf("branch criteria = %#v, want season 1", branches[0].criteria)
	}
}

func TestReleaseSearchBranchesPrioritizesStoredSeasonName(t *testing.T) {
	item := storage.MediaItem{
		Type:  "serie",
		Title: "Attack on Titan",
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{Seasons: []storage.MediaSeason{{
			Name:         "The Final Season",
			SeasonNumber: 4,
		}}},
	}
	branches := releaseSearchBranches(item, decisions.SearchCriteriaForQuery(item, "Attack on Titan s4"), "Attack on Titan s4")
	if len(branches) != 1 || branches[0].criteria.SeasonName != "The Final Season" {
		t.Fatalf("branch = %#v, want stored season name", branches)
	}
	if got := branches[0].queries[0]; got != "Attack on Titan The Final Season" {
		t.Fatalf("first query = %q, want stored season name", got)
	}
}

func TestReleaseSearchBranchesCarriesPersistedSeasonAndEpisodeIDs(t *testing.T) {
	seasonID := uuid.New()
	episodeID := uuid.New()
	item := storage.MediaItem{
		Type:  "serie",
		Title: "The Show",
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{
			Seasons: []storage.MediaSeason{{
				ID:           &seasonID,
				Name:         "Season 1",
				SeasonNumber: 1,
				Monitored:    false,
				Episodes: []storage.MediaEpisode{{
					ID:            &episodeID,
					Name:          "Pilot",
					EpisodeNumber: 1,
					Monitored:     true,
				}},
			}},
		},
	}
	branches := releaseSearchBranches(item, decisions.SearchCriteriaForQuery(item, ""), "")
	if len(branches) != 1 {
		t.Fatalf("len(branches) = %d, want 1", len(branches))
	}
	criteria := branches[0].criteria
	if criteria.SeasonID == nil || *criteria.SeasonID != seasonID || criteria.EpisodeID == nil || *criteria.EpisodeID != episodeID {
		t.Fatalf("expected persisted ids in criteria, got %#v", criteria)
	}
}

func TestReleaseSearchBranchesExpandsMonitoredEpisodesWithoutSeasonMonitor(t *testing.T) {
	airDate := "2026-01-01"
	item := storage.MediaItem{
		Type:  "serie",
		Title: "The Show",
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{
			Seasons: []storage.MediaSeason{{
				Name: "Season 1",
				Episodes: []storage.MediaEpisode{
					{Name: "Pilot", EpisodeNumber: 1, AirDate: &airDate, Monitored: true},
					{Name: "Future", EpisodeNumber: 2, Monitored: false},
				},
			}},
		},
	}
	branches := releaseSearchBranches(item, decisions.SearchCriteriaForQuery(item, ""), "")
	if len(branches) != 1 {
		t.Fatalf("len(branches) = %d, want 1", len(branches))
	}
	if branches[0].criteria.Kind != "episode" || *branches[0].criteria.EpisodeNumber != 1 {
		t.Fatalf("branch criteria = %#v, want episode 1", branches[0].criteria)
	}
}
