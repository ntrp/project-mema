package backupdb_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"media-manager/internal/backupdb"
	"media-manager/internal/storage"
	"media-manager/internal/testdb"
)

func fresh(t *testing.T, name string) (*backupdb.Database, *pgxpool.Pool) {
	t.Helper()
	ctx := t.Context()
	url := testdb.Create(t)
	if err := storage.EnsureSchema(ctx, url); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	store := storage.NewSettingsStore(pool)
	if name != "" {
		if err := store.BootstrapAdmin(ctx, name, "user-"+name+"-fixture", "session-"+name, time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	return store.BackupDatabase(), pool
}

func execute(t *testing.T, pool *pgxpool.Pool, statement string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), statement); err != nil {
		t.Fatal(err)
	}
}

const movie = "09d48f8e-ba39-48b0-9872-7b6926e6a205"
const folder = "89d48f8e-ba39-48b0-9872-7b6926e6a205"

func sample(t *testing.T) ([]byte, backupdb.Summary) {
	t.Helper()
	db, pool := fresh(t, "original")
	execute(t, pool, `
		UPDATE app.setup_state SET completed=true;
		INSERT INTO app.library_folders (id, path) VALUES ('`+folder+`', '/data/films');
		INSERT INTO app.media_items (id, media_type, title, library_folder_id, genres)
			VALUES ('`+movie+`', 'movie', E'雪\tpreview\nfilm', '`+folder+`', '["Comedy"]');
		INSERT INTO app.subtitle_providers (id, name, type, secret_settings_json)
			VALUES (gen_random_uuid(), 'fixture', 'mock', '{"token":"fixture-value"}');
		UPDATE app.metadata_providers SET api_key='sample-value' WHERE type='tmdb';
		INSERT INTO app.download_clients (id, name, type, base_url)
			VALUES (gen_random_uuid(),'client','transmission','http://client.invalid');
		INSERT INTO app.media_file_history (id, media_item_id, file_path, operation, status)
			VALUES (gen_random_uuid(), '`+movie+`', '/data/films/f.mp4','imported','succeeded');
		INSERT INTO app.system_job_executions (river_job_id,classification,status,kind,queue,scheduled_at,created_at,args)
			VALUES (123,'one_shot','running','fixture','fixture',now(),now(),'{"diagnostic":"private-job-data"}');`)
	data, report, err := db.Capture(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("session-original")) || bytes.Contains(data, []byte("private-job-data")) {
		t.Fatal("snapshot includes live session or transient jobs")
	}
	if !report.SetupComplete || report.Users != 1 || report.Providers != 3 || report.Profiles == 0 ||
		report.MediaItems != 1 || report.LibraryFolders != 1 {
		t.Fatalf("unexpected summary: %+v", report)
	}
	return data, report
}

func TestRestorePreservesDurableStateAndDropsAllSessions(t *testing.T) {
	ctx := t.Context()
	data, report := sample(t)
	db, pool := fresh(t, "temporary")
	if ok, err := db.CanRestore(ctx); err != nil || !ok {
		t.Fatalf("fresh target not recognized: %t %v", ok, err)
	}
	if got, err := db.Inspect(ctx, data); err != nil || got != report {
		t.Fatalf("inspection returned %+v, %v", got, err)
	}
	checkTemporary(t, pool)
	if err := db.Restore(ctx, data); err != nil {
		t.Fatal(err)
	}
	var hash, title string
	var ok bool
	err := pool.QueryRow(ctx, `SELECT password_hash, title,
		username='original' AND genres='["Comedy"]'::jsonb AND
		(SELECT completed FROM app.setup_state) AND
		(SELECT path FROM app.library_folders WHERE id=m.library_folder_id)='/data/films' AND
		(SELECT api_key FROM app.metadata_providers WHERE type='tmdb')='sample-value' AND
		(SELECT secret_settings_json->>'token' FROM app.subtitle_providers)='fixture-value' AND
		(SELECT name FROM app.download_clients)='client' AND
		EXISTS (SELECT FROM app.media_file_history WHERE media_item_id=m.id) AND
		NOT EXISTS (SELECT FROM app.sessions) AND NOT EXISTS (SELECT FROM app.system_job_executions)
		FROM app.users CROSS JOIN app.media_items m`).Scan(&hash, &title, &ok)
	if err != nil || !ok || title != "雪\tpreview\nfilm" || !storage.VerifyPassword("user-original-fixture", hash) {
		t.Fatalf("restored state mismatch: %v", err)
	}
	if ok, err := db.CanRestore(ctx); err != nil || ok {
		t.Fatalf("occupied: %t %v", ok, err)
	}
	execute(t, pool, "UPDATE app.setup_state SET completed=false")
	if err := db.Restore(ctx, data); !errors.Is(err, backupdb.ErrNotEmpty) {
		t.Fatalf("reset flag must not overwrite live data: %v", err)
	}
}

func checkTemporary(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var ok bool
	err := pool.QueryRow(t.Context(), `SELECT
		(SELECT username FROM app.users)='temporary' AND
		(SELECT id FROM app.sessions)='session-temporary' AND
		NOT EXISTS (SELECT FROM app.media_items)`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("the target changed: %t %v", ok, err)
	}
}

func TestInvalidDataAndRestoreFailureLeaveTargetIntact(t *testing.T) {
	ctx := t.Context()
	data, _ := sample(t)
	db, pool := fresh(t, "temporary")
	invalid := func(from, to string) []byte {
		replaced := bytes.Replace(data, []byte(from), []byte(to), 1)
		if bytes.Equal(data, replaced) {
			t.Fatal("fixture not found")
		}
		return replaced
	}
	for _, bad := range [][]byte{
		data[:10], data[:len(data)-1], append(bytes.Clone(data), 0),
		invalid("MemaDB", "Old_DB"), invalid("admin", "user "),
		invalid(movie, strings.Repeat("x", len(movie))),
	} {
		if _, err := db.Inspect(ctx, bad); !errors.Is(err, backupdb.ErrIncompatible) {
			t.Fatalf("inspect should reject invalid rows: %v", err)
		}
		if err := db.Restore(ctx, bad); !errors.Is(err, backupdb.ErrIncompatible) {
			t.Fatalf("restore should reject invalid rows: %v", err)
		}
		checkTemporary(t, pool)
	}
	// The folder row no longer matches the reference from media_items. The
	// target's old rows must survive even a late foreign-key failure.
	orphan := invalid(folder, "12345678-ba39-48b0-9872-7b6926e6a205")
	if _, err := db.Inspect(ctx, orphan); !errors.Is(err, backupdb.ErrIncompatible) {
		t.Fatalf("preview should catch orphaned references: %v", err)
	}
	if err := db.Restore(ctx, orphan); !errors.Is(err, backupdb.ErrIncompatible) {
		t.Fatalf("expected foreign-key failure: %v", err)
	}
	checkTemporary(t, pool)
	execute(t, pool, "ALTER TABLE app.users ADD COLUMN incompatible text")
	if err := db.Restore(ctx, data); !errors.Is(err, backupdb.ErrIncompatible) {
		t.Fatalf("schema mismatch accepted: %v", err)
	}
	checkTemporary(t, pool)
}
