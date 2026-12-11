package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"sync/atomic"
	"testing"

	"media-manager/internal/storage"
)

func TestSetupBootstrapStartsWithLibrary(t *testing.T) {
	store, _ := setupTestStore(t)
	router := setupTestRouter(store, http.DefaultClient)
	response := setupTestRequest(router, "POST", "/setup/bootstrap", `{"username":"admin","password":"bootstrap-password"}`, nil)
	assertSetupCode(t, response, http.StatusNoContent)
	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("bootstrap must return a session cookie")
	}
	admin := cookies[0]
	state, err := store.GetSetupState(t.Context())
	if err != nil || string(state.Steps) != "[]" {
		t.Fatalf("bootstrap saved setup outcomes: %s, error = %v", state.Steps, err)
	}
	assertSetupCode(t, requestSetupStep(router, admin, "database", false), http.StatusBadRequest)
	createSetupTestRoots(t, store)
	response = requestSetupStep(router, admin, "roots", false)
	status := setupTestStatus(t, response)
	assertSetupIDs(t, status, "roots")
	assertSetupOutcome(t, status, "roots", true, false)
	if status.Completed || bytes.Contains(response.Body.Bytes(), []byte(`"databaseRequired"`)) {
		t.Fatalf("unexpected first Library outcome: %s", response.Body)
	}
}

func TestAdvanceSetupStepAnyOrderRecheckSkipAndCompletion(t *testing.T) {
	store, pool := setupTestStore(t)
	ctx := t.Context()
	createSetupTestAdmin(t, store)
	password := "user-password"
	if _, err := store.CreateUser(ctx, storage.UserInput{Username: "viewer", Password: &password, Role: "user"}); err != nil {
		t.Fatal(err)
	}
	var probes atomic.Int32
	var tmdbReady atomic.Bool
	services := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probes.Add(1)
		if r.URL.Path != "/search/movie" || !tmdbReady.Load() {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"results":[]}`)
	}))
	t.Cleanup(services.Close)
	configureSetupTestIntegrations(t, pool, services.URL)

	router := setupTestRouter(store, services.Client())
	admin := setupTestLogin(t, router, "admin", "admin-password")
	viewer := setupTestLogin(t, router, "viewer", password)
	assertSetupCode(t, requestSetupStep(router, nil, "roots", false), 401)
	assertSetupCode(t, requestSetupStep(router, viewer, "roots", false), 403)
	for _, id := range []string{"unknown", "pathMappings", "roots", "tmdb"} {
		assertSetupCode(t, requestSetupStep(router, admin, id, true), 400)
	}
	assertSetupCode(t, setupTestRequest(router, "POST", "/setup/step", `{"id":"roots"}`, admin), 400)

	advance := func(id string, skip bool) SetupStatus {
		t.Helper()
		return setupTestStatus(t, requestSetupStep(router, admin, id, skip))
	}
	assertSetupOutcome(t, advance("downloadClient", true), "downloadClient", false, true)
	failedTMDB := advance("tmdb", false)
	assertSetupOutcome(t, failedTMDB, "tmdb", false, false)
	assertSetupIDs(t, failedTMDB, "tmdb", "downloadClient")
	assertSetupCode(t, setupTestRequest(router, "POST", "/auth/logout", "", admin), 204)
	router = setupTestRouter(storage.NewSettingsStore(pool), services.Client())
	admin = setupTestLogin(t, router, "admin", "admin-password")
	persisted := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", admin))
	if !reflect.DeepEqual(failedTMDB, persisted) || probes.Load() != 1 {
		t.Fatalf("GET after restart did not restore outcomes without probing: %+v; probes=%d", persisted, probes.Load())
	}
	for _, cookie := range []*http.Cookie{nil, viewer} {
		public := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", cookie))
		if len(public.Steps) != 0 {
			t.Fatalf("non-admin setup status leaked outcomes: %+v", public)
		}
	}

	seriesRoot := t.TempDir()
	if _, err := store.CreateLibraryFolder(ctx, t.TempDir(), "movie"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateLibraryFolder(ctx, seriesRoot, "series"); err != nil {
		t.Fatal(err)
	}
	assertSetupOutcome(t, advance("roots", false), "roots", true, false)
	if err := os.Remove(seriesRoot); err != nil {
		t.Fatal(err)
	}
	assertSetupOutcome(t, advance("roots", false), "roots", false, false)
	tmdbReady.Store(true)
	assertSetupOutcome(t, advance("tmdb", false), "tmdb", true, false)
	incomplete := advance("indexer", true)
	assertSetupOutcome(t, incomplete, "indexer", false, true)
	assertSetupIDs(t, incomplete, "roots", "tmdb", "indexer", "downloadClient")
	if incomplete.Completed {
		t.Fatal("an earlier failed recheck must block completion")
	}
	if err := os.Mkdir(seriesRoot, 0700); err != nil {
		t.Fatal(err)
	}
	if err := store.ResetSetupState(ctx); err != nil {
		t.Fatal(err)
	}
	assertSetupOutcome(t, advance("roots", false), "roots", true, false)
	assertSetupOutcome(t, advance("tmdb", false), "tmdb", true, false)
	assertSetupOutcome(t, advance("downloadClient", true), "downloadClient", false, true)
	mapping, err := store.CreatePathMapping(ctx, storage.PathMappingInput{ClientPath: "/client/downloads", AppPath: t.TempDir() + "/missing"})
	if err != nil {
		t.Fatal(err)
	}
	blocked := advance("indexer", true)
	assertSetupOutcome(t, blocked, "roots", false, false)
	if blocked.Completed {
		t.Fatal("an inaccessible saved path mapping must block completion")
	}
	assertSetupCode(t, setupTestRequest(router, "DELETE", "/settings/library/path-mappings/"+mapping.ID.String(), "", admin), 204)
	if _, err := pool.Exec(ctx, `update app.metadata_providers set enabled = false where type = 'tmdb'`); err != nil {
		t.Fatal(err)
	}
	stale := advance("roots", false)
	assertSetupOutcome(t, stale, "tmdb", false, false)
	if stale.Completed {
		t.Fatal("an earlier pass must not allow a now-disabled provider")
	}
	if _, err := pool.Exec(ctx, `update app.metadata_providers set enabled = true where type = 'tmdb'`); err != nil {
		t.Fatal(err)
	}
	completed := advance("tmdb", false)
	assertSetupOutcome(t, completed, "roots", true, false)
	assertSetupIDs(t, completed, "roots", "tmdb", "indexer", "downloadClient")
	if !completed.Completed || probes.Load() != 5 {
		t.Fatalf("expected completion with TMDB rechecked and skipped integrations not probed: %+v; probes=%d", completed, probes.Load())
	}
	if status := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", admin)); !reflect.DeepEqual(completed, status) {
		t.Fatalf("final outcome did not persist: %+v", status)
	}
	assertSetupCode(t, requestSetupStep(router, admin, "roots", false), 409)
	assertSetupCode(t, setupTestRequest(router, "GET", "/settings/users", "", admin), 200)
	assertSetupCode(t, setupTestRequest(router, "POST", "/setup/reset", "", admin), 200)
	reset := advance("indexer", true)
	assertSetupIDs(t, reset, "indexer")
	if reset.Completed {
		t.Fatal("reset did not clear completed setup")
	}
}

func TestAdvanceSetupStepSerializesConcurrentRequests(t *testing.T) {
	store, pool := setupTestStore(t)
	createSetupTestAdmin(t, store)
	var probes atomic.Int32
	services := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		probes.Add(1)
		fmt.Fprint(w, `{"results":[]}`)
	}))
	t.Cleanup(services.Close)
	configureSetupTestIntegrations(t, pool, services.URL)
	createSetupTestRoots(t, store)
	first := setupTestRouter(store, services.Client())
	second := setupTestRouter(storage.NewSettingsStore(pool), services.Client())
	admin := setupTestLogin(t, first, "admin", "admin-password")
	request := func(ids ...string) []*httptest.ResponseRecorder {
		start := make(chan struct{})
		results := make(chan *httptest.ResponseRecorder, len(ids))
		for i, id := range ids {
			router := first
			if i%2 == 0 {
				router = second
			}
			go func() {
				<-start
				results <- requestSetupStep(router, admin, id, id == "indexer" || id == "downloadClient")
			}()
		}
		close(start)
		responses := make([]*httptest.ResponseRecorder, 0, len(ids))
		for range ids {
			responses = append(responses, <-results)
		}
		return responses
	}

	for _, response := range request("tmdb", "tmdb", "roots", "indexer") {
		if status := setupTestStatus(t, response); status.Completed {
			t.Fatalf("completed before Downloads was resolved: %+v", status)
		}
	}
	status := setupTestStatus(t, setupTestRequest(first, "GET", "/setup", "", admin))
	assertSetupIDs(t, status, "roots", "tmdb", "indexer")
	if probes.Load() != 2 {
		t.Fatalf("expected both TMDB rechecks to run while setup was incomplete, got %d", probes.Load())
	}

	var completed int
	for _, response := range request("downloadClient", "downloadClient") {
		if response.Code == http.StatusOK {
			if status := setupTestStatus(t, response); !status.Completed {
				t.Fatalf("final skip did not complete setup: %+v", status)
			}
			completed++
		} else {
			assertSetupCode(t, response, http.StatusConflict)
		}
	}
	if completed != 1 {
		t.Fatalf("expected only one final outcome, got %d", completed)
	}
}

func TestAdvanceSetupStepNormalizesLegacySnapshots(t *testing.T) {
	store, pool := setupTestStore(t)
	ctx := t.Context()
	createSetupTestAdmin(t, store)
	router := setupTestRouter(store, http.DefaultClient)
	admin := setupTestLogin(t, router, "admin", "admin-password")
	const legacyPrefix = `[{"id":"database","ok":true},{"id":"tmdb","skipped":true},
		{"id":"indexer","skipped":true},{"id":"downloadClient","skipped":true},{"id":"roots","ok":true}`
	const oldAllChecks = `[{"id":"database","ok":true},{"id":"tmdb","ok":true},
		{"id":"indexer","ok":false},{"id":"downloadClient","ok":true},{"id":"roots","ok":true},{"id":"pathMappings","ok":true}]`
	setState := func(t *testing.T, steps string, complete bool) {
		t.Helper()
		if _, err := pool.Exec(ctx, `update app.setup_state set steps = $1::jsonb, completed = $2`, steps, complete); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name, steps string
		want        []string
	}{
		{"wizard prefix", legacyPrefix + `]`, []string{"indexer", "downloadClient"}},
		{"six wizard outcomes", legacyPrefix + `,{"id":"pathMappings","ok":false}]`, []string{"indexer", "downloadClient"}},
		{"old bulk checks", oldAllChecks, []string{"tmdb", "indexer", "downloadClient"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setState(t, tc.steps, false)
			resumed := setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", admin))
			assertSetupIDs(t, resumed, tc.want...)
			checked := setupTestStatus(t, requestSetupStep(router, admin, "indexer", true))
			assertSetupIDs(t, checked, tc.want...)
			if checked.Completed {
				t.Fatal("an old Library outcome completed setup without rechecking the roots")
			}
			checked = setupTestStatus(t, requestSetupStep(router, admin, "roots", false))
			assertSetupOutcome(t, checked, "roots", false, false)
			if checked.Completed {
				t.Fatal("the Library check passed with no saved roots")
			}
			row, err := store.GetSetupState(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var saved []SetupStep
			if err := json.Unmarshal(row.Steps, &saved); err != nil || !reflect.DeepEqual(saved, checked.Steps) {
				t.Fatalf("expected the canonical results on disk, got %s (decode error: %v)", row.Steps, err)
			}
		})
	}

	setState(t, legacyPrefix+`,{"id":"pathMappings","skipped":true}]`, true)
	assertSetupCode(t, requestSetupStep(router, admin, "roots", false), 409)
	for _, status := range []SetupStatus{
		setupTestStatus(t, setupTestRequest(router, "GET", "/setup", "", admin)),
		setupTestStatus(t, setupTestRequest(router, "POST", "/setup/complete", "", admin)),
	} {
		if !status.Completed {
			t.Fatalf("historical completion was revoked: %+v", status)
		}
		assertSetupIDs(t, status, "tmdb", "indexer", "downloadClient", "roots", "pathMappings")
	}
	assertSetupCode(t, setupTestRequest(router, "GET", "/settings/users", "", admin), 200)
}
