package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"media-manager/internal/config"
	"media-manager/internal/dlna"
	"media-manager/internal/downloadclients"
	"media-manager/internal/events"
	"media-manager/internal/httpapi"
	"media-manager/internal/indexers"
	"media-manager/internal/jobs"
	"media-manager/internal/logging"
	"media-manager/internal/metadata"
	"media-manager/internal/storage"
	"media-manager/internal/subtitles"
	"media-manager/internal/web"
)

func configureFileLogging(ctx context.Context, store *storage.SettingsStore) error {
	settings, err := store.GetLogFileSettings(ctx)
	if err != nil {
		return fmt.Errorf("log file settings load failed: %w", err)
	}
	if err := logging.Default.ConfigureFile(logging.FileSettings{
		Enabled:       settings.Enabled,
		Directory:     settings.Directory,
		RetentionDays: int(settings.RetentionDays),
	}); err != nil {
		return fmt.Errorf("log file setup failed: %w", err)
	}
	return nil
}

func ensureMediaDataDir(path string) error {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return fmt.Errorf("media data directory setup failed: %w", err)
	}
	return nil
}

func openDatabase(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return nil, errDatabaseUnavailable
	}
	const probeTimeout = 3 * time.Second
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, errDatabaseUnavailable
	}
	// Pool connections can keep dialing after Ping's context is cancelled.
	if poolConfig.ConnConfig.ConnectTimeout <= 0 || poolConfig.ConnConfig.ConnectTimeout > probeTimeout {
		poolConfig.ConnConfig.ConnectTimeout = probeTimeout
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, errDatabaseUnavailable
	}
	pingCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	err = pool.Ping(pingCtx)
	cancel()
	if err != nil {
		pool.Close()
		return nil, errDatabaseUnavailable
	}
	if err := storage.EnsureSchema(ctx, cfg.DatabaseURL); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database schema setup failed: %w", err)
	}
	if err := jobs.EnsureSchema(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("job schema setup failed: %w", err)
	}
	return pool, nil
}

func newConnectedApp(cfg config.Config, pool *pgxpool.Pool) (*connectedApp, error) {
	apiRouter := chi.NewRouter()
	apiRouter.Use(middleware.Recoverer)
	settingsStore := storage.NewSettingsStore(pool)
	httpClient := &http.Client{Timeout: 10 * time.Second}
	downloadClientService := downloadclients.NewService(httpClient)
	indexerService := indexers.NewService(httpClient)
	metadataService := metadata.NewService(httpClient, settingsStore)
	metadataService.ConfigureAniDBArtworkCache(cfg.MediaDataDir)
	eventBroker := events.NewBroker()
	subtitleService := subtitles.NewServiceForEnvironment(httpClient, cfg.IsDevelopment())
	jobClient, err := jobs.NewClient(pool, settingsStore, indexerService, downloadClientService, subtitleService, eventBroker)
	if err != nil {
		return nil, fmt.Errorf("job client setup failed: %w", err)
	}
	dlnaManager := dlna.NewManager(settingsStore, "http://"+cfg.Addr)
	apiServer := httpapi.NewServer(cfg, settingsStore, downloadClientService, indexerService, metadataService, jobClient, eventBroker)
	apiServer.SetDLNAManager(dlnaManager)
	apiRouter.Get("/docs", httpapi.SwaggerUIHandler)
	apiRouter.Get("/openapi.yaml", httpapi.OpenAPISpecHandler)
	httpapi.HandlerWithOptions(apiServer, httpapi.ChiServerOptions{
		BaseRouter:  apiRouter,
		Middlewares: []httpapi.MiddlewareFunc{apiServer.EnforceSetup},
	})

	return &connectedApp{
		Handler: routeDLNA(appRouter(cfg, apiRouter), dlnaManager.Handler()),
		pool:    pool,
		jobs:    jobClient,
		dlna:    dlnaManager,
	}, nil
}

func appRouter(cfg config.Config, apiRouter http.Handler) http.Handler {
	router := chi.NewRouter()
	router.Mount("/api", apiRouter)
	if !cfg.IsDevelopment() {
		router.Handle("/*", web.StaticHandler(cfg.WebDir))
	}
	return router
}

func routeDLNA(next http.Handler, dlnaHandler http.Handler) http.Handler {
	stripped := http.StripPrefix("/dlna", dlnaHandler)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dlna" || strings.HasPrefix(r.URL.Path, "/dlna/") {
			stripped.ServeHTTP(w, r)
			return
		}
		if isRootDLNAPath(r.URL.Path) {
			dlnaHandler.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isRootDLNAPath(path string) bool {
	switch path {
	case "/rootDesc.xml", "/contentDirectory.xml", "/connectionManager.xml", "/mediaReceiverRegistrar.xml",
		"/icon-256.png", "/icon-128.png", "/icon-120.png", "/icon-48.png":
		return true
	default:
		return strings.HasPrefix(path, "/control/") ||
			strings.HasPrefix(path, "/resource/") ||
			strings.HasPrefix(path, "/artwork/") ||
			strings.HasPrefix(path, "/subtitle/") ||
			strings.HasPrefix(path, "/events/")
	}
}
