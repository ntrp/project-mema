package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"media-manager/internal/metadata"
	"media-manager/internal/storage"
	"media-manager/internal/testmocks"
)

func TestAniListAPIUsesFixtureAndReportsCacheMissAndHit(t *testing.T) {
	providerServer := testmocks.NewProviderServer()
	t.Cleanup(providerServer.Close)
	store := testSettingsStore(t)
	client := newAcceptanceClientWithStore(t, "SCN-MEDIA-008", store)

	var provider MetadataProvider
	client.doJSON(t, http.MethodPost, "/settings/metadata-providers", MetadataProviderRequest{
		Name: "AAA Fixture AniList", Type: Anilist, BaseUrl: providerServer.URL + "/anilist/graphql", Enabled: true, Priority: 0,
	}, http.StatusCreated, &provider)

	var selected MediaSearchResult
	for range 2 {
		var search MediaSearchResponse
		client.doJSON(t, http.MethodPost, "/media/search", MediaSearchRequest{Query: "Frieren", Type: MediaTypeSerie}, http.StatusOK, &search)
		if len(search.Results) != 1 || search.Results[0].ExternalProvider == nil || *search.Results[0].ExternalProvider != "anilist" || search.Results[0].Aliases == nil || len(*search.Results[0].Aliases) != 3 {
			t.Fatalf("AniList search = %#v", search.Results)
		}
		selected = search.Results[0]
	}

	var profiles MediaProfileListResponse
	client.doJSON(t, http.MethodGet, "/settings/profiles", nil, http.StatusOK, &profiles)
	if len(profiles.Profiles) == 0 {
		t.Fatal("expected seeded media profile")
	}
	libraryPath := filepath.Join(t.TempDir(), "series")
	if err := os.MkdirAll(libraryPath, 0o755); err != nil {
		t.Fatal(err)
	}
	var folder LibraryFolderCreateResponse
	client.doJSON(t, http.MethodPost, "/settings/library/folders", LibraryFolderRequest{Path: libraryPath, Kind: LibraryFolderKindSeries}, http.StatusCreated, &folder)
	var created MediaItem
	client.doJSON(t, http.MethodPost, "/media/items", MediaItemCreateRequest{
		Title: selected.Title, Type: selected.Type, Year: selected.Year, Monitored: true, MonitorMode: AllEpisodes,
		MinimumAvailability: Released, ExternalProvider: selected.ExternalProvider, ExternalId: selected.ExternalId,
		Overview: selected.Overview, PosterPath: selected.PosterPath, QualityProfileId: &profiles.Profiles[0].Id,
		LibraryFolderId: &folder.Folder.Id,
	}, http.StatusCreated, &created)
	if created.ExternalProvider == nil || *created.ExternalProvider != "anilist" || created.ExternalId == nil || *created.ExternalId != "154587" || created.ContentKind == nil || *created.ContentKind != MediaContentKindAnime || created.Aliases == nil || len(*created.Aliases) < 5 {
		t.Fatalf("created selected AniList result = %#v", created)
	}

	var details MediaMetadataDetails
	client.doJSON(t, http.MethodGet, "/media/metadata/anilist/serie/154587", nil, http.StatusOK, &details)
	if details.Title != "Frieren: Beyond Journey's End" || details.ExternalId != "154587" || details.Type != MediaTypeSerie {
		t.Fatalf("AniList details = %#v", details)
	}

	var diagnostics MetadataCacheResponse
	client.doJSON(t, http.MethodGet, "/settings/metadata-cache?cacheLimit=20&historyLimit=20", nil, http.StatusOK, &diagnostics)
	miss, hit := false, false
	for _, entry := range diagnostics.HistoryEntries {
		if entry.ProviderType != Anilist || entry.MediaType != MediaTypeSerie || !strings.Contains(entry.Query, "frieren") {
			continue
		}
		if entry.CacheHit {
			hit = true
		} else {
			miss = true
		}
	}
	if !miss || !hit {
		t.Fatalf("AniList cache diagnostics missing miss/hit: %#v", diagnostics.HistoryEntries)
	}

	t.Run("alias preferences survive refresh", func(t *testing.T) {
		checkAnimeAliasRefresh(t, client, created)
	})

	primarySource := map[string]any{"source": "tmdb_import", "raw": map[string]any{"id": float64(209867), "title": "TMDB Primary Title"}}
	anilistSource := map[string]any{"source": "manual_anilist_link"}
	item, err := store.CreateMediaItem(t.Context(), storage.MediaItemInput{
		Type: "serie", ContentKind: "anime", Title: "TMDB Primary Title", Monitored: true,
		ExternalProvider: stringPointer("tmdb"), ExternalID: stringPointer("209867"),
		ProviderMappings: []storage.MediaProviderMappingInput{
			{EntityType: "media_item", ProviderName: "tmdb", ProviderEntityType: "serie", ExternalID: "209867", Canonical: true, Source: primarySource},
			{EntityType: "media_item", ProviderName: "anilist", ProviderEntityType: "serie", ExternalID: "154587", Source: anilistSource},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	client.doJSON(t, http.MethodPost, "/media/items/"+item.ID.String()+"/metadata/refresh", nil, http.StatusOK, nil)
	refreshed, err := store.GetMediaItem(t.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.ExternalProvider == nil || *refreshed.ExternalProvider != "tmdb" || len(refreshed.Aliases) < 5 {
		t.Fatalf("refreshed item did not preserve TMDB and persist aliases: %#v", refreshed)
	}
	anilistPreserved, anidbFound, primaryPreserved := false, false, false
	for _, mapping := range refreshed.ProviderMappings {
		if mapping.ProviderName == "anilist" && mapping.ExternalID == "154587" && reflect.DeepEqual(mapping.Source, anilistSource) {
			anilistPreserved = true
		}
		if mapping.ProviderName == "anidb" && mapping.ExternalID == "17617" && mapping.Source["source"] == "anilist_external_link" {
			anidbFound = true
		}
		if mapping.ProviderName == "tmdb" && mapping.ExternalID == "209867" && mapping.Canonical && reflect.DeepEqual(mapping.Source, primarySource) {
			primaryPreserved = true
		}
	}
	if !anilistPreserved || !anidbFound || !primaryPreserved || len(refreshed.ProviderMappings) != 3 {
		t.Fatalf("refreshed mappings did not preserve collision and add AniDB: %#v", refreshed.ProviderMappings)
	}

	failureServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errors":[{"message":"fixture failure"}],"data":null}`))
	}))
	t.Cleanup(failureServer.Close)
	client.doJSON(t, http.MethodPut, "/settings/metadata-providers/"+provider.Id.String(), MetadataProviderRequest{
		Name: provider.Name, Type: Anilist, BaseUrl: failureServer.URL, Enabled: true, Priority: 0,
	}, http.StatusOK, &provider)
	client.doJSON(t, http.MethodPost, "/media/items/"+item.ID.String()+"/metadata/refresh", nil, http.StatusBadGateway, nil)
	afterFailure, err := store.GetMediaItem(t.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterFailure.Title != refreshed.Title || len(afterFailure.Aliases) != len(refreshed.Aliases) || len(afterFailure.ProviderMappings) != len(refreshed.ProviderMappings) {
		t.Fatalf("failed refresh partially wrote metadata: before=%#v after=%#v", refreshed, afterFailure)
	}
}

func checkAnimeAliasRefresh(t *testing.T, client acceptanceClient, item MediaItem) {
	t.Helper()
	path := "/media/items/" + item.Id.String()
	base := path + "/aliases"
	var provider MediaItemAlias
	for _, alias := range *item.Aliases {
		if alias.Kind == MediaItemAliasKindRomaji {
			provider = alias
			break
		}
	}
	if provider.Local || !provider.Enabled || provider.ProviderName == nil || *provider.ProviderName != Anilist ||
		provider.Source == nil || *provider.Source != "title.romaji" {
		t.Fatalf("expected a read-only romaji title with AniList provenance, got %+v", provider)
	}
	providerPath := base + "/" + provider.Id.String()
	create := MediaAliasInput{Alias: provider.Alias, Kind: MediaItemAliasKindSynonym}
	client.doJSON(t, http.MethodPut, providerPath, create, http.StatusBadRequest, nil)
	client.doJSON(t, http.MethodDelete, providerPath, nil, http.StatusBadRequest, nil)
	client.doJSON(t, http.MethodPut, providerPath+"/enabled", MediaAliasPreference{Enabled: false}, http.StatusOK, nil)

	// A local correction may share its title with provider evidence.
	var result MediaAliasesResponse
	client.doJSON(t, http.MethodPost, base, create, http.StatusOK, &result)
	var local MediaItemAlias
	for _, alias := range result.Aliases {
		if alias.Local {
			local = alias
		}
	}
	if !local.Enabled || local.Alias != create.Alias || local.ProviderName != nil || local.ProviderMappingId != nil {
		t.Fatalf("unexpected local alias %+v", local)
	}
	localPath := base + "/" + local.Id.String()
	client.doJSON(t, http.MethodPut, localPath+"/enabled", MediaAliasPreference{Enabled: false}, http.StatusOK, nil)
	edit := MediaAliasInput{Alias: "  Frieren TV  ", Kind: MediaItemAliasKindReleaseTitle, Language: stringPointer("en")}
	client.doJSON(t, http.MethodPut, localPath, edit, http.StatusOK, &result)
	client.doJSON(t, http.MethodPost, base, MediaAliasInput{
		Alias: "FRIEREN-TV", Kind: MediaItemAliasKindEnglish,
	}, http.StatusConflict, nil)
	client.doJSON(t, http.MethodPut, localPath, MediaAliasInput{
		Alias: "！？", Kind: MediaItemAliasKindNative,
	}, http.StatusBadRequest, nil)

	refresh := func() []MediaItemAlias {
		t.Helper()
		var updated MediaItem
		client.doJSON(t, http.MethodPost, path+"/metadata/refresh", nil, http.StatusOK, &updated)
		if updated.Aliases == nil || updated.ContentKind == nil || *updated.ContentKind != MediaContentKindAnime {
			t.Fatal("refresh lost anime state")
		}
		return *updated.Aliases
	}
	aliases := refresh()
	after := requireAlias(t, aliases, local.Id)
	if len(aliases) != len(*item.Aliases)+1 || !after.Local || after.Enabled || after.Alias != "Frieren TV" ||
		after.Kind != edit.Kind || after.Language == nil || *after.Language != "en" {
		t.Fatalf("refresh lost or duplicated local edits %+v", aliases)
	}
	provider.Enabled = false
	if got := requireAlias(t, aliases, provider.Id); !reflect.DeepEqual(got, provider) {
		t.Fatalf("disabled provider alias changed on refresh %+v", got)
	}
	client.doJSON(t, http.MethodPut, localPath+"/enabled", MediaAliasPreference{Enabled: true}, http.StatusOK, &result)
	if !requireAlias(t, result.Aliases, local.Id).Enabled || requireAlias(t, result.Aliases, provider.Id).Enabled {
		t.Fatal("expected independent local and provider preferences")
	}
	client.doJSON(t, http.MethodDelete, localPath, nil, http.StatusOK, nil)
	client.doJSON(t, http.MethodPut, providerPath+"/enabled", MediaAliasPreference{Enabled: true}, http.StatusOK, nil)
	provider.Enabled = true
	aliases = refresh()
	if len(aliases) != len(*item.Aliases) || !reflect.DeepEqual(requireAlias(t, aliases, provider.Id), provider) {
		t.Fatalf("unexpected aliases after deletion and refresh %+v", aliases)
	}
}

func requireAlias(t *testing.T, aliases []MediaItemAlias, id MediaAliasId) MediaItemAlias {
	t.Helper()
	for _, alias := range aliases {
		if alias.Id == id {
			return alias
		}
	}
	t.Fatalf("missing alias %s", id)
	return MediaItemAlias{}
}

func TestMetadataRefreshKeepsAnimeAliasesWithGeneralProvider(t *testing.T) {
	item := storage.MediaItem{
		ContentKind: "anime", NumberingStrategy: stringPointer("anidb_absolute"),
		Aliases: []storage.MediaItemAlias{
			{Alias: "Evidence", Kind: "english", ProviderName: stringPointer("tmdb")},
			{Alias: "Local title", Kind: "synonym", Local: true},
		},
	}
	input := refreshedMediaInput(item, metadata.MediaResource{ExternalProvider: "tmdb", Type: "serie", Title: "Title"})
	if input.ContentKind != item.ContentKind || input.NumberingStrategy != item.NumberingStrategy ||
		len(input.Aliases) != 1 || input.Aliases[0].Alias != "Evidence" {
		t.Fatalf("refresh should keep anime state and only replay provider evidence, got %+v", input)
	}
}

func TestAnimeNumberingComparison(t *testing.T) {
	var episode ResourceId
	episode[0] = 1
	item := storage.MediaItem{
		NumberingStrategy: stringPointer("anidb_absolute"),
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{Seasons: []storage.MediaSeason{{
			SeasonNumber: 2, Episodes: []storage.MediaEpisode{{ID: &episode, EpisodeNumber: 1, Name: "Journey"}},
		}}},
		ProviderMappings: []storage.MediaProviderMapping{{EntityType: "episode", EpisodeID: &episode, ProviderName: "tmdb", ExternalID: "120"}},
		EpisodeNumbering: []storage.MediaEpisodeNumbering{
			{EpisodeID: episode, ProviderName: "tmdb", NumberingScheme: "season_episode", SeasonNumber: int32Ptr(2), EpisodeNumber: int32Ptr(1)},
			{EpisodeID: episode, ProviderName: "tvdb", NumberingScheme: "season_episode", SeasonNumber: int32Ptr(2), EpisodeNumber: int32Ptr(1)},
			{EpisodeID: episode, ProviderName: "anidb", NumberingScheme: "absolute", AbsoluteNumber: int32Ptr(13), Source: map[string]any{"externalId": "50"}},
		},
	}
	rows := animeProviderReview(item).Episodes
	if len(rows) != 1 || !rows[0].Conflict || len(rows[0].Values) != 3 || valueOrEmpty(rows[0].EffectiveValue) != "Absolute 13" ||
		rows[0].Values[0].ExternalId != "120" || rows[0].Values[2].ExternalId != "50" || !rows[0].Values[2].Selected {
		t.Fatalf("numbering comparison %+v", rows)
	}
	item.EpisodeNumbering = item.EpisodeNumbering[:2]
	item.NumberingStrategy = stringPointer("tmdb_season_episode")
	rows = animeProviderReview(item).Episodes
	if rows[0].Conflict || !rows[0].Values[0].Selected || rows[0].Values[1].Selected || valueOrEmpty(rows[0].EffectiveValue) != "S02E01" {
		t.Fatalf("same seasonal numbers should agree %+v", rows)
	}
}
