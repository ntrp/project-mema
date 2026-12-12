package jobs

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"media-manager/internal/decisions"
	"media-manager/internal/indexers"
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

func TestManualNumberingBranchesUseEffectiveEpisodeCoordinates(t *testing.T) {
	item := manualNumberingSeries()
	for _, query := range []string{"The Show", "The Show S01"} {
		branches := releaseSearchBranches(item, decisions.SearchCriteriaForQuery(item, query), query)
		if len(branches) != 3 {
			t.Fatalf("%q branches=%+v", query, branches)
		}
		for i, expected := range []string{"The Show E1111", "The Show S00E07", "The Show S02E01"} {
			if !slices.Contains(branches[i].queries, expected) || branches[i].criteria.EpisodeID == nil || *branches[i].criteria.EpisodeID != *item.Seasons[0].Episodes[i].ID {
				t.Fatalf("missing %s or original ID: %+v", expected, branches[i])
			}
		}
	}
	criteria := decisions.SearchCriteriaForQuery(item, "The Show S01E02")
	branches := releaseSearchBranches(item, criteria, "The Show S01E02")
	if len(branches) != 1 || slices.Contains(branches[0].queries, "The Show S01E02") || !slices.Contains(branches[0].queries, "The Show S00E07") {
		t.Fatalf("episode branches=%+v", branches)
	}
	if shouldFallbackEpisodeToSeason(item, criteria, nil, nil, nil, nil) {
		t.Fatal("manual episode incorrectly expanded into a season pack")
	}
	item.FileFacts = []storage.MediaFileFact{{EpisodeID: item.Seasons[0].Episodes[1].ID}}
	if branches := automaticMissingEpisodeBranches(item, nil, nil, nil, nil); len(branches) != 2 || !slices.Contains(branches[0].queries, "The Show E1111") {
		t.Fatalf("missing branches=%+v", branches)
	}
}

func TestManualNumberingSearchQueriesUseOnlyEffectiveCoordinates(t *testing.T) {
	ctx, store := jobsTestStore(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := strings.ToLower(r.URL.Query().Get("q"))
		if q != "the show s00e07" && q != "the show s0e7" {
			t.Errorf("unexpected indexer query %q", q)
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(rssSyncFeed("The.Show.S00E07.1080p.WEBDL", "https://indexer.test/7")))
	}))
	t.Cleanup(server.Close)
	_, err := store.CreateIndexer(ctx, storage.IndexerInput{
		DefinitionID: "generic-newznab", Name: "Test", Implementation: "Newznab", ImplementationName: "Newznab",
		Protocol: "usenet", BaseURL: server.URL, APIKey: stringPtr("key"), Categories: []int32{5000}, Priority: 1,
		Enabled: true, SupportsSearch: true, AppProfileID: "default",
	})
	if err != nil {
		t.Fatal(err)
	}
	metadata := automaticPlanSeries(1).MediaMetadataSnapshot
	metadata.Seasons[0].Episodes[0].Name = ""
	item, err := store.CreateMediaItem(ctx, storage.MediaItemInput{
		Type: "serie", ContentKind: "anime", Title: "The Show", NumberingStrategy: stringPtr("manual"), Monitored: true,
		MediaMetadataSnapshot: metadata,
	})
	if err != nil {
		t.Fatal(err)
	}
	season := item.Seasons[0]
	episode := season.Episodes[0]
	item, err = store.SetEpisodeNumberOverride(ctx, item.ID, storage.EpisodeNumberOverride{
		SeasonID: *season.ID, EpisodeID: *episode.ID, SeasonNumber: int32Ptr(0), EpisodeNumber: int32Ptr(7),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, manual := range []bool{false, true} {
		query := item.Title
		if manual {
			query += " S01E01"
		}
		rows, problems, err := searchReleases(ctx, store, indexers.NewService(server.Client()), item, query, nil, manual)
		if err != nil || len(problems) != 0 || len(rows) != 1 {
			t.Fatalf("manual=%v releases=%v problems=%v err=%v", manual, rows, problems, err)
		}
		row := rows[0]
		if row.EpisodeID == nil || *row.EpisodeID != *episode.ID || row.RequestedSeason == nil || *row.RequestedSeason != 0 || row.RequestedEpisode == nil || *row.RequestedEpisode != 7 {
			t.Fatalf("release missing effective coordinates or original ID %+v", row)
		}
	}
}
