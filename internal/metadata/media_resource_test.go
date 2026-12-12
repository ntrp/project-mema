package metadata

import (
	"maps"
	"testing"
)

func TestMergeMediaResourcesOnlyFillsMissingFields(t *testing.T) {
	primaryOverview, fallbackOverview := "AniDB overview", "TMDB overview"
	fallbackBackdrop := "/backdrop.jpg"
	primary := MediaResource{
		Title: "Primary title", Type: "serie", ExternalProvider: "anidb", ExternalID: "9541",
		Overview: &primaryOverview, Genres: []string{"Anime"},
		ProviderMappings: []ProviderMapping{{ProviderName: "tmdb", ProviderEntityType: "serie", ExternalID: "1429"}},
	}
	fallback := MediaResource{
		Title: "Fallback title", Type: "serie", ExternalProvider: "tmdb", ExternalID: "1429",
		Overview: &fallbackOverview, BackdropPath: &fallbackBackdrop,
		Genres: []string{"Animation"}, Keywords: []string{"giant monster"},
		Seasons: []Season{{Name: "Season 1", SeasonNumber: 1}},
	}

	got := MergeMediaResources(primary, fallback)
	if got.Title != primary.Title || got.ExternalProvider != "anidb" || got.ExternalID != "9541" || got.Overview != primary.Overview {
		t.Fatalf("primary fields changed: %#v", got)
	}
	if got.BackdropPath == nil || *got.BackdropPath != fallbackBackdrop || len(got.Keywords) != 1 || len(got.Seasons) != 1 {
		t.Fatalf("missing fields were not filled: %#v", got)
	}
	if len(got.Genres) != 1 || got.Genres[0] != "Anime" {
		t.Fatalf("primary genres replaced: %#v", got.Genres)
	}
	if len(got.ProviderMappings) != 2 || got.ProviderMappings[0].Canonical || !got.ProviderMappings[1].Canonical {
		t.Fatalf("fallback mapping was duplicated or canonical: %#v", got.ProviderMappings)
	}
	if got.ProviderMappings[0].Facts["backdropPath"] != fallbackBackdrop || got.ProviderMappings[1].Facts["backdropPath"] != "" {
		t.Fatal("the fallback backdrop must only belong to the fallback provider")
	}
}

func TestProviderSnapshotsStayIndependentOfDisplayValuesAndExternalLinks(t *testing.T) {
	year := int32(2024)
	primary := MediaResource{
		Title: " Primary title ", Type: "serie", ExternalProvider: "anilist", ExternalID: "8",
		Year: &year, FirstAirDate: optionalString("2024-01-03"), Aliases: []Alias{{Value: "Primary"}},
		ProviderMappings: []ProviderMapping{
			{ProviderName: "anilist", ProviderEntityType: "serie", ExternalID: "8", Source: map[string]any{"raw": "payload"}},
			{ProviderName: "tvdb", ProviderEntityType: "serie", ExternalID: "4"},
		},
	}
	fallback := MediaResource{
		Title: "Fallback title", Type: "serie", ExternalProvider: "tmdb", ExternalID: "7",
		PosterPath: optionalString("/poster"), ReleaseDate: optionalString("2023-12-10"),
		Aliases: []Alias{{Value: "Secondary"}},
	}
	merged := MergeMediaResources(primary, fallback)
	rows := merged.SourceMappings()
	if len(rows) != 3 || !rows[0].Canonical || rows[1].Canonical || rows[2].Canonical {
		t.Fatalf("mappings = %+v", rows)
	}
	if !maps.Equal(rows[0].Facts, map[string]string{"title": "Primary title", "year": "2024", "firstAirDate": "2024-01-03"}) ||
		rows[0].Source["raw"] != "payload" || rows[1].Facts != nil ||
		!maps.Equal(rows[2].Facts, map[string]string{"title": "Fallback title", "posterPath": "/poster", "releaseDate": "2023-12-10"}) {
		t.Fatalf("facts leaked across mappings: %+v", rows)
	}
	if primary.ProviderMappings[0].Facts != nil || len(merged.Aliases) != 2 || merged.Aliases[1].ProviderName != "tmdb" ||
		merged.Aliases[1].Source["externalId"] != "7" || fallback.Aliases[0].ProviderName != "" {
		t.Fatal("merging lost alias provenance or changed the original resource")
	}
}

func TestEmptyFactsNeverInheritFallbackValues(t *testing.T) {
	if got := (MediaResource{Title: "Unlinked"}).SourceMappings(); len(got) != 0 {
		t.Fatalf("unexpected mapping for unlinked resource: %+v", got)
	}
	year := int32(0)
	resource := MergeMediaResources(
		MediaResource{Type: "serie", ExternalProvider: "tvdb", ExternalID: "42", Title: "  ", Year: &year},
		MediaResource{Type: "serie", ExternalProvider: "tmdb", ExternalID: "13", Title: "Known", ExternalURL: optionalString("https://example.test/13")},
	)
	rows := resource.SourceMappings()
	if resource.Title != "Known" || len(rows) != 2 || len(rows[0].Facts) != 0 || rows[1].Source["externalUrl"] != "https://example.test/13" {
		t.Fatalf("empty source inherited display fields or fallback lost provenance: %+v", rows)
	}
}
