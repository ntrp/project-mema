package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"media-manager/internal/downloadclients"
	"media-manager/internal/indexers"
	"media-manager/internal/metadata"
	"media-manager/internal/storage"
	"media-manager/internal/testdb"
)

func TestSetupBootstrapCreatesOnlyOneAdminConcurrently(t *testing.T) {
	store, _ := setupTestStore(t)
	router := setupTestRouter(store, http.DefaultClient)
	status := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", nil))
	if !status.BootstrapRequired || status.Completed || len(status.Steps) != 0 {
		t.Fatalf("initial setup status = %+v", status)
	}
	assertSetupCode(t, setupTestRequest(router, "POST", "/auth/login", `{"username":"admin","password":"admin"}`, nil), 401)
	assertSetupCode(t, setupTestRequest(router, "POST", "/setup/bootstrap", `{"username":"admin","password":"short"}`, nil), 400)
	form := httptest.NewRequest("POST", "/api/setup/bootstrap", strings.NewReader(`{"username":"admin","password":"valid-password"}`))
	form.Header.Set("Content-Type", "text/plain")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, form)
	assertSetupCode(t, response, 400)

	const attempts = 12
	type result struct {
		username string
		response *httptest.ResponseRecorder
	}
	start := make(chan struct{})
	results := make(chan result, attempts)
	for i := range attempts {
		go func() {
			<-start
			username := fmt.Sprintf("admin-%d", i)
			body := fmt.Sprintf(`{"username":%q,"password":"bootstrap-password"}`, username)
			results <- result{username, setupTestRequest(router, "POST", "/setup/bootstrap", body, nil)}
		}()
	}
	close(start)
	var winners []string
	for range attempts {
		attempt := <-results
		if attempt.response.Code == http.StatusNoContent {
			winners = append(winners, attempt.username)
			cookies := attempt.response.Result().Cookies()
			if len(cookies) != 1 || !cookies[0].HttpOnly {
				t.Fatal("bootstrap must return an HTTP-only session cookie")
			}
			var session SessionResponse
			response := setupTestRequest(router, "GET", "/auth/session", "", cookies[0])
			if err := json.Unmarshal(response.Body.Bytes(), &session); err != nil || !session.Authenticated || session.User == nil || session.User.Username != attempt.username {
				t.Fatal("winner is not authenticated as the new admin")
			}
			status := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", cookies[0]))
			if status.BootstrapRequired || status.Completed || len(status.Steps) != 0 {
				t.Fatalf("authenticated setup after bootstrap = %+v", status)
			}
		} else {
			assertSetupCode(t, attempt.response, 409)
			if len(attempt.response.Result().Cookies()) != 0 {
				t.Fatal("losing bootstrap request received a session")
			}
		}
	}
	if len(winners) != 1 {
		t.Fatalf("bootstrap succeeded for %v", winners)
	}
	users, err := store.ListUsers(t.Context())
	if err != nil || len(users) != 1 || users[0].Username != winners[0] || users[0].Role != "admin" {
		t.Fatalf("bootstrap users = %+v; err = %v", users, err)
	}
	setupTestLogin(t, router, winners[0], "bootstrap-password")
	status = setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", nil))
	if status.BootstrapRequired || status.Completed || len(status.Steps) != 0 {
		t.Fatalf("bootstrapped setup status = %+v", status)
	}
	assertSetupCode(t, setupTestRequest(router, "POST", "/setup/bootstrap", `{"username":"another-admin","password":"bootstrap-password"}`, nil), 409)
}

func TestBootstrapSessionFailureDoesNotClaimInstall(t *testing.T) {
	store, pool := setupTestStore(t)
	router := setupTestRouter(store, http.DefaultClient)
	if _, err := pool.Exec(t.Context(), `alter table app.sessions add constraint reject_test_session check (false)`); err != nil {
		t.Fatal(err)
	}
	response := setupTestRequest(router, "POST", "/setup/bootstrap", `{"username":"first-admin","password":"bootstrap-password"}`, nil)
	assertSetupCode(t, response, http.StatusInternalServerError)
	state, err := store.GetSetupState(t.Context())
	if err != nil || !state.BootstrapRequired || len(response.Result().Cookies()) != 0 {
		t.Fatal("a failed session must roll back admin creation and issue no cookie")
	}
}

func TestSetupCompleteRetryResumeAndReset(t *testing.T) {
	store, pool := setupTestStore(t)
	ctx := t.Context()
	createSetupTestAdmin(t, store)
	password := "user-password"
	if _, err := store.CreateUser(ctx, storage.UserInput{Username: "viewer", Password: &password, Role: "user"}); err != nil {
		t.Fatal(err)
	}
	var liveChecks atomic.Int32
	services := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		liveChecks.Add(1)
		switch {
		case r.URL.Path == "/search/movie":
			fmt.Fprint(w, `{"results":[]}`)
		case r.URL.Query().Get("t") == "caps":
			fmt.Fprint(w, `<caps><server title="Test Indexer"/></caps>`)
		case r.URL.Query().Get("mode") == "version":
			fmt.Fprint(w, `{"version":"4.0"}`)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(services.Close)
	router := setupTestRouter(store, services.Client())
	admin := setupTestLogin(t, router, "admin", "admin-password")
	viewer := setupTestLogin(t, router, "viewer", password)
	assertSetupCode(t, setupTestRequest(router, "GET", "/auth/session", "", admin), 200)
	for _, endpoint := range []string{"/setup/complete", "/setup/reset"} {
		assertSetupCode(t, setupTestRequest(router, "POST", endpoint, "", nil), 401)
		assertSetupCode(t, setupTestRequest(router, "POST", endpoint, "", viewer), 403)
	}
	assertSetupCode(t, setupTestRequest(router, "GET", "/settings/indexers", "", viewer), 403)
	assertSetupCode(t, setupTestRequest(router, "GET", "/settings/indexers", "", admin), 200)
	assertSetupCode(t, setupTestRequest(router, "GET", "/settings/users", "", admin), 409)
	assertSetupCode(t, setupTestRequest(router, "POST", "/settings/library/folders/00000000-0000-0000-0000-000000000001/scan", "", admin), 409)
	const pathMappings = "/settings/library/path-mappings"
	assertSetupCode(t, setupTestRequest(router, "GET", pathMappings, "", admin), 409)
	assertSetupCode(t, setupTestRequest(router, "POST", pathMappings, `{}`, admin), 409)
	assertSetupCode(t, setupTestRequest(router, "DELETE", pathMappings+"/00000000-0000-0000-0000-000000000001", "", admin), 409)

	failed := setupTestStatus(t, setupTestRequest(router, "POST", "/setup/complete", "", admin))
	assertSetupIDs(t, failed, "roots", "tmdb", "indexer", "downloadClient")
	if failed.Completed || failed.Steps[0].Ok || failed.Steps[1].Ok {
		t.Fatalf("failed setup status = %+v", failed)
	}
	for _, cookie := range []*http.Cookie{nil, viewer} {
		public := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", cookie))
		if public.BootstrapRequired || public.Completed || len(public.Steps) != 0 {
			t.Fatalf("public setup status = %+v", public)
		}
	}

	configureSetupTestIntegrations(t, pool, services.URL)
	createSetupTestRoots(t, store)
	beforeRead := liveChecks.Load()
	resumed := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", admin))
	assertSetupIDs(t, resumed, "roots", "tmdb", "indexer", "downloadClient")
	if resumed.Completed || resumed.Steps[1].Ok || liveChecks.Load() != beforeRead {
		t.Fatalf("GET must restore canonical results without rerunning checks: %+v", resumed)
	}
	assertSetupCode(t, requestSetupStep(router, admin, "tmdb", true), 400)
	passed := setupTestStatus(t, setupTestRequest(router, "POST", "/setup/complete", "", admin))
	if !passed.Completed || liveChecks.Load() != beforeRead+3 {
		t.Fatalf("retried setup status = %+v; live checks = %d", passed, liveChecks.Load()-beforeRead)
	}
	assertSetupCode(t, setupTestRequest(router, "POST", "/auth/logout", "", admin), 204)
	router = setupTestRouter(store, services.Client())
	admin = setupTestLogin(t, router, "admin", "admin-password")
	persisted := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", admin))
	if !persisted.Completed {
		t.Fatalf("persisted setup status = %+v", persisted)
	}
	assertSetupIDs(t, persisted, "roots", "tmdb", "indexer", "downloadClient")
	for _, step := range persisted.Steps {
		if !step.Ok {
			t.Fatalf("legacy completion did not check %s: %+v", step.Id, step)
		}
	}
	assertSetupCode(t, setupTestRequest(router, "GET", "/settings/users", "", admin), 200)
	assertSetupCode(t, setupTestRequest(router, "GET", pathMappings, "", admin), 200)
	reset := setupTestStatus(t, setupTestRequest(router, "POST", "/setup/reset", "", admin))
	if reset.BootstrapRequired || reset.Completed || len(reset.Steps) != 0 {
		t.Fatalf("reset setup status = %+v", reset)
	}
	if status := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", admin)); status.Completed || len(status.Steps) != 0 {
		t.Fatalf("persisted reset status = %+v", status)
	}
	assertSetupCode(t, setupTestRequest(router, "GET", "/settings/users", "", admin), 409)
	assertSetupCode(t, setupTestRequest(router, "GET", "/settings/library/folders", "", admin), 200)
	assertSetupCode(t, setupTestRequest(router, "POST", "/setup/bootstrap", `{"username":"another-admin","password":"bootstrap-password"}`, nil), 409)
}

func createSetupTestRoots(t *testing.T, store *storage.SettingsStore) {
	t.Helper()
	for _, kind := range []string{"movie", "series"} {
		if _, err := store.CreateLibraryFolder(t.Context(), t.TempDir(), kind); err != nil {
			t.Fatal(err)
		}
	}
}

func configureSetupTestIntegrations(t *testing.T, pool *pgxpool.Pool, serviceURL string) {
	t.Helper()
	for _, query := range []string{
		`update app.metadata_providers set base_url = $1, api_key = 'test-key', enabled = true where type = 'tmdb'`,
		`insert into app.indexers (id, name, definition_id, base_url, api_key) values (gen_random_uuid(), 'Test', 'generic-torznab', $1, 'test-key')`,
		`insert into app.download_clients (id, name, type, protocol, base_url, api_key) values (gen_random_uuid(), 'Test', 'sabnzbd', 'usenet', $1, 'test-key')`,
	} {
		if _, err := pool.Exec(t.Context(), query, serviceURL); err != nil {
			t.Fatal(err)
		}
	}
}

func createSetupTestAdmin(t *testing.T, store *storage.SettingsStore) {
	t.Helper()
	password := "admin-password"
	if _, err := store.CreateUser(t.Context(), storage.UserInput{Username: "admin", Password: &password, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
}

func setupTestStore(t *testing.T) (*storage.SettingsStore, *pgxpool.Pool) {
	t.Helper()
	databaseURL := testdb.Create(t)
	if err := storage.EnsureSchema(t.Context(), databaseURL); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return storage.NewSettingsStore(pool), pool
}

func setupTestRouter(store *storage.SettingsStore, client *http.Client) http.Handler {
	server := NewServer(testConfig(), store, downloadclients.NewService(client), indexers.NewService(client), metadata.NewService(client, store), nil, nil)
	api := HandlerWithOptions(server, ChiServerOptions{Middlewares: []MiddlewareFunc{server.EnforceSetup}})
	router := chi.NewRouter()
	router.Mount("/api", api)
	return router
}

func setupTestRequest(router http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	return response
}

func setupTestLogin(t *testing.T, router http.Handler, username, password string) *http.Cookie {
	t.Helper()
	body := fmt.Sprintf(`{"username":%q,"password":%q}`, username, password)
	response := setupTestRequest(router, "POST", "/auth/login", body, nil)
	assertSetupCode(t, response, 200)
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != sessionCookieName {
		t.Fatal("missing login session cookie")
	}
	return cookies[0]
}

func setupTestStatus(t *testing.T, response *httptest.ResponseRecorder) SetupStatus {
	t.Helper()
	assertSetupCode(t, response, 200)
	var status SetupStatus
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Steps == nil {
		t.Fatal("setup response must include steps as a JSON array")
	}
	return status
}

func assertSetupCode(t *testing.T, response *httptest.ResponseRecorder, want int) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("status = %d, want %d, body = %s", response.Code, want, response.Body.String())
	}
}
