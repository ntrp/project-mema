package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"media-manager/internal/storage"
	"media-manager/internal/testdb"
)

func TestSeedDevelopmentAdminMarksSetupComplete(t *testing.T) {
	t.Setenv("ADMIN_USERNAME", "local-admin")
	t.Setenv("ADMIN_PASSWORD", "local-password")
	ctx := t.Context()
	databaseURL := testdb.Create(t)
	if err := storage.EnsureSchema(ctx, databaseURL); err != nil {
		t.Fatal(err)
	}
	if err := withDB(ctx, databaseURL, func(db *sql.DB) error {
		if err := seedDevelopmentAdmin(ctx, db); err != nil {
			return err
		}
		var hash string
		var completed bool
		if err := db.QueryRowContext(ctx, `select password_hash, completed from app.users, app.setup_state where username = 'local-admin' and role = 'admin' and singleton`).Scan(&hash, &completed); err != nil {
			return err
		}
		if !completed || !storage.VerifyPassword("local-password", hash) {
			t.Fatal("development admin credentials or completed setup were not seeded")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestOptionalSeedOnlyIgnoresMissingFile(t *testing.T) {
	db, err := sql.Open("pgx", defaultDatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if err := applyOptionalSeed(context.Background(), db, filepath.Join(t.TempDir(), "missing.sql")); err != nil {
		t.Fatalf("missing optional seed: %v", err)
	}

	path := filepath.Join(t.TempDir(), "dev.local.sql")
	if err := os.WriteFile(path, []byte("select 1;"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := applyOptionalSeed(context.Background(), db, path); err == nil {
		t.Fatal("existing local seed failure must stop the reset")
	}
}
