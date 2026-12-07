package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"media-manager/internal/config"
	"media-manager/internal/testdb"
)

func TestOpenDatabaseCreatesRiverSchemaWithoutDefaultAdmin(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("ADMIN_USERNAME", "admin")
	t.Setenv("ADMIN_PASSWORD", "admin")
	cfg := config.Config{DatabaseURL: testdb.Create(t)}
	for range 2 {
		pool, err := openDatabase(context.Background(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		var jobsExist, queuesExist, usersExist bool
		err = pool.QueryRow(context.Background(), `
			select to_regclass('river_job') is not null, to_regclass('river_queue') is not null,
			       exists (select 1 from app.users)
		`).Scan(&jobsExist, &queuesExist, &usersExist)
		pool.Close()
		if err != nil {
			t.Fatal(err)
		}
		if usersExist {
			t.Fatal("startup created a default user")
		}
		if !jobsExist || !queuesExist {
			t.Fatalf("River tables missing: river_job=%v river_queue=%v", jobsExist, queuesExist)
		}
	}
}

func TestNewConnectedAppGatesNormalAPIUntilSetup(t *testing.T) {
	cfg := config.Config{DatabaseURL: testdb.Create(t), AppEnv: "production", MediaDataDir: t.TempDir()}
	pool, err := openDatabase(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	app, err := newConnectedApp(cfg, pool)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{
		"/api/health":         http.StatusOK,
		"/api/setup":          http.StatusOK,
		"/api/settings/users": http.StatusConflict,
	} {
		res := httptest.NewRecorder()
		app.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != want {
			t.Errorf("GET %s: got %d, want %d; body = %s", path, res.Code, want, res.Body.String())
		}
	}
}

func TestDevelopmentRouterDoesNotServeFrontendFallback(t *testing.T) {
	api := chi.NewRouter()
	api.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := appRouter(config.Config{AppEnv: "development"}, api)

	apiResponse := httptest.NewRecorder()
	handler.ServeHTTP(apiResponse, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if apiResponse.Code != http.StatusNoContent {
		t.Fatalf("api status = %d", apiResponse.Code)
	}

	pageResponse := httptest.NewRecorder()
	handler.ServeHTTP(pageResponse, httptest.NewRequest(http.MethodGet, "/movies/example", nil))
	if pageResponse.Code != http.StatusNotFound {
		t.Fatalf("frontend fallback status = %d", pageResponse.Code)
	}
}
