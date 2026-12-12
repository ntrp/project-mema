package animereview

import (
	"maps"
	"testing"
)

func TestValuesProjectOnlyKnownFields(t *testing.T) {
	raw := map[string]any{
		"title":         map[string]any{"english": " New name ", "native": "映画"},
		"startDate":     map[string]any{"year": float64(2022), "month": 2, "day": 3},
		"coverImage":    map[string]any{"large": "old.jpg", "extraLarge": "https://img.test/top.jpg"},
		"backdrop_path": "/sky.jpg", "token": "private",
	}
	data := map[string]any{"raw": raw, "first_air_date": "2022-1-3", "secret": "hide"}
	got := Values(map[string]string{"year": "02022", "token": "not a field"}, data)
	want := map[string]string{"title": "New name", "year": "2022", "releaseDate": "2022-02-03", "firstAirDate": "2022-01-03", "posterPath": "https://img.test/top.jpg", "backdropPath": "/sky.jpg"}
	if !maps.Equal(got, want) {
		t.Fatalf("projected values = %v", got)
	}
	if raw["token"] != "private" || data["secret"] != "hide" {
		t.Fatal("mutated original evidence")
	}
	tv := Values(map[string]string{"title": "Chosen"}, map[string]any{"name": "TV", "release_date": "2024-06-11T00:00:00Z", "poster_path": "/p.jpg", "firstAired": "2023-02-30"})
	if !maps.Equal(tv, map[string]string{"title": "Chosen", "releaseDate": "2024-06-11", "posterPath": "/p.jpg"}) {
		t.Fatalf("TV facts = %v", tv)
	}
}

func TestMissingAndInvalidValues(t *testing.T) {
	legacy := Values(nil, map[string]any{"source": "anidb_http_api", "artwork": "/api/artwork/123.jpg", "startDate": "2023-01-02"})
	if legacy["posterPath"] != "/api/artwork/123.jpg" || legacy["releaseDate"] != "2023-01-02" {
		t.Fatalf("lost stored AniDB evidence %v", legacy)
	}
	invalid := map[string]string{
		"title": "\t ", "year": "-2", "posterPath": "javascript:alert(1)", "releaseDate": "2021-02-29", "backdropPath": "//private/hidden", "firstAirDate": "\x00",
	}
	if got := Values(invalid, nil); len(got) != 0 {
		t.Fatalf("kept invalid facts %v", got)
	}
	if values := Values(nil, map[string]any{"raw": map[string]any{"startDate": map[string]any{"year": 2024}}}); !maps.Equal(values, map[string]string{"year": "2024"}) {
		t.Fatalf("partial date = %v", values)
	}
	if ArtworkKey("https://IMG.test/A.jpg#foo") != ArtworkKey("https://img.test/A.jpg") || ArtworkKey("/a.jpg") == ArtworkKey("/A.jpg") {
		t.Fatal("incorrect artwork normalization")
	}
}

func TestConflictComparesPopulatedProviderSets(t *testing.T) {
	e := Evidence{}
	e.Add("tmdb", "")
	e.Add("tvdb", "A")
	e.Add("tvdb", "B")
	if e.Conflict("aliases") {
		t.Fatal("synonyms from one provider are not a conflict")
	}
	e.Add("tmdb", "B")
	e.Add("tmdb", "A")
	if e.Conflict("aliases") {
		t.Fatal("alias order must not affect equality")
	}
	e.Add("anilist", "B")
	if !e.Conflict("aliases") {
		t.Fatal("expected alias disagreement")
	}
	ids := Evidence{}
	ids.Add("tmdb", "12")
	ids.Add("tvdb", "35")
	if ids.Conflict("canonical") {
		t.Fatal("different providers use different ID namespaces")
	}
	ids.Add("tvdb", "13")
	if !ids.Conflict("canonical") {
		t.Fatal("two TVDB IDs are ambiguous")
	}
}
