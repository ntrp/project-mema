package httpapi

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"media-manager/internal/storage"
)

func TestScenarioSCNAuth003UserUpdatesProfile(t *testing.T) {
	client := newAcceptanceClient(t, "SCN-AUTH-003")

	var initial UserProfile
	client.doJSON(t, http.MethodGet, "/profile", nil, http.StatusOK, &initial)
	if initial.Username != "admin" || initial.Role != UserRoleAdmin {
		t.Fatalf("initial profile = %#v", initial)
	}

	request := UserProfileUpdateRequest{
		DisplayName: "Scenario UserRoleAdmin",
		PictureUrl:  "https://example.test/avatar.png",
	}
	var updated UserProfile
	client.doJSON(t, http.MethodPut, "/profile", request, http.StatusOK, &updated)
	if updated.DisplayName != request.DisplayName || updated.PictureUrl != request.PictureUrl {
		t.Fatalf("updated profile = %#v", updated)
	}

	var session SessionResponse
	client.doJSON(t, http.MethodGet, "/auth/session", nil, http.StatusOK, &session)
	if session.User == nil ||
		session.User.DisplayName == nil ||
		*session.User.DisplayName != request.DisplayName {
		t.Fatalf("session user was not refreshed: %#v", session.User)
	}
}

const profileTourPath = "/profile/tour"

func assertTour(t *testing.T, router http.Handler, cookie *http.Cookie, method string, want TourState) {
	t.Helper()
	var body string
	if method == http.MethodPut {
		payload, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		body = string(payload)
	}
	response := setupTestRequest(router, method, profileTourPath, body, cookie)
	assertSetupCode(t, response, http.StatusOK)
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("account-specific progress must not be cached")
	}
	var got TourState
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil || got != want {
		t.Fatalf("%s tour = %+v, want %+v, error %v", method, got, want, err)
	}
}

func TestProfileTourPersistsPerUserAndAcrossSessions(t *testing.T) {
	store, pool := setupTestStore(t)
	createSetupTestAdmin(t, store)
	password := rand.Text()
	if _, err := store.CreateUser(t.Context(), storage.UserInput{Username: "viewer", Role: "user", Password: &password}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE app.setup_state SET completed=true"); err != nil {
		t.Fatal(err)
	}
	router := setupTestRouter(store, http.DefaultClient)
	admin := setupTestLogin(t, router, "admin", "admin-password")
	viewer := setupTestLogin(t, router, "viewer", password)
	other := setupTestRouter(storage.NewSettingsStore(pool), http.DefaultClient)
	browser := setupTestLogin(t, other, "viewer", password)
	first := TourState{Status: TourActive, Step: 1}
	skipped := TourState{Status: TourSkipped, Step: 2}
	finished := TourState{Status: TourCompleted, Step: 5}
	assertTour(t, router, viewer, "GET", first)
	assertTour(t, router, admin, "PUT", skipped)
	for _, step := range []int32{2, 3, 2} {
		active := TourState{Status: TourActive, Step: step}
		assertTour(t, router, viewer, "PUT", active)
		assertTour(t, other, browser, "GET", active)
	}
	assertTour(t, router, viewer, "PUT", skipped)
	logout := setupTestRequest(router, "POST", "/auth/logout", "", viewer)
	assertSetupCode(t, logout, http.StatusNoContent)
	assertSetupCode(t, setupTestRequest(router, "GET", profileTourPath, "", viewer), http.StatusUnauthorized)
	viewer = setupTestLogin(t, router, "viewer", password)
	assertTour(t, router, viewer, "GET", skipped)
	assertTour(t, router, viewer, "PUT", first)
	assertTour(t, other, browser, "GET", first)
	assertTour(t, other, browser, "PUT", TourState{Status: TourActive, Step: 5})
	assertTour(t, other, browser, "PUT", finished)
	assertTour(t, router, viewer, "GET", finished)
	assertTour(t, router, admin, "GET", skipped)
	assertTour(t, router, admin, "PUT", first)
	assertTour(t, router, viewer, "GET", finished)
}

func TestProfileTourRequiresSetupAndValidSessionState(t *testing.T) {
	store, pool := setupTestStore(t)
	createSetupTestAdmin(t, store)
	router := setupTestRouter(store, http.DefaultClient)
	admin := setupTestLogin(t, router, "admin", "admin-password")
	skip := `{"step":3,"status":"skipped"}`
	for _, method := range []string{"GET", "PUT"} {
		assertSetupCode(t, setupTestRequest(router, method, profileTourPath, skip, admin), http.StatusConflict)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE app.setup_state SET completed=true"); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"GET", "PUT"} {
		assertSetupCode(t, setupTestRequest(router, method, profileTourPath, skip, nil), http.StatusUnauthorized)
	}
	assertTour(t, router, admin, "GET", TourState{Status: TourActive, Step: 1})
	inProgress := TourState{Status: TourActive, Step: 4}
	assertTour(t, router, admin, "PUT", inProgress)
	for _, invalid := range []string{
		"", "{", "null", "{}", skip + skip, `{"step":3}`, `{"status":"active"}`,
		`{"step":0,"status":"active"}`, `{"step":6,"status":"skipped"}`, `{"step":1.5,"status":"active"}`,
		`{"step":2,"status":"completed"}`, `{"step":5,"status":"finished"}`,
		fmt.Sprintf(`{"step":1,"status":"active","userId":%q}`, rand.Text()),
	} {
		assertSetupCode(t, setupTestRequest(router, "PUT", profileTourPath, invalid, admin), http.StatusBadRequest)
	}
	assertTour(t, router, admin, "GET", inProgress)
}
