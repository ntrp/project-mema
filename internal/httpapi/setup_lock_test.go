package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestSetupFinalizationSerializesPathMappingWrites(t *testing.T) {
	store, pool := setupTestStore(t)
	createSetupTestAdmin(t, store)
	createSetupTestRoots(t, store)
	entered, release := make(chan struct{}), make(chan struct{})
	services := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(entered)
		<-release
		fmt.Fprint(w, `{"results":[]}`)
	}))
	defer services.Close()
	configureSetupTestIntegrations(t, pool, services.URL)
	router := setupTestRouter(store, services.Client())
	admin := setupTestLogin(t, router, "admin", "admin-password")
	for _, id := range []string{"roots", "indexer", "downloadClient"} {
		assertSetupCode(t, requestSetupStep(router, admin, id, id != "roots"), 200)
	}
	finished := make(chan *httptest.ResponseRecorder, 1)
	go func() { finished <- requestSetupStep(router, admin, "tmdb", false) }()
	select {
	case <-entered:
	case response := <-finished:
		t.Fatalf("setup finished before TMDB was checked: %s", response.Body)
	}
	defer func() {
		close(release)
		if status := setupTestStatus(t, <-finished); !status.Completed {
			t.Errorf("setup did not complete after releasing the probe: %+v", status)
		}
	}()

	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context())
	if _, err := tx.Exec(t.Context(), `set local lock_timeout = '150ms'`); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(t.Context(), `insert into app.path_mappings (id, client_path, app_path) values (gen_random_uuid(), '/client', '/app')`)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
		t.Fatalf("mapping write should wait for setup finalization, got %v", err)
	}
}
