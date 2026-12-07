package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"media-manager/internal/config"
	"media-manager/internal/testdb"
)

func TestRunRequiresDatabaseAtStartup(t *testing.T) {
	unreachable := "postgres://user:private-test-password@" + testStartupAddress(t) + "/mema?sslmode=disable"
	for _, tc := range []struct{ name, dsn string }{
		{"missing", ""},
		{"unreachable", unreachable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			err := run(ctx, config.Config{Addr: "127.0.0.1:0", DatabaseURL: tc.dsn})
			if !errors.Is(err, errDatabaseUnavailable) || strings.Contains(err.Error(), "private-test-password") {
				t.Fatalf("startup error = %v, want database unavailable without credentials", err)
			}
		})
	}
}

func TestRunServesSetupWithDatabase(t *testing.T) {
	cfg := config.Config{DatabaseURL: testdb.Create(t), Addr: testStartupAddress(t), MediaDataDir: t.TempDir()}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	done := make(chan error, 1)
	go func() { done <- run(ctx, cfg) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("run: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Error("app did not shut down")
		}
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+cfg.Addr+"/api/setup", nil)
	if err != nil {
		t.Fatal(err)
	}
	for ctx.Err() == nil {
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("setup status = %d, want 200", res.StatusCode)
		}
		return
	}
	t.Fatal("app did not serve setup")
}

func TestRunRejectsBrokenDatabaseSchema(t *testing.T) {
	dsn := testdb.Create(t)
	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(t.Context(), `create schema app; create table app.users (broken int)`); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err = run(ctx, config.Config{Addr: "127.0.0.1:0", DatabaseURL: dsn})
	if err == nil || !strings.Contains(err.Error(), "database schema setup failed") {
		t.Fatalf("startup error = %v, want fatal schema error", err)
	}
}

func TestRunRejectsInvalidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mema.yaml")
	t.Setenv("MEMA_CONFIG_FILE", path)
	if err := os.WriteFile(path, []byte("unknown_field: invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context()); err == nil || !strings.Contains(err.Error(), "invalid config file") {
		t.Fatalf("startup error = %v, want invalid config error", err)
	}
}

func testStartupAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}
