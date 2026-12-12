package storage

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestConcurrentCanonicalSelectionsKeepOneProvider(t *testing.T) {
	ctx, store := testDBStore(t)
	item, err := store.CreateMediaItem(ctx, MediaItemInput{
		Type: "serie", ContentKind: "anime", Title: "Series", ProviderMappings: []MediaProviderMappingInput{
			{ProviderName: "tmdb", ExternalID: "10", Canonical: true},
			{ProviderName: "anidb", ExternalID: "23"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SelectAnimeProvider(ctx, item.ID, "numberingStrategy", nil, "invented"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("accepted unknown numbering strategy: %v", err)
	}
	errs := make(chan error, len(item.ProviderMappings))
	for _, mapping := range item.ProviderMappings {
		go func() {
			_, err := store.SelectAnimeProvider(ctx, item.ID, "canonical", &mapping.ID, "")
			errs <- err
		}()
	}
	for range item.ProviderMappings {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	got, err := store.GetMediaItem(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	choice := got.ProviderMappings[0]
	if !choice.Canonical || got.ProviderMappings[1].Canonical || got.ProviderSelections["canonical"] != choice.ID || *got.ExternalID != choice.ExternalID {
		t.Fatalf("inconsistent canonical selection: %+v", got.ProviderMappings)
	}
}

func TestAniDBAuxiliaryMetadataPersistsSuccessfullyWithTMDBPrimary(t *testing.T) {
	ctx, store := testDBStore(t)
	item, err := store.CreateMediaItem(ctx, MediaItemInput{
		Type: "serie", Title: "Primary series", Monitored: true,
		ExternalProvider: stringPtr("tmdb"), ExternalID: stringPtr("77"),
		MediaMetadataSnapshot: MediaMetadataSnapshot{Seasons: []MediaSeason{{
			Name: "Season 1", SeasonNumber: 1, Monitored: true,
			Episodes: []MediaEpisode{{Name: "Episode 1", EpisodeNumber: 1, Monitored: true}},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	seasons, err := store.ListMediaSeriesSeasons(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	episodeID := seasons[0].Episodes[0].ID
	anidb := "anidb"
	primaryPoster, primaryDate := "tmdb.jpg", "2024-01-01"
	source := map[string]any{
		"source": "anidb_http_api", "externalId": "123",
		"artwork": "https://cdn-eu.anidb.net/images/main/456.jpg", "startDate": "2024-02-03",
	}
	absolute := int32(1)
	updated, err := store.UpdateMediaItemMetadata(ctx, item.ID, MediaItemInput{
		Type: "serie", ContentKind: "anime", Title: item.Title, Monitored: true,
		ExternalProvider: item.ExternalProvider, ExternalID: item.ExternalID, PosterPath: &primaryPoster,
		MediaMetadataSnapshot: MediaMetadataSnapshot{
			ReleaseDate: &primaryDate,
			Facts: []MediaFact{
				{Label: "AniDB artwork", Value: source["artwork"].(string), Source: source},
				{Label: "AniDB start date", Value: source["startDate"].(string), Source: source},
			},
		},
		ProviderMappings: []MediaProviderMappingInput{
			{ProviderName: "tmdb", ProviderEntityType: "serie", ExternalID: *item.ExternalID, Canonical: true},
			{ProviderName: "anidb", ProviderEntityType: "serie", ExternalID: "123", Source: source},
		},
		Aliases: []MediaItemAliasInput{{Alias: "AniDB title", Kind: "romaji", ProviderName: &anidb, Source: source}},
		EpisodeNumbering: []MediaEpisodeNumberingInput{{
			EpisodeID: episodeID, ProviderName: "anidb", NumberingScheme: "absolute", AbsoluteNumber: &absolute, Source: source,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ExternalProvider == nil || *updated.ExternalProvider != "tmdb" || updated.ContentKind != "anime" || updated.NumberingStrategy == nil || *updated.NumberingStrategy != "anidb_absolute" {
		t.Fatalf("primary/anime state = %#v", updated)
	}
	if updated.PosterPath == nil || *updated.PosterPath != primaryPoster || updated.ReleaseDate == nil || *updated.ReleaseDate != primaryDate {
		t.Fatalf("primary artwork/date changed: %#v", updated.MediaMetadataSnapshot)
	}
	if len(updated.Facts) != 2 || updated.Facts[1].Source["externalId"] != "123" {
		t.Fatalf("AniDB facts provenance = %#v", updated.Facts)
	}
	if len(updated.ProviderMappings) != 2 || updated.ProviderMappings[1].Source["artwork"] != source["artwork"] {
		t.Fatalf("AniDB mapping provenance = %#v", updated.ProviderMappings)
	}
	aliasPersisted := false
	for _, alias := range updated.Aliases {
		aliasPersisted = aliasPersisted || alias.Alias == "AniDB title" && alias.ProviderName != nil && *alias.ProviderName == "anidb"
	}
	if !aliasPersisted {
		t.Fatalf("AniDB alias = %#v", updated.Aliases)
	}
	if len(updated.EpisodeNumbering) != 1 || updated.EpisodeNumbering[0].AbsoluteNumber == nil || *updated.EpisodeNumbering[0].AbsoluteNumber != 1 {
		t.Fatalf("AniDB numbering = %#v", updated.EpisodeNumbering)
	}
}

func aliasByID(t *testing.T, rows []MediaItemAlias, id uuid.UUID) MediaItemAlias {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("missing alias %s among %d rows", id, len(rows))
	return MediaItemAlias{}
}

func TestMediaAliasPersistenceAndProviderRefresh(t *testing.T) {
	ctx, store := testDBStore(t)
	in := MediaItemInput{
		Type: "serie", ContentKind: "anime", Title: "Space Opera",
		ExternalProvider: stringPtr("anidb"), ExternalID: stringPtr("113"),
		Aliases: []MediaItemAliasInput{{
			Alias: "銀河英雄伝説", Kind: "native", Language: stringPtr("ja"), ProviderName: stringPtr("anidb"),
			Source: map[string]any{"source": "anidb_http_api", "externalId": "113", "field": "title"},
		}},
	}
	item, err := store.CreateMediaItem(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	provider := item.Aliases[0]
	if provider.Local || provider.Disabled || provider.NormalizedAlias != provider.Alias {
		t.Fatalf("bad initial alias: %+v", provider)
	}
	local := MediaItemAliasInput{Alias: " 銀河英雄伝説 ", Language: stringPtr(" ja "), Kind: "native"}
	rows, err := store.CreateMediaAlias(ctx, item.ID, local)
	if err != nil || len(rows) != 2 {
		t.Fatalf("add local alias: %+v, %v", rows, err)
	}
	added := rows[0]
	if !added.Local || added.Disabled || added.ProviderName != nil || added.Alias != provider.Alias ||
		added.Language == nil || *added.Language != "ja" || added.Source["source"] != "local" {
		t.Fatalf("local attribution: %+v", added)
	}
	for _, id := range []uuid.UUID{provider.ID, added.ID, provider.ID} {
		rows, err = store.SetMediaAliasEnabled(ctx, item.ID, id, false)
		if err != nil || !aliasByID(t, rows, id).Disabled {
			t.Fatalf("disable %s: %v", id, err)
		}
	}
	disabledProvider := provider
	disabledProvider.Disabled = true
	if !reflect.DeepEqual(aliasByID(t, rows, provider.ID), disabledProvider) {
		t.Fatal("disabling a provider edited its evidence")
	}
	if _, err := store.UpdateMediaAlias(ctx, item.ID, provider.ID, local); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("provider edit: %v", err)
	}
	if _, err := store.DeleteMediaAlias(ctx, item.ID, provider.ID); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("provider deletion: %v", err)
	}
	local.Alias, local.Kind, local.Language = " Galactic Heroes ", "release_title", stringPtr("  ")
	rows, err = store.UpdateMediaAlias(ctx, item.ID, added.ID, local)
	if err != nil {
		t.Fatal(err)
	}
	updated := aliasByID(t, rows, added.ID)
	if !updated.Disabled || updated.Alias != "Galactic Heroes" || updated.Language != nil || updated.Kind != local.Kind {
		t.Fatalf("edited alias: %+v", updated)
	}
	in.Aliases[0].Source = map[string]any{"field": "title"}
	refreshed, err := store.UpdateMediaItemMetadata(ctx, item.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	got := aliasByID(t, refreshed.Aliases, provider.ID)
	if !got.Disabled || !reflect.DeepEqual(got.Source, provider.Source) || !reflect.DeepEqual(got.ProviderName, provider.ProviderName) ||
		!reflect.DeepEqual(aliasByID(t, refreshed.Aliases, added.ID), updated) {
		t.Fatalf("refresh altered local progress or provenance: %+v", refreshed.Aliases)
	}
	for _, id := range []uuid.UUID{provider.ID, added.ID} {
		rows, err = store.SetMediaAliasEnabled(ctx, item.ID, id, true)
		if err != nil || aliasByID(t, rows, id).Disabled {
			t.Fatalf("enable %s: %v", id, err)
		}
	}
	rows, err = store.DeleteMediaAlias(ctx, item.ID, added.ID)
	got.Disabled = false
	if err != nil || len(rows) != 1 || !reflect.DeepEqual(rows[0], got) {
		t.Fatalf("delete local alias: %+v, %v", rows, err)
	}
}

func TestMediaAliasOwnershipAndValidation(t *testing.T) {
	ctx, store := testDBStore(t)
	create := func(title, contentKind string) MediaItem {
		t.Helper()
		item, err := store.CreateMediaItem(ctx, MediaItemInput{Type: "movie", ContentKind: contentKind, Title: title})
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	item := create("Anime movie", "anime")
	other := create("Another movie", "anime")
	standard := create("Live action", "standard")
	local := MediaItemAliasInput{Alias: item.Title, Kind: "canonical"}
	rows, err := store.CreateMediaAlias(ctx, item.ID, local)
	if err != nil || len(rows) != 2 || !rows[0].Local {
		t.Fatalf("providerless primary alias collision: %+v, %v", rows, err)
	}
	id := rows[0].ID
	if _, err := store.DeleteMediaAlias(ctx, item.ID, item.Aliases[0].ID); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("deleted generated title: %v", err)
	}
	for itemID, want := range map[uuid.UUID]error{standard.ID: ErrInvalidInput, other.ID: ErrNotFound, uuid.New(): ErrNotFound} {
		if _, err := store.UpdateMediaAlias(ctx, itemID, id, local); !errors.Is(err, want) {
			t.Fatalf("update: %v", err)
		}
		if _, err := store.DeleteMediaAlias(ctx, itemID, id); !errors.Is(err, want) {
			t.Fatalf("delete: %v", err)
		}
		if _, err := store.SetMediaAliasEnabled(ctx, itemID, id, false); !errors.Is(err, want) {
			t.Fatalf("disable: %v", err)
		}
	}
	if _, err := store.CreateMediaAlias(ctx, standard.ID, local); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("non-anime: %v", err)
	}
	for _, invalid := range []MediaItemAliasInput{
		{Alias: " ", Kind: "english"}, {Alias: "☆。?!", Kind: "native"}, {Alias: "test", Kind: "custom"},
		{Alias: "test", Kind: "romaji", ProviderName: stringPtr("anilist")}, {Alias: "test", Kind: "native", Source: map[string]any{}},
		{Alias: "test", Kind: "native", ProviderMappingID: &id}, {Alias: "test", Kind: "native", Language: stringPtr(strings.Repeat("x", 65))},
		{Alias: "a\x00b", Kind: "synonym"}, {Alias: strings.Repeat("a", 513), Kind: "native"},
		{Alias: strings.Repeat("㍿", 512), Kind: "native"},
	} {
		if _, err := store.CreateMediaAlias(ctx, item.ID, invalid); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("create invalid alias: %v", err)
		}
		if _, err := store.UpdateMediaAlias(ctx, item.ID, id, invalid); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("edit invalid alias: %v", err)
		}
	}
	got, err := store.GetMediaItem(ctx, item.ID)
	if err != nil || !reflect.DeepEqual(rows, got.Aliases) {
		t.Fatalf("invalid input changed aliases: %+v, %v", got.Aliases, err)
	}
}

func TestMediaAliasConcurrentDuplicateLocalIdentity(t *testing.T) {
	ctx, store := testDBStore(t)
	item, err := store.CreateMediaItem(ctx, MediaItemInput{Type: "movie", ContentKind: "anime", Title: "Original"})
	if err != nil {
		t.Fatal(err)
	}
	in := MediaItemAliasInput{Alias: "Moon Light", Kind: "english", Language: stringPtr("en")}
	same := MediaItemAliasInput{Alias: "ＭＯＯＮ-LIGHT!!", Kind: "synonym"}
	results := make(chan error, 2)
	for _, input := range []MediaItemAliasInput{in, same} {
		go func() { _, err := store.CreateMediaAlias(ctx, item.ID, input); results <- err }()
	}
	a, b := <-results, <-results
	if !(a == nil && errors.Is(b, ErrDuplicateAlias) || b == nil && errors.Is(a, ErrDuplicateAlias)) {
		t.Fatalf("concurrent insert results %v %v", a, b)
	}
	rows, err := store.CreateMediaAlias(ctx, item.ID, MediaItemAliasInput{Alias: "Other", Kind: "synonym"})
	if err != nil || len(rows) != 3 {
		t.Fatalf("expected two local aliases and primary title: %+v, %v", rows, err)
	}
	for _, row := range rows {
		if row.Alias == "Other" {
			if _, err := store.UpdateMediaAlias(ctx, item.ID, row.ID, same); !errors.Is(err, ErrDuplicateAlias) {
				t.Fatalf("duplicate edit: %v", err)
			}
		}
	}
	got, err := store.GetMediaItem(ctx, item.ID)
	if err != nil || !reflect.DeepEqual(got.Aliases, rows) {
		t.Fatalf("duplicate edit modified rows: %+v %v", got.Aliases, err)
	}
}
