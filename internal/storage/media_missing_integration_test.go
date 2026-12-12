package storage

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func animeSeriesWithSpecial(t *testing.T, store *SettingsStore, title string) (MediaItemInput, MediaItem) {
	t.Helper()
	input := MediaItemInput{
		Title: title, Type: "serie", ContentKind: "anime", Monitored: true,
		ExternalProvider: stringPtr("tmdb"), ExternalID: stringPtr(uuid.NewString()),
		MediaMetadataSnapshot: MediaMetadataSnapshot{Seasons: []MediaSeason{
			{Name: "Specials", SeasonNumber: 0, Episodes: []MediaEpisode{{EpisodeNumber: 1, Name: "OVA"}}},
			{Name: "Season 1", SeasonNumber: 1, Episodes: []MediaEpisode{{EpisodeNumber: 1, Name: "Pilot"}}},
		}},
	}
	item, err := store.CreateMediaItem(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if len(item.Seasons) != 2 || item.Seasons[0].SeasonNumber != 0 || len(item.Seasons[0].Episodes) != 1 {
		t.Fatalf("special lost its identity: %+v", item.Seasons)
	}
	return input, item
}

func TestEpisodeNumberOverrideSurvivesRefreshWithoutReplacingProviderFacts(t *testing.T) {
	ctx, store := testDBStore(t)
	input, item := animeSeriesWithSpecial(t, store, "Numbered OVA")
	season := item.Seasons[0]
	episode := *season.Episodes[0].ID
	input.EpisodeNumbering = []MediaEpisodeNumberingInput{{
		SeasonID: season.ID, EpisodeID: episode, ProviderName: "anidb", NumberingScheme: "absolute",
		AbsoluteNumber: int32Ptr(27), Source: map[string]any{"externalId": "998", "originalNumber": "S1"},
	}}
	fresh, err := store.UpdateMediaItemMetadata(ctx, item.ID, input)
	if err != nil || len(fresh.EpisodeNumbering) != 1 {
		t.Fatalf("save provider evidence: %+v, %v", fresh.EpisodeNumbering, err)
	}
	local := EpisodeNumberOverride{
		SeasonID: *season.ID, EpisodeID: episode, SeasonNumber: int32Ptr(0), EpisodeNumber: int32Ptr(7),
		Note: stringPtr("  Special edition  "),
	}
	saved, err := store.SetEpisodeNumberOverride(ctx, item.ID, local)
	local.Note = stringPtr("Special edition")
	if err != nil || !reflect.DeepEqual(saved.EpisodeNumberOverrides, []EpisodeNumberOverride{local}) ||
		!reflect.DeepEqual(saved.EpisodeNumbering, fresh.EpisodeNumbering) ||
		!reflect.DeepEqual(saved.NumberingStrategy, fresh.NumberingStrategy) {
		t.Fatalf("unexpected state after override: %+v, %v", saved.EpisodeNumberOverrides, err)
	}
	// Provider refreshes may update their own facts, never the independent local choice.
	input.EpisodeNumbering[0].AbsoluteNumber = int32Ptr(29)
	updated, err := store.UpdateMediaItemMetadata(ctx, item.ID, input)
	if err != nil || !reflect.DeepEqual(updated.EpisodeNumberOverrides, saved.EpisodeNumberOverrides) ||
		len(updated.EpisodeNumbering) != 1 || *updated.EpisodeNumbering[0].AbsoluteNumber != 29 {
		t.Fatalf("refresh altered the local choice or failed to update provider facts: %v", err)
	}
	local.SeasonNumber, local.EpisodeNumber, local.AbsoluteNumber = nil, nil, int32Ptr(1002)
	local.Note = stringPtr("  ")
	edited, err := store.SetEpisodeNumberOverride(ctx, item.ID, local)
	local.Note = nil
	if err != nil || !reflect.DeepEqual(edited.EpisodeNumberOverrides, []EpisodeNumberOverride{local}) ||
		!reflect.DeepEqual(edited.EpisodeNumbering, updated.EpisodeNumbering) {
		t.Fatalf("unexpected state after edit: %+v, %v", edited.EpisodeNumberOverrides, err)
	}
	for range 2 {
		cleared, err := store.ClearEpisodeNumberOverride(ctx, item.ID, local.SeasonID, episode)
		if err != nil || len(cleared.EpisodeNumberOverrides) != 0 || !reflect.DeepEqual(cleared.EpisodeNumbering, updated.EpisodeNumbering) {
			t.Fatalf("clear changed provider facts: %+v, %v", cleared.EpisodeNumbering, err)
		}
	}
}

func TestEpisodeNumberOverrideRejectsCrossItemAndInvalidInput(t *testing.T) {
	ctx, store := testDBStore(t)
	_, item := animeSeriesWithSpecial(t, store, "Home")
	_, other := animeSeriesWithSpecial(t, store, "Away")
	seasonID := *item.Seasons[0].ID
	episodeID := *item.Seasons[0].Episodes[0].ID
	local := EpisodeNumberOverride{SeasonID: seasonID, EpisodeID: episodeID, AbsoluteNumber: int32Ptr(9)}
	if _, err := store.SetEpisodeNumberOverride(ctx, item.ID, local); err != nil {
		t.Fatal(err)
	}
	reject := func(id, season, episode uuid.UUID, want error) {
		t.Helper()
		wrong := local
		wrong.SeasonID, wrong.EpisodeID = season, episode
		if _, err := store.SetEpisodeNumberOverride(ctx, id, wrong); !errors.Is(err, want) {
			t.Fatalf("set returned %v, want %v", err, want)
		}
		if _, err := store.ClearEpisodeNumberOverride(ctx, id, season, episode); !errors.Is(err, want) {
			t.Fatalf("clear returned %v, want %v", err, want)
		}
	}
	for _, invalid := range []MediaItemInput{
		{Type: "movie", ContentKind: "anime", Title: "Anime movie"},
		{Type: "serie", ContentKind: "standard", Title: "Non-anime"},
	} {
		row, err := store.CreateMediaItem(ctx, invalid)
		if err != nil {
			t.Fatal(err)
		}
		reject(row.ID, seasonID, episodeID, ErrInvalidInput)
	}
	reject(uuid.New(), seasonID, episodeID, ErrNotFound)
	reject(other.ID, seasonID, episodeID, ErrNotFound)
	reject(item.ID, *other.Seasons[0].ID, episodeID, ErrNotFound)
	reject(item.ID, *item.Seasons[1].ID, episodeID, ErrNotFound)
	reject(item.ID, seasonID, *other.Seasons[0].Episodes[0].ID, ErrNotFound)
	for _, invalid := range []EpisodeNumberOverride{
		{}, {SeasonNumber: int32Ptr(1)}, {EpisodeNumber: int32Ptr(1)},
		{SeasonNumber: int32Ptr(0), EpisodeNumber: int32Ptr(1), AbsoluteNumber: int32Ptr(2)},
		{SeasonNumber: int32Ptr(-1), EpisodeNumber: int32Ptr(1)},
		{SeasonNumber: int32Ptr(10000), EpisodeNumber: int32Ptr(1)},
		{SeasonNumber: int32Ptr(1), EpisodeNumber: int32Ptr(0)},
		{SeasonNumber: int32Ptr(1), EpisodeNumber: int32Ptr(100000)},
		{AbsoluteNumber: int32Ptr(0)}, {AbsoluteNumber: int32Ptr(100000)},
		{AbsoluteNumber: int32Ptr(1), Note: stringPtr(strings.Repeat("映", 501))},
		{AbsoluteNumber: int32Ptr(1), Note: stringPtr("bad\x00note")},
	} {
		invalid.SeasonID, invalid.EpisodeID = seasonID, episodeID
		if _, err := store.SetEpisodeNumberOverride(ctx, item.ID, invalid); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("set %+v returned %v", invalid, err)
		}
	}
	after, err := store.GetMediaItem(ctx, item.ID)
	if err != nil || !reflect.DeepEqual(after.EpisodeNumberOverrides, []EpisodeNumberOverride{local}) {
		t.Fatalf("failed writes changed overrides: %+v, %v", after.EpisodeNumberOverrides, err)
	}
}

func TestRepeatImportKeepsAnimeProviderSelections(t *testing.T) {
	ctx, store := testDBStore(t)
	input := MediaItemInput{
		Title: "Rediscovered", Type: "serie", ContentKind: "anime", Monitored: true,
		ExternalProvider: stringPtr("tmdb"), ExternalID: stringPtr("73"),
	}
	item, err := createMediaItemIfMissing(ctx, store.pool, input)
	if err != nil {
		t.Fatal(err)
	}
	primary := item.ProviderMappings[0].ID
	if _, err := store.SelectAnimeProvider(ctx, item.ID, "canonical", &primary, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SelectAnimeProvider(ctx, item.ID, "numberingStrategy", nil, "tvdb_season_episode"); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"standard", "anime"} {
		input.ContentKind = kind
		got, err := createMediaItemIfMissing(ctx, store.pool, input)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != item.ID || got.ContentKind != "anime" || got.ProviderSelections["canonical"] != primary ||
			got.NumberingStrategy == nil || *got.NumberingStrategy != "tvdb_season_episode" {
			t.Fatalf("repeat %s import changed provider choices: %+v", kind, got)
		}
	}
}

func TestScenarioSCNMedia013StorageListsWantedMedia(t *testing.T) {
	requireStorageScenario(t, "SCN-MEDIA-013")
	ctx, store := testDBStore(t)
	suffix := uuid.NewString()
	prefix := "Wanted Contract " + suffix

	missing, err := store.CreateMediaItem(ctx, MediaItemInput{
		Type:      "movie",
		Title:     prefix + " Missing",
		Year:      int32Ptr(2026),
		Monitored: true,
	})
	if err != nil {
		t.Fatalf("create missing media: %v", err)
	}
	if _, err := store.CreateMediaItem(ctx, MediaItemInput{
		Type:        "movie",
		Title:       prefix + " Unmonitored",
		Year:        int32Ptr(2026),
		Monitored:   false,
		MonitorMode: "none",
	}); err != nil {
		t.Fatalf("create unmonitored media: %v", err)
	}
	downloading, err := store.CreateMediaItem(ctx, MediaItemInput{
		Type:      "movie",
		Title:     prefix + " Downloading",
		Year:      int32Ptr(2026),
		Monitored: true,
	})
	if err != nil {
		t.Fatalf("create downloading media: %v", err)
	}
	if _, err := store.CreateDownloadActivity(ctx, DownloadActivityInput{
		MediaItemID:        downloading.ID,
		ReleaseTitle:       prefix + ".2026.1080p.WEB-DL",
		IndexerName:        "Wanted Indexer",
		IndexerProtocol:    "torrent",
		DownloadClientName: "Wanted Client",
		DownloadID:         stringPtr("download-" + suffix),
		DownloadURL:        "http://download.test/" + suffix,
		Status:             "downloading",
	}); err != nil {
		t.Fatalf("create download activity: %v", err)
	}

	items, err := store.ListMissingMediaItems(ctx)
	if err != nil {
		t.Fatalf("list missing media: %v", err)
	}
	var matching []MediaItem
	for _, item := range items {
		if strings.HasPrefix(item.Title, prefix) {
			matching = append(matching, item)
		}
	}
	if len(matching) != 1 || matching[0].ID != missing.ID || matching[0].Status != "missing" {
		t.Fatalf("wanted media for %q = %#v", prefix, matching)
	}
}
