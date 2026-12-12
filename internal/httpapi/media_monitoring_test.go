package httpapi

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"media-manager/internal/storage"
)

func TestSCNMedia007SeriesMonitoringDefaultsToAllEpisodes(t *testing.T) {
	past := "2026-01-01"
	input := storage.MediaItemInput{
		Type: "serie",
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{
			Seasons: []storage.MediaSeason{{
				Name: "Season 1",
				Episodes: []storage.MediaEpisode{{
					Name:          "Pilot",
					EpisodeNumber: 1,
					AirDate:       &past,
				}},
			}},
		},
	}

	got := applySeriesMonitoring(input)

	if got.MonitorMode != "all_episodes" {
		t.Fatalf("MonitorMode = %q, want all_episodes", got.MonitorMode)
	}
	if !got.Seasons[0].Monitored || !got.Seasons[0].Episodes[0].Monitored {
		t.Fatalf("expected season and episode to be monitored: %#v", got.Seasons[0])
	}
}

func TestSCNMedia007SeriesMonitoringFutureEpisodesSkipsPastAndUnknown(t *testing.T) {
	past := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	future := time.Now().AddDate(0, 0, 2).Format("2006-01-02")
	input := storage.MediaItemInput{
		Type:        "serie",
		MonitorMode: "future_episodes",
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{
			Seasons: []storage.MediaSeason{{
				Name: "Season 1",
				Episodes: []storage.MediaEpisode{
					{Name: "Past", EpisodeNumber: 1, AirDate: &past},
					{Name: "Future", EpisodeNumber: 2, AirDate: &future},
					{Name: "Unknown", EpisodeNumber: 3},
				},
			}},
		},
	}

	got := applySeriesMonitoring(input)

	if !got.Seasons[0].Monitored {
		t.Fatalf("expected season monitored when at least one episode is future: %#v", got.Seasons[0])
	}
	if got.Seasons[0].Episodes[0].Monitored {
		t.Fatal("expected past episode to be unmonitored")
	}
	if !got.Seasons[0].Episodes[1].Monitored {
		t.Fatal("expected future episode to be monitored")
	}
	if got.Seasons[0].Episodes[2].Monitored {
		t.Fatal("expected unknown-air-date episode to be unmonitored")
	}
}

func TestSCNMedia007NoSpecialsLeavesSpecialSeasonsUnmonitored(t *testing.T) {
	input := storage.MediaItemInput{
		Type:        "serie",
		MonitorMode: "no_specials",
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{
			Seasons: []storage.MediaSeason{
				{Name: "Specials", Episodes: []storage.MediaEpisode{{Name: "Bonus", EpisodeNumber: 1}}},
				{Name: "Season 1", Episodes: []storage.MediaEpisode{{Name: "Pilot", EpisodeNumber: 1}}},
			},
		},
	}

	got := applySeriesMonitoring(input)

	if got.Seasons[0].Monitored || got.Seasons[0].Episodes[0].Monitored {
		t.Fatalf("expected specials to stay unmonitored: %#v", got.Seasons[0])
	}
	if !got.Seasons[1].Monitored || !got.Seasons[1].Episodes[0].Monitored {
		t.Fatalf("expected regular season to be monitored: %#v", got.Seasons[1])
	}
}

func TestAnimeEpisodeNumberOverrideAPI(t *testing.T) {
	store, pool := setupTestStore(t)
	ctx := t.Context()
	createSetupTestAdmin(t, store)
	password := "user-password"
	if _, err := store.CreateUser(ctx, storage.UserInput{Username: "viewer", Password: &password, Role: "user"}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "update app.setup_state set completed = true"); err != nil {
		t.Fatal(err)
	}
	router := setupTestRouter(store, http.DefaultClient)
	admin := setupTestLogin(t, router, "admin", "admin-password")
	viewer := setupTestLogin(t, router, "viewer", password)
	create := func(title, mediaType, kind string) storage.MediaItem {
		t.Helper()
		input := storage.MediaItemInput{Type: mediaType, ContentKind: kind, Title: title, Monitored: true}
		if mediaType == "serie" {
			input.Seasons = []storage.MediaSeason{{
				Name: "Specials", SeasonNumber: 0, Episodes: []storage.MediaEpisode{{Name: "OVA", EpisodeNumber: 1}},
			}}
		}
		item, err := store.CreateMediaItem(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	anime := create("Cloud", "serie", "anime")
	other := create("Sun", "serie", "anime")
	regular := create("Ordinary", "serie", "standard")
	movie := create("Movie", "movie", "anime")
	season := anime.Seasons[0]
	episode := season.Episodes[0]
	_, err := pool.Exec(ctx, `insert into app.media_episode_numbering
 (id,media_item_id,season_id,episode_id,provider_name,numbering_scheme,absolute_number,source)
 values (gen_random_uuid(),$1,$2,$3,'anidb','absolute',27,'{"externalId":"87","raw":"evidence"}')`, anime.ID, season.ID, episode.ID)
	if err != nil {
		t.Fatal(err)
	}
	before, err := store.GetMediaItem(ctx, anime.ID)
	if err != nil {
		t.Fatal(err)
	}
	path := func(item storage.MediaItem) string {
		return "/media/items/" + item.ID.String() + "/seasons/" + season.ID.String() + "/episodes/" + episode.ID.String() + "/numbering"
	}
	endpoint := path(anime)
	const absolute = `{"absoluteNumber":1204,"note":"  Bonus episode  "}`
	for _, method := range []string{"PUT", "DELETE"} {
		check := func(url string, cookie *http.Cookie, status int) {
			t.Helper()
			assertSetupCode(t, setupTestRequest(router, method, url, absolute, cookie), status)
		}
		check(endpoint, nil, 401)
		check(endpoint, viewer, 403)
		check(path(movie), admin, 400)
		check(path(regular), admin, 400)
		check(path(other), admin, 404)
		check(strings.Replace(endpoint, season.ID.String(), other.Seasons[0].ID.String(), 1), admin, 404)
		check(strings.Replace(endpoint, episode.ID.String(), other.Seasons[0].Episodes[0].ID.String(), 1), admin, 404)
	}
	for _, invalid := range []string{
		"{}", `{"seasonNumber":0}`, `{"episodeNumber":1}`, `{"seasonNumber":-1,"episodeNumber":1}`,
		`{"seasonNumber":0,"episodeNumber":0}`, `{"absoluteNumber":0}`, `{"absoluteNumber":-5}`,
		`{"absoluteNumber":7,"seasonNumber":1,"episodeNumber":2}`, `{"absoluteNumber":3,"episodeNumber":1}`,
		`{"absoluteNumber":11,"providerName":"anidb"}`, `{"absoluteNumber":2.5}`, `{"absoluteNumber":100000}`,
		`{"absoluteNumber":12,"note":"` + strings.Repeat("x", 501) + `"}`,
	} {
		assertSetupCode(t, setupTestRequest(router, "PUT", endpoint, invalid, admin), 400)
	}
	change := func(method, body string) MediaItem {
		t.Helper()
		result := setupTestRequest(router, method, endpoint, body, admin)
		assertSetupCode(t, result, 200)
		var item MediaItem
		if err := json.Unmarshal(result.Body.Bytes(), &item); err != nil {
			t.Fatal(err)
		}
		if item.EpisodeNumberOverrides == nil || item.EffectiveEpisodeNumbers == nil || len(*item.EffectiveEpisodeNumbers) != 1 ||
			*(*item.Seasons)[0].Id != *season.ID || *(*(*item.Seasons)[0].Episodes)[0].Id != *episode.ID || len(*item.EpisodeNumbering) != 1 {
			t.Fatalf("incomplete numbering response %+v", item)
		}
		return item
	}
	item := change("PUT", absolute)
	saved := (*item.EpisodeNumberOverrides)[0]
	current := (*item.EffectiveEpisodeNumbers)[0]
	if saved.EpisodeId != *episode.ID || saved.SeasonId != *season.ID || valueOrEmpty(saved.Note) != "Bonus episode" ||
		*saved.AbsoluteNumber != 1204 || current.Source != "provider" || *current.AbsoluteNumber != 27 {
		t.Fatal("inactive override displaced provider or lost note")
	}
	reviewPath := "/media/items/" + anime.ID.String() + "/provider-review"
	strategy := `{"field":"numberingStrategy","numberingStrategy":"manual"}`
	response := setupTestRequest(router, "PUT", reviewPath, strategy, admin)
	assertSetupCode(t, response, 200)
	var review AnimeProviderReview
	if err := json.Unmarshal(response.Body.Bytes(), &review); err != nil {
		t.Fatal(err)
	}
	if len(review.Episodes) != 1 || valueOrEmpty(review.Episodes[0].EffectiveValue) != "Local override · Absolute 1204" || review.Episodes[0].Values[0].Selected {
		t.Fatalf("review misreported local choice %+v", review.Episodes)
	}
	item = change("PUT", `{"seasonNumber":0,"episodeNumber":6}`)
	current = (*item.EffectiveEpisodeNumbers)[0]
	if len(*item.EpisodeNumberOverrides) != 1 || current.Source != "local" || current.AbsoluteNumber != nil || *current.SeasonNumber != 0 || *current.EpisodeNumber != 6 || (*item.EpisodeNumberOverrides)[0].Note != nil {
		t.Fatalf("seasonal replacement %+v", current)
	}
	item = change("DELETE", "")
	current = (*item.EffectiveEpisodeNumbers)[0]
	if len(*item.EpisodeNumberOverrides) != 0 || current.Source != "provider" || *current.AbsoluteNumber != 27 ||
		current.ProviderName == nil || *current.ProviderName != Anidb {
		t.Fatal("clearing must restore the provider fact")
	}
	after, err := store.GetMediaItem(ctx, anime.ID)
	if err != nil || !reflect.DeepEqual(before.EpisodeNumbering, after.EpisodeNumbering) {
		t.Fatalf("provider evidence mutated: %v", err)
	}
}
