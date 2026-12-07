package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"media-manager/internal/config"
	"media-manager/internal/dlna"
	"media-manager/internal/jobs"
	"media-manager/internal/storage"
)

var errDatabaseUnavailable = errors.New("database is not configured or could not be reached")

type connectedApp struct {
	http.Handler
	pool *pgxpool.Pool
	jobs *jobs.Client
	dlna *dlna.Manager
}

func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := ensureMediaDataDir(cfg.MediaDataDir); err != nil {
		return err
	}
	return run(ctx, cfg)
}

func run(ctx context.Context, cfg config.Config) (runErr error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	active, err := startConnectedApp(ctx, cfg)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           active,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	defer func() {
		cancel()
		runErr = errors.Join(runErr, shutdown(server, active))
	}()

	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	serverDone := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", listener.Addr())
		serverDone <- server.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		return nil
	case err := <-serverDone:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func startConnectedApp(ctx context.Context, cfg config.Config) (app *connectedApp, startErr error) {
	pool, err := openDatabase(ctx, cfg)
	if err != nil {
		return nil, err
	}
	defer func() {
		if startErr != nil {
			pool.Close()
		}
	}()
	if err := configureFileLogging(ctx, storage.NewSettingsStore(pool)); err != nil {
		return nil, err
	}
	app, err = newConnectedApp(cfg, pool)
	if err != nil {
		return nil, err
	}
	if err := app.dlna.Start(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("dlna start failed: %w", err), stopDLNA(app.dlna))
	}
	if err := app.jobs.Start(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("job client start failed: %w", err), stopDLNA(app.dlna))
	}
	return app, nil
}

func stopDLNA(manager *dlna.Manager) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := manager.Stop(ctx); err != nil {
		return fmt.Errorf("dlna shutdown failed: %w", err)
	}
	return nil
}

func shutdown(server *http.Server, active *connectedApp) error {
	var stopErr error
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := server.Shutdown(ctx); err != nil {
		stopErr = errors.Join(fmt.Errorf("server shutdown failed: %w", err), server.Close())
	}
	cancel()
	defer active.pool.Close()
	stopErr = errors.Join(stopErr, stopDLNA(active.dlna))
	jobsCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := active.jobs.Stop(jobsCtx); err != nil {
		stopErr = errors.Join(stopErr, fmt.Errorf("job client shutdown failed: %w", err))
	}
	return stopErr
}
