package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"media-manager/internal/downloadclients"
	"media-manager/internal/indexers"
	"media-manager/internal/metadata"
	"media-manager/internal/storage"
	"media-manager/internal/testdb"
)

func TestSetupStepsChecksSavedConfigurationOnEveryAttempt(t *testing.T) {
	ctx := t.Context()
	pool := setupValidationPool(t)
	exec := func(statement string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, statement, args...); err != nil {
			t.Fatal(err)
		}
	}

	const secret = "private-setup-test-token"
	var healthy atomic.Bool
	var requests atomic.Int32
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if !healthy.Load() {
			fmt.Fprintf(w, "<html>Unavailable: %s</html>", r.URL.RawQuery)
			return
		}
		query := r.URL.Query()
		switch {
		case r.URL.Path == "/search/movie" && query.Get("api_key") == secret:
			fmt.Fprint(w, `{"results":[]}`)
		case query.Get("t") == "caps" && query.Get("apikey") == secret:
			fmt.Fprint(w, `<caps><server title="Test Indexer"/></caps>`)
		case query.Get("mode") == "version" && query.Get("apikey") == secret:
			fmt.Fprint(w, `{"version":"4.0"}`)
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	t.Cleanup(endpoint.Close)

	settings := storage.NewSettingsStore(pool)
	s := &Server{
		settings:        settings,
		metadata:        metadata.NewService(endpoint.Client(), nil),
		indexers:        indexers.NewService(endpoint.Client()),
		downloadClients: downloadclients.NewService(endpoint.Client()),
	}
	exec(`update app.metadata_providers set base_url = $1, api_key = $2, enabled = false where type = 'tmdb'`, endpoint.URL, secret)
	exec(`insert into app.indexers (id, name, definition_id, base_url, api_key, enabled)
	      values (gen_random_uuid(), 'Test Indexer', 'generic-torznab', $1, $2, false)`, endpoint.URL, secret)
	exec(`insert into app.download_clients (id, name, type, protocol, base_url, api_key, enabled)
	      values (gen_random_uuid(), 'Test Download Client', 'sabnzbd', 'usenet', $1, $2, false)`, endpoint.URL, secret)
	assertSteps := func(want ...bool) {
		t.Helper()
		assertSetupValidationSteps(t, s, endpoint.URL, secret, want...)
	}
	assertSteps(false, false, false, false)

	seriesRoot := filepath.Join(t.TempDir(), "series")
	if err := os.MkdirAll(seriesRoot, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := settings.CreateLibraryFolder(ctx, seriesRoot, "series"); err != nil {
		t.Fatal(err)
	}
	assertSteps(false, false, false, false)

	movieRoot := filepath.Join(t.TempDir(), "movie")
	if err := os.MkdirAll(movieRoot, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := settings.CreateLibraryFolderWithManual(ctx, movieRoot, "movie", true); err != nil {
		t.Fatal(err)
	}
	assertSteps(true, false, false, false)
	if got := requests.Load(); got != 0 {
		t.Fatalf("disabled integrations sent %d requests", got)
	}

	exec(`update app.metadata_providers set enabled = true where type = 'tmdb'`)
	exec(`update app.indexers set enabled = true`)
	exec(`update app.download_clients set enabled = true`)
	mappedDirectory := filepath.Join(t.TempDir(), "mapped")
	if _, err := settings.CreatePathMapping(ctx, storage.PathMappingInput{ClientPath: "/client/downloads", AppPath: mappedDirectory}); err != nil {
		t.Fatal(err)
	}
	assertSteps(false, false, false, false)
	if got := requests.Load(); got != 3 {
		t.Fatalf("failed attempt sent %d requests, want 3", got)
	}

	if err := os.Mkdir(mappedDirectory, 0700); err != nil {
		t.Fatal(err)
	}
	healthy.Store(true)
	assertSteps(true, true, true, true)
	if got := requests.Load(); got != 6 {
		t.Fatalf("retry and failed attempt sent %d requests, want 6", got)
	}

	exec(`update app.metadata_providers set api_key = null where type = 'tmdb'`)
	assertSteps(true, false, true, true)

	pool.Close()
	assertSteps(false, false, false, false)
}

func TestSetupStepsReturnsCancellationInsteadOfStatus(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	steps, err := (&Server{}).setupSteps(ctx, nil)
	if steps != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("setupSteps returned %v, %v; want no steps and context.Canceled", steps, err)
	}
}

func assertSetupValidationSteps(t *testing.T, s *Server, endpointURL, secret string, want ...bool) {
	t.Helper()
	steps, err := s.setupSteps(t.Context(), s.settings)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{"roots", "tmdb", "indexer", "downloadClient"}
	if len(steps) != len(ids) {
		t.Fatalf("got %d steps, want %d", len(steps), len(ids))
	}
	for i, step := range steps {
		if step.Id != ids[i] || step.Ok != want[i] || step.Message == "" {
			t.Errorf("step %d: %+v, want %s ok=%v and a message", i, step, ids[i], want[i])
		}
		if strings.Contains(step.Message, secret) || strings.Contains(step.Message, endpointURL) {
			t.Errorf("step %s exposed connection details", step.Id)
		}
	}
}

func setupValidationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := testdb.Create(t)
	if err := storage.EnsureSchema(t.Context(), url); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}
