package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"media-manager/internal/storage"
)

func TestScenarioSCNMedia007AdminManagesMediaItemMonitoringOptions(t *testing.T) {
	client := newAcceptanceClient(t, "SCN-MEDIA-007")

	var profiles MediaProfileListResponse
	client.doJSON(t, http.MethodGet, "/settings/profiles", nil, http.StatusOK, &profiles)
	if len(profiles.Profiles) == 0 {
		t.Fatal("expected seeded media profile")
	}
	libraryPath := filepath.Join(t.TempDir(), "library")
	if err := os.MkdirAll(libraryPath, 0o755); err != nil {
		t.Fatal(err)
	}
	var folder LibraryFolderCreateResponse
	client.doJSON(t, http.MethodPost, "/settings/library/folders", LibraryFolderRequest{
		Path: libraryPath,
		Kind: LibraryFolderKindMovie,
	}, http.StatusCreated, &folder)

	var created MediaItem
	client.doJSON(t, http.MethodPost, "/media/items", mediaItemCreateRequest(profiles.Profiles[0].Id, folder.Folder.Id), http.StatusCreated, &created)
	if created.Title != "Managed Scenario Movie" || !created.Monitored || created.Status != Missing {
		t.Fatalf("created media item = %#v", created)
	}

	var listed MediaItemListResponse
	client.doJSON(t, http.MethodGet, "/media/items", nil, http.StatusOK, &listed)
	if !mediaItemListHas(listed.Items, created.Id.String(), "Managed Scenario Movie") {
		t.Fatalf("media item not listed: %#v", listed.Items)
	}

	notMonitored := false
	monitorMode := None
	var updated MediaItem
	client.doJSON(t, http.MethodPut, "/media/items/"+created.Id.String(), MediaItemUpdateRequest{
		Monitored:   &notMonitored,
		MonitorMode: &monitorMode,
	}, http.StatusOK, &updated)
	if updated.Monitored || updated.MonitorMode != None {
		t.Fatalf("updated media item = %#v", updated)
	}

	client.doJSON(t, http.MethodDelete, "/media/items/"+created.Id.String()+"?keepFiles=true", nil, http.StatusNoContent, nil)
	var afterDelete MediaItemListResponse
	client.doJSON(t, http.MethodGet, "/media/items", nil, http.StatusOK, &afterDelete)
	if mediaItemListHas(afterDelete.Items, created.Id.String(), "Managed Scenario Movie") {
		t.Fatalf("deleted media item still listed: %#v", afterDelete.Items)
	}
}

func mediaItemCreateRequest(qualityProfileID string, libraryFolderID ResourceId) MediaItemCreateRequest {
	tags := []string{"managed", "scenario"}
	overview := "A movie managed directly by the admin."
	return MediaItemCreateRequest{
		Type:                MediaTypeMovie,
		Title:               "Managed Scenario Movie",
		Year:                int32Ptr(2026),
		Overview:            &overview,
		Monitored:           true,
		MonitorMode:         OnlyMedia,
		MinimumAvailability: Released,
		QualityProfileId:    &qualityProfileID,
		LibraryFolderId:     &libraryFolderID,
		Tags:                &tags,
	}
}

func mediaItemListHas(items []MediaItem, id string, title string) bool {
	for _, item := range items {
		if item.Id.String() == id && item.Title == title {
			return true
		}
	}
	return false
}

func TestAnimeAliasAccessAndValidation(t *testing.T) {
	store, pool := setupTestStore(t)
	createSetupTestAdmin(t, store)
	password := "user-password"
	if _, err := store.CreateUser(t.Context(), storage.UserInput{Username: "viewer", Password: &password, Role: "user"}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "update app.setup_state set completed = true"); err != nil {
		t.Fatal(err)
	}
	router := setupTestRouter(store, http.DefaultClient)
	admin := setupTestLogin(t, router, "admin", "admin-password")
	viewer := setupTestLogin(t, router, "viewer", password)
	create := func(title, kind string) string {
		t.Helper()
		item, err := store.CreateMediaItem(t.Context(), storage.MediaItemInput{
			Title: title, Type: "movie", ContentKind: kind, Monitored: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		return "/media/items/" + item.ID.String() + "/aliases"
	}
	base := create("Anime movie", "anime")
	other := create("Other anime", "anime")
	standard := create("Ordinary movie", "standard")
	const body = `{"alias":"千と千尋の神隠し","kind":"native","language":"ja"}`
	saved := setupTestRequest(router, "POST", base, body, admin)
	assertSetupCode(t, saved, 200)
	var result MediaAliasesResponse
	if err := json.Unmarshal(saved.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	var suffix string
	for _, alias := range result.Aliases {
		if alias.Local {
			suffix = "/" + alias.Id.String()
		}
	}
	if suffix == "" {
		t.Fatal("missing local movie alias")
	}
	for _, tc := range []struct{ method, suffix, body string }{
		{"POST", "", body},
		{"PUT", suffix, body},
		{"DELETE", suffix, ""},
		{"PUT", suffix + "/enabled", `{"enabled":false}`},
	} {
		path := base + tc.suffix
		assertSetupCode(t, setupTestRequest(router, tc.method, path, tc.body, nil), 401)
		assertSetupCode(t, setupTestRequest(router, tc.method, path, tc.body, viewer), 403)
		assertSetupCode(t, setupTestRequest(router, tc.method, standard+tc.suffix, tc.body, admin), 400)
		if tc.suffix != "" {
			assertSetupCode(t, setupTestRequest(router, tc.method, other+tc.suffix, tc.body, admin), 404)
		}
	}
	for _, invalid := range []string{
		`{"alias":"  ","kind":"english"}`, `{"alias":"!_+","kind":"native"}`,
		`{"alias":"Movie","kind":"unknown"}`, `{"alias":"Movie","kind":"english","providerName":"tmdb"}`,
		body + "{}",
	} {
		assertSetupCode(t, setupTestRequest(router, "POST", base, invalid, admin), 400)
	}
	for _, invalid := range []string{"{}", `{"enabled":null}`, `{"enabled":"false"}`} {
		assertSetupCode(t, setupTestRequest(router, "PUT", base+suffix+"/enabled", invalid, admin), 400)
	}
	req := httptest.NewRequest("DELETE", "/api"+base+suffix, nil)
	req.AddCookie(admin)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	assertSetupCode(t, response, 403)

	list := setupTestRequest(router, "GET", "/media/items", "", viewer)
	assertSetupCode(t, list, 200)
	var media MediaItemListResponse
	if err := json.Unmarshal(list.Body.Bytes(), &media); err != nil {
		t.Fatal(err)
	}
	var locals int
	for _, item := range media.Items {
		if item.Aliases == nil {
			continue
		}
		for _, alias := range *item.Aliases {
			if alias.Local {
				locals++
				if !strings.Contains(base, item.Id.String()) || !alias.Enabled || alias.Alias != "千と千尋の神隠し" {
					t.Fatalf("rejected operation changed alias %+v", alias)
				}
			}
		}
	}
	if locals != 1 {
		t.Fatalf("expected one visible local alias, got %d", locals)
	}
}
