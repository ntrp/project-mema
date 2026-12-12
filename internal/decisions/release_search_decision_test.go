package decisions

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"media-manager/internal/storage"
)

func TestEnabledAliasesDriveBothQueryExpansionAndReleaseMatching(t *testing.T) {
	for kind, title := range map[string]string{
		"canonical": "A Journey", "romaji": "Sousou no Frieren", "english": "Beyond Journey's End",
		"native": "葬送のフリーレン", "synonym": "The Mage", "release_title": "The.Elven.Mage",
	} {
		t.Run(kind, func(t *testing.T) {
			item := storage.MediaItem{
				Type: "movie", ContentKind: "anime", Title: "Frieren",
				Aliases: []storage.MediaItemAlias{{Alias: title, Kind: kind, Local: kind == "release_title"}},
			}
			candidate := storage.ReleaseCandidateInput{Title: title + ".2023.1080p.WEBDL"}
			for _, enabled := range []bool{true, false, true} {
				item.Aliases[0].Disabled = !enabled
				criteria := SearchCriteriaForQuery(item, item.Title)
				queries := SearchQueriesForCriteria(criteria, item.Title)
				if slices.Contains(queries, title) != enabled || !slices.Contains(queries, item.Title) {
					t.Fatalf("enabled=%t, queries=%v", enabled, queries)
				}
				match := EvaluateReleaseCandidateInputMatch(item, candidate)
				if (match.Severity != "error") != enabled {
					t.Fatalf("enabled=%t, got %s: %v", enabled, match.Severity, match.Details)
				}
			}
		})
	}
}

func TestAliasMatchingKeepsNativeTitlesDistinctAndRespectsEachSource(t *testing.T) {
	item := storage.MediaItem{
		Type: "serie", ContentKind: "anime", Title: "Primary",
		Aliases: []storage.MediaItemAlias{
			{Alias: "星の旅２", Kind: "native", Disabled: true},
			{Alias: "星の旅 2", Kind: "release_title", Local: true},
		},
	}
	candidate := storage.ReleaseCandidate{Title: "星の旅２.S01E01.1080p.WEBDL"}
	if match := EvaluateReleaseMatch(item, candidate); match.Severity == "error" {
		t.Fatalf("enabled alternate source failed: %v", match.Details)
	}
	other := storage.ReleaseCandidate{Title: "海の旅２.S01E01.1080p.WEBDL"}
	if match := EvaluateReleaseMatch(item, other); match.Severity != "error" {
		t.Fatal("unrelated native titles matched by their numeric suffix")
	}
	item.Aliases[1].Disabled = true
	if match := EvaluateReleaseMatch(item, candidate); match.Severity != "error" {
		t.Fatal("two disabled aliases still matched")
	}
	candidate.Title = "Primary.S01E01.1080p.WEBDL"
	if match := EvaluateReleaseMatch(item, candidate); match.Severity == "error" {
		t.Fatalf("primary title failed: %v", match.Details)
	}
}

func TestSCNMedia002SearchCriteriaForMoviesAndSeries(t *testing.T) {
	year := int32(2026)
	movie := storage.MediaItem{Type: "movie", Title: "Scenario Movie", Year: &year}
	series := storage.MediaItem{Type: "serie", Title: "Scenario Series", Year: &year}

	if query := SearchQueryForMediaItem(movie); query != "Scenario Movie 2026" {
		t.Fatalf("movie query = %q", query)
	}
	if query := SearchQueryForMediaItem(storage.MediaItem{Title: "No Year"}); query != "No Year" {
		t.Fatalf("no-year query = %q", query)
	}

	episode := SearchCriteriaForQuery(series, "Scenario.Series.S02E03")
	if episode.Kind != "episode" || *episode.SeasonNumber != 2 || *episode.EpisodeNumber != 3 {
		t.Fatalf("episode criteria = %#v", episode)
	}
	season := SearchCriteriaForQuery(series, "Scenario.Series.S02")
	if season.Kind != "season" || *season.SeasonNumber != 2 || season.EpisodeNumber != nil {
		t.Fatalf("season criteria = %#v", season)
	}
	if all := SearchCriteriaForQuery(series, "Scenario Series"); all.Kind != "serie" {
		t.Fatalf("series criteria = %#v", all)
	}
}

func TestSCNMedia002SearchQueryVariantsDeduplicateOriginal(t *testing.T) {
	season := int32(2)
	episode := int32(3)
	queries := SearchQueriesForCriteria(ReleaseSearchCriteria{
		Kind:          "episode",
		Title:         "Scenario Series",
		SeasonNumber:  &season,
		EpisodeNumber: &episode,
	}, "Scenario Series S02E03")

	want := []string{"Scenario Series S02E03", "Scenario Series s2e3"}
	if len(queries) != len(want) {
		t.Fatalf("queries = %#v, want %#v", queries, want)
	}
	for index, expected := range want {
		if queries[index] != expected {
			t.Fatalf("queries[%d] = %q, want %q", index, queries[index], expected)
		}
	}
}

func TestSCNMedia002CandidateInputMatchPreservesMetadata(t *testing.T) {
	seeders := int32(12)
	peers := int32(20)
	publishedAt := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	match := EvaluateReleaseCandidateInputMatchWithContext(
		storage.MediaItem{Type: "movie", Title: "Scenario Movie"},
		storage.ReleaseCandidateInput{
			Title:           "Scenario.Movie.2026.1080p.WEBDL",
			IndexerProtocol: "torrent",
			SizeBytes:       5,
			Seeders:         &seeders,
			Peers:           &peers,
			PublishedAt:     &publishedAt,
		},
		&storage.MediaProfile{QualityIDs: []string{"webdl-1080p"}},
		nil,
	)

	if match.Severity != "info" {
		t.Fatalf("expected info, got %q: %v", match.Severity, match.Details)
	}
	if len(match.RankContributors) == 0 {
		t.Fatalf("expected rank contributors, got %#v", match.RankContributors)
	}
}

func TestSCNMedia002CandidateInputMatchDefaultsToNoProfileContext(t *testing.T) {
	match := EvaluateReleaseCandidateInputMatch(
		storage.MediaItem{Type: "movie", Title: "Scenario Movie"},
		storage.ReleaseCandidateInput{Title: "Scenario.Movie.2026.1080p.WEBDL"},
	)

	if match.Severity != "info" {
		t.Fatalf("expected info, got %q: %v", match.Severity, match.Details)
	}
	if match.QualityID != "webdl-1080p" {
		t.Fatalf("quality id = %q, want webdl-1080p", match.QualityID)
	}
}

func TestSCNMedia002CurrentFileDowngradeReturnsWarning(t *testing.T) {
	match := EvaluateReleaseMatch(
		storage.MediaItem{
			Type:      "movie",
			Title:     "Scenario Movie",
			FilePaths: []string{"Scenario.Movie.2026.2160p.Remux.mkv"},
		},
		storage.ReleaseCandidate{Title: "Scenario.Movie.2026.1080p.WEBDL"},
	)

	if match.Severity != "warning" {
		t.Fatalf("expected warning, got %q: %v", match.Severity, match.Details)
	}
}

func TestSCNMedia002SeasonPackPreferenceBreaksReleaseTie(t *testing.T) {
	season := int32(1)
	profile := storage.MediaProfile{
		QualityIDs:           []string{"webdl-1080p"},
		SeriesPackPreference: "preferPacks",
	}
	decision, ok := NewEngine().ChooseReleaseWithProfile(
		storage.MediaItem{Type: "serie", Title: "Scenario Series"},
		&profile,
		nil,
		[]storage.ReleaseCandidateInput{
			{
				Title:           "Scenario.Series.S01E01.1080p.WEBDL",
				SearchKind:      "season",
				RequestedSeason: &season,
				SizeBytes:       10,
			},
			{
				Title:           "Scenario.Series.S01.1080p.WEBDL",
				SearchKind:      "season",
				RequestedSeason: &season,
				SizeBytes:       10,
			},
		},
	)

	if !ok {
		t.Fatal("expected release decision")
	}
	if decision.Release.Title != "Scenario.Series.S01.1080p.WEBDL" {
		t.Fatalf("expected season pack, got %q", decision.Release.Title)
	}
}

func TestSCNMedia002EngineDetectsHighestMatchingQuality(t *testing.T) {
	engine := NewEngine()

	if quality := engine.detectQuality("Scenario.Movie.2026.WEBDL-1080p-GRP"); quality.id != "webdl-1080p" {
		t.Fatalf("webdl quality = %#v", quality)
	}
	if quality := engine.detectQuality("Scenario.Movie.2026.Remux-2160p-GRP"); quality.id != "remux-2160p" {
		t.Fatalf("remux quality = %#v", quality)
	}
	if quality := engine.detectQuality("Scenario.Movie.2026.SourceFree-GRP"); quality.id != "" {
		t.Fatalf("unknown quality = %#v", quality)
	}
}

func manualNumberingSeries() storage.MediaItem {
	seasonID, episodeID := uuid.New(), uuid.New()
	strategy := "manual"
	absolute, providerNumber := int32(1234), int32(14)
	return storage.MediaItem{
		Title: "The Show", Type: "serie", ContentKind: "anime", NumberingStrategy: &strategy,
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{Seasons: []storage.MediaSeason{{
			ID: &seasonID, SeasonNumber: 2, Episodes: []storage.MediaEpisode{{ID: &episodeID, EpisodeNumber: 1}},
		}}},
		EpisodeNumbering:       []storage.MediaEpisodeNumbering{{ProviderName: "anidb", EpisodeID: episodeID, SeasonID: &seasonID, AbsoluteNumber: &providerNumber}},
		EpisodeNumberOverrides: []storage.EpisodeNumberOverride{{EpisodeID: episodeID, SeasonID: seasonID, AbsoluteNumber: &absolute}},
	}
}
func TestManualNumberingPrefersOverridesThenProviderThenLibrary(t *testing.T) {
	item := manualNumberingSeries()
	episodeID := item.Seasons[0].Episodes[0].ID
	verify := func(query, accept, reject string) {
		t.Helper()
		const original = "The Show S02E01"
		criteria := SearchCriteriaForQuery(item, original)
		queries := SearchQueriesForCriteria(criteria, original)
		if !slices.Contains(queries, query) || (query != original && slices.Contains(queries, original)) || criteria.EpisodeID == nil || *criteria.EpisodeID != *episodeID {
			t.Fatalf("criteria=%+v queries=%v", criteria, queries)
		}
		candidate := storage.ReleaseCandidate{Title: accept, SearchKind: "episode", RequestedSeason: criteria.SeasonNumber, RequestedEpisode: criteria.EpisodeNumber, EpisodeID: episodeID}
		if match := EvaluateReleaseMatch(item, candidate); match.Severity == "error" || match.MatchedEpisodeID == nil || *match.MatchedEpisodeID != *episodeID {
			t.Fatalf("expected %q to match: %+v", accept, match)
		}
		candidate.Title = reject
		if match := EvaluateReleaseMatch(item, candidate); match.Severity != "error" {
			t.Fatalf("superseded release accepted %q", reject)
		}
	}
	verify("The Show E1234", "The.Show.1234.1080p.WEBDL", "The.Show.S02E01.1080p.WEBDL")
	verify("The Show - 1234", "The Show - 1234", "The Show S01E1234")
	season, episode := int32(0), int32(5)
	local := &item.EpisodeNumberOverrides[0]
	local.AbsoluteNumber, local.SeasonNumber, local.EpisodeNumber = nil, &season, &episode
	verify("The Show S00E05", "The.Show.S00E05.1080p.WEBDL", "The Show - 14")
	item.EpisodeNumberOverrides = nil
	verify("The Show E014", "The Show - 14", "The Show - 1234")
	item.EpisodeNumbering = nil
	verify("The Show S02E01", "The.Show.S02E01.1080p.WEBDL", "The Show - 14")
}

func TestManualNumberingResolvesUntargetedReleasesAndIgnoresInactiveOverrides(t *testing.T) {
	item := manualNumberingSeries()
	for _, title := range []string{"The Show - 14", "The Show S02E01", "The Show E012"} {
		if match := EvaluateReleaseMatch(item, storage.ReleaseCandidate{Title: title}); match.Severity != "error" {
			t.Fatalf("unexpected match for %q: %+v", title, match)
		}
	}
	if match := EvaluateReleaseMatch(item, storage.ReleaseCandidate{Title: "The Show - 1234"}); match.Severity == "error" || match.MatchedEpisodeID == nil {
		t.Fatalf("missing episode ID %+v", match)
	}
	if criteria := SearchCriteriaForQuery(item, "The Show - 1234"); criteria.EpisodeID == nil {
		t.Fatalf("missing episode ID %+v", criteria)
	}
	for _, query := range []string{"The Show 2024", "The Show 1080p", "The Show 2160"} {
		if criteria := SearchCriteriaForQuery(item, query); criteria.Kind != "serie" {
			t.Fatalf("mistook %q for episode %+v", query, criteria)
		}
	}
	numericTitle := item
	numericTitle.Title = "Mob Psycho 100"
	year := int32(2016)
	numericTitle.Year = &year
	for _, query := range []string{"mob psycho 100", SearchQueryForMediaItem(numericTitle)} {
		if criteria := SearchCriteriaForQuery(numericTitle, query); criteria.Kind != "serie" {
			t.Fatalf("mistook series title %q for episode %+v", query, criteria)
		}
	}
	*item.NumberingStrategy = "tmdb_season_episode"
	if criteria := SearchCriteriaForQuery(item, "The Show S02E01"); criteria.SeasonNumber == nil || *criteria.SeasonNumber != 2 || *criteria.EpisodeNumber != 1 {
		t.Fatalf("inactive override %+v", criteria)
	}
}
