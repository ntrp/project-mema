package storage

import (
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

func TestAnimeProviderSelectionsPersistAndFollowSourceOnRefresh(t *testing.T) {
	ctx, store := testDBStore(t)
	primary := MediaItemInput{
		Title: "Original", Type: "serie", ContentKind: "anime", Monitored: true,
		ExternalProvider: stringPtr("tmdb"), ExternalID: stringPtr("12"), Year: int32Ptr(2020),
		PosterPath: stringPtr("/first.jpg"), MediaMetadataSnapshot: MediaMetadataSnapshot{
			ReleaseDate: stringPtr("2020-03-04"),
			Seasons:     []MediaSeason{{Name: "Season 1", SeasonNumber: 1}},
		},
	}
	item, err := store.CreateMediaItem(ctx, primary)
	if err != nil {
		t.Fatal(err)
	}
	before := item.ProviderMappings[0]
	if before.Facts["title"] != primary.Title || before.Facts["year"] != "2020" || before.Facts["posterPath"] != "/first.jpg" {
		t.Fatalf("missing original provider facts: %v", before.Facts)
	}
	raw := map[string]any{"raw": map[string]any{"title": "Original raw title", "unrelated": "unchanged"}}
	facts := map[string]string{
		"title": "Alternative", "year": "2021", "releaseDate": "2021-06-07", "firstAirDate": "2021-06-08",
		"posterPath": "/second.jpg", "backdropPath": "/wide.jpg",
	}
	primary.ProviderMappings = []MediaProviderMappingInput{
		{ProviderName: "tmdb", ExternalID: "12", Canonical: true},
		{ProviderName: "tvdb", ExternalID: "24", Facts: facts, Source: raw},
	}
	item, err = store.UpdateMediaItemMetadata(ctx, item.ID, primary)
	if err != nil {
		t.Fatal(err)
	}
	selected := item.ProviderMappings[1].ID
	for _, field := range []string{"canonical", "title", "year", "releaseDate", "firstAirDate", "posterPath", "backdropPath"} {
		item, err = store.SelectAnimeProvider(ctx, item.ID, field, &selected, "")
		if err != nil || item.ProviderSelections[field] != selected {
			t.Fatalf("select %s: %v, %v", field, item.ProviderSelections, err)
		}
	}
	item, err = store.SelectAnimeProvider(ctx, item.ID, "numberingStrategy", nil, "tvdb_season_episode")
	if err != nil {
		t.Fatal(err)
	}
	if item.Title != "Alternative" || *item.Year != 2021 || *item.ReleaseDate != "2021-06-07" || *item.FirstAirDate != "2021-06-08" ||
		*item.PosterPath != "/second.jpg" || *item.BackdropPath != "/wide.jpg" || *item.ExternalProvider != "tvdb" || *item.ExternalID != "24" {
		t.Fatalf("unexpected effective values %+v", item)
	}
	choice := item.ProviderMappings[0]
	if choice.ID != selected || !choice.Canonical || item.ProviderMappings[1].Canonical || !reflect.DeepEqual(choice.Source, raw) ||
		!reflect.DeepEqual(choice.Facts, facts) || !reflect.DeepEqual(item.ProviderMappings[1].Facts, before.Facts) {
		t.Fatalf("provider evidence mutated: %+v", item.ProviderMappings)
	}
	// A stale refresh still targets TMDB. Only the new TVDB title should change.
	primary.ProviderMappings[1].Facts = map[string]string{"title": "New title"}
	if _, err := store.UpdateMediaItemMetadata(ctx, item.ID, primary); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.GetMediaItem(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Title != "New title" || *loaded.Year != 2021 || *loaded.ExternalProvider != "tvdb" || *loaded.NumberingStrategy != "tvdb_season_episode" ||
		loaded.ProviderMappings[0].ID != selected || !loaded.ProviderMappings[0].Canonical || loaded.ProviderMappings[1].Canonical ||
		!reflect.DeepEqual(loaded.ProviderSelections, item.ProviderSelections) || !reflect.DeepEqual(loaded.ProviderMappings[0].Source, raw) {
		t.Fatalf("refresh lost choices: %+v", loaded)
	}
	restored, err := store.SelectAnimeProvider(ctx, item.ID, "title", &before.ID, "")
	if err != nil || restored.Title != "Original" || *restored.ExternalProvider != "tvdb" {
		t.Fatalf("independent selection failed: %v %v", restored.ProviderSelections, err)
	}
	if _, err := store.pool.Exec(ctx, "update app.media_provider_mappings set canonical=true where id=$1", before.ID); err == nil {
		t.Fatal("duplicate canonical mapping bypassed the unique index")
	}
	seasons, err := store.ListMediaSeriesSeasons(ctx, item.ID)
	if err != nil || len(seasons) != 1 {
		t.Fatalf("expected a stored season, got %v: %v", seasons, err)
	}
	season, err := store.queries.UpsertMediaProviderMapping(ctx, providerMappingParams(item.ID, MediaProviderMappingInput{
		EntityType: "season", SeasonID: &seasons[0].ID, ProviderName: "tmdb", ExternalID: "123", Canonical: true,
	}))
	if err != nil || !season.Canonical {
		t.Fatalf("season should have its own canonical mapping: %v", err)
	}
	if _, err := store.SelectAnimeProvider(ctx, item.ID, "canonical", &season.ID, ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("cannot promote a season mapping to canonical item: %v", err)
	}
}

func TestAnimeProviderSelectionRejectsInvalidSourcesAndStrategies(t *testing.T) {
	ctx, store := testDBStore(t)
	standard, err := store.CreateMediaItem(ctx, MediaItemInput{Type: "movie", Title: "Standard", ExternalProvider: stringPtr("tmdb"), ExternalID: stringPtr("20")})
	if err != nil {
		t.Fatal(err)
	}
	item, err := store.CreateMediaItem(ctx, MediaItemInput{
		Type: "movie", ContentKind: "anime", Title: "Movie", ProviderMappings: []MediaProviderMappingInput{
			{ProviderName: "tmdb", ExternalID: "13", Canonical: true},
			{ProviderName: "anilist", ProviderEntityType: "serie", ExternalID: "23", Facts: map[string]string{"title": "Wrong type"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	current, wrong := item.ProviderMappings[0].ID, item.ProviderMappings[1].ID
	foreign := standard.ProviderMappings[0].ID
	for _, tc := range []struct {
		id       uuid.UUID
		field    string
		mapping  *uuid.UUID
		strategy string
		want     error
	}{
		{item.ID, "canonical", &foreign, "", ErrNotFound},
		{item.ID, "canonical", &wrong, "", ErrInvalidInput},
		{item.ID, "title", &wrong, "", ErrInvalidInput},
		{item.ID, "posterPath", &current, "", ErrInvalidInput},
		{item.ID, "raw", &current, "", ErrInvalidInput},
		{item.ID, "title", nil, "", ErrInvalidInput},
		{item.ID, "canonical", &current, "manual", ErrInvalidInput},
		{item.ID, "numberingStrategy", nil, "manual", ErrInvalidInput},
		{standard.ID, "canonical", &foreign, "", ErrInvalidInput},
		{uuid.New(), "canonical", &current, "", ErrNotFound},
	} {
		if _, err := store.SelectAnimeProvider(ctx, tc.id, tc.field, tc.mapping, tc.strategy); !errors.Is(err, tc.want) {
			t.Fatalf("%s: got %v, want %v", tc.field, err, tc.want)
		}
	}
	got, err := store.GetMediaItem(ctx, item.ID)
	if err != nil || len(got.ProviderSelections) != 0 || !reflect.DeepEqual(item.ProviderMappings, got.ProviderMappings) {
		t.Fatalf("rejected selections mutated data %v: %v", got.ProviderSelections, err)
	}
}

func TestNormalizeMediaItemOptions(t *testing.T) {
	seriesType := "weird"
	input := normalizeMediaItemOptions(MediaItemInput{
		Type:                "serie",
		MonitorMode:         "invalid",
		SeriesType:          &seriesType,
		MinimumAvailability: "soon",
	})

	if input.MonitorMode != "all_episodes" || !input.Monitored {
		t.Fatalf("expected series monitor fallback with monitored=true, got mode=%q monitored=%v", input.MonitorMode, input.Monitored)
	}
	if input.SeriesType == nil || *input.SeriesType != "standard" {
		t.Fatalf("expected standard series type fallback, got %#v", input.SeriesType)
	}
	if input.MinimumAvailability != "released" {
		t.Fatalf("expected released availability fallback, got %q", input.MinimumAvailability)
	}
}

func TestNormalizeMediaItemOptionsForUnmonitoredMovie(t *testing.T) {
	input := normalizeMediaItemOptions(MediaItemInput{
		Type:        "movie",
		MonitorMode: "none",
	})

	if input.MonitorMode != "none" || input.Monitored {
		t.Fatalf("expected movie none monitor mode with monitored=false, got mode=%q monitored=%v", input.MonitorMode, input.Monitored)
	}
	if input.SeriesType != nil {
		t.Fatalf("expected movie series type to be cleared, got %#v", input.SeriesType)
	}
}

func TestNormalizeMediaRequestOptions(t *testing.T) {
	seriesType := "daily"
	input := normalizeMediaRequestOptions(MediaRequestInput{
		Type:                "serie",
		MonitorMode:         "future_episodes",
		SeriesType:          &seriesType,
		MinimumAvailability: "in_cinema",
		Tags:                []string{"ignored"},
	})

	if input.MonitorMode != "all_episodes" {
		t.Fatalf("expected request monitor mode to use default, got %q", input.MonitorMode)
	}
	if input.SeriesType != nil {
		t.Fatalf("expected request series type to be cleared, got %#v", input.SeriesType)
	}
	if input.MinimumAvailability != "released" {
		t.Fatalf("expected released availability default, got %q", input.MinimumAvailability)
	}
	if input.Tags != nil {
		t.Fatalf("expected request tags to be cleared, got %#v", input.Tags)
	}
}

func TestNormalizeMediaRequestApprovalOptions(t *testing.T) {
	seriesType := "daily"
	input := NormalizeMediaRequestApprovalOptions("serie", MediaRequestApprovalInput{
		MonitorMode:         "future_episodes",
		SeriesType:          &seriesType,
		MinimumAvailability: "in_cinema",
	})

	if input.MonitorMode != "future_episodes" {
		t.Fatalf("expected approval monitor mode to be preserved, got %q", input.MonitorMode)
	}
	if input.SeriesType == nil || *input.SeriesType != "daily" {
		t.Fatalf("expected daily series type, got %#v", input.SeriesType)
	}
	if input.MinimumAvailability != "in_cinema" {
		t.Fatalf("expected in_cinema availability, got %q", input.MinimumAvailability)
	}
}

func TestSCNMedia007SeasonMonitorPatchUpdatesEpisodes(t *testing.T) {
	season := MediaSeason{
		Name:      "Season 1",
		Monitored: true,
		Episodes: []MediaEpisode{
			{Name: "Pilot", EpisodeNumber: 1, Monitored: true},
			{Name: "Second", EpisodeNumber: 2, Monitored: true},
		},
	}

	monitored := false
	applySeasonMonitorPatch(&season, MediaItemOptionsInput{SeasonMonitored: &monitored})
	if season.Monitored {
		t.Fatal("expected season to be unmonitored")
	}
	for _, episode := range season.Episodes {
		if episode.Monitored {
			t.Fatalf("expected all episodes to be unmonitored, got %#v", season.Episodes)
		}
	}
}

func TestSCNMedia007EpisodeMonitorPatchUpdatesSeasonState(t *testing.T) {
	seasons := []MediaSeason{
		{
			Name:      "Season 1",
			Monitored: true,
			Episodes: []MediaEpisode{
				{Name: "Pilot", EpisodeNumber: 1, Monitored: true},
				{Name: "Second", EpisodeNumber: 2, Monitored: false},
			},
		},
	}

	seasonName := "Season 1"
	episodeNumber := int32(1)
	episodeMonitored := false
	next, updated := mediaItemUpdateSeasons(seasons, MediaItemOptionsInput{
		MonitorSeasonName:    &seasonName,
		MonitorEpisodeNumber: &episodeNumber,
		EpisodeMonitored:     &episodeMonitored,
	})

	if !updated || next == nil {
		t.Fatal("expected matching season to update")
	}
	if (*next)[0].Monitored || (*next)[0].Episodes[0].Monitored {
		t.Fatalf("expected season and first episode to be unmonitored, got %#v", (*next)[0])
	}
	if (*next)[0].Episodes[1].Monitored {
		t.Fatalf("expected second episode to remain unmonitored, got %#v", (*next)[0])
	}
	if seasons[0].Episodes[0].Monitored != true {
		t.Fatalf("expected original season slice to remain unchanged, got %#v", seasons[0])
	}
}

func TestSCNMedia007SeasonPayloadAndOptionalInputs(t *testing.T) {
	if payload, err := mediaItemSeasonsPayload(nil); err != nil || string(payload) != "[]" {
		t.Fatalf("nil seasons payload = %q err=%v", payload, err)
	}

	seasons := []MediaSeason{{Name: "Season 1", Monitored: true}}
	payload, err := mediaItemSeasonsPayload(&seasons)
	if err != nil {
		t.Fatalf("season payload: %v", err)
	}
	if string(payload) != `[{"name":"Season 1","monitored":true}]` {
		t.Fatalf("season payload = %s", payload)
	}

	blank := "  "
	if optionalTrimmed(&blank) != nil {
		t.Fatal("expected blank optional value to be omitted")
	}
	availability := "soon"
	if got := optionalMinimumAvailability(&availability); got == nil || *got != "released" {
		t.Fatalf("expected invalid availability fallback, got %#v", got)
	}
}
