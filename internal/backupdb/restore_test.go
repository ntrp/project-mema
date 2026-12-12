package backupdb_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"media-manager/internal/backupdb"
)

func TestIneligibleTargetsAndUnsupportedSources(t *testing.T) {
	db, pool := fresh(t, "")
	ctx := t.Context()
	if ok, err := db.CanRestore(ctx); err != nil || !ok {
		t.Fatalf("before bootstrap: %t %v", ok, err)
	}
	if _, _, err := db.Capture(ctx); !errors.Is(err, backupdb.ErrIncompatible) {
		t.Fatalf("missing admin should block a backup: %v", err)
	}
	execute(t, pool, "UPDATE app.setup_state SET completed=true")
	if ok, err := db.CanRestore(ctx); err != nil || ok {
		t.Fatalf("completed target: %t %v", ok, err)
	}
	execute(t, pool, "UPDATE app.setup_state SET completed=false; UPDATE app.metadata_providers SET api_key='configured'")
	if ok, err := db.CanRestore(ctx); err != nil || ok {
		t.Fatalf("credentialed target: %t %v", ok, err)
	}
	execute(t, pool, "UPDATE app.metadata_providers SET api_key=NULL; INSERT INTO app.library_folders(id,path) VALUES(gen_random_uuid(),'/library')")
	if ok, err := db.CanRestore(ctx); err != nil || ok {
		t.Fatalf("populated library: %t %v", ok, err)
	}
	execute(t, pool, "UPDATE app.goose_db_version SET version_id=2 WHERE version_id=1")
	if _, err := db.Inspect(ctx, []byte("unused")); !errors.Is(err, backupdb.ErrIncompatible) {
		t.Fatalf("unsupported migration version: %v", err)
	}
}

func TestRestoreRollbackAfterStagingAndDeletion(t *testing.T) {
	data, _ := sample(t)
	db, pool := fresh(t, "temporary")
	execute(t, pool, `
		CREATE FUNCTION app.reject_restore() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION 'fixture-sensitive';
		END $$;
		CREATE TRIGGER simulate_failure BEFORE INSERT ON app.media_items
			FOR EACH ROW EXECUTE FUNCTION app.reject_restore();`)
	if _, err := db.Inspect(t.Context(), data); err != nil {
		t.Fatal(err)
	}
	if err := db.Restore(t.Context(), data); err != backupdb.ErrIncompatible {
		t.Fatalf("expected a safe restore error: %v", err)
	}
	checkTemporary(t, pool)
}

func TestRestoreReleasesInterruptedJobsAndKeepsExternalDownloads(t *testing.T) {
	ctx := t.Context()
	source, original := fresh(t, "original")
	execute(t, original, `
		INSERT INTO app.media_items(id,media_type,title) VALUES ('`+movie+`','movie','test');
		INSERT INTO app.download_activity(id,media_item_id,release_title,indexer_name,indexer_protocol,
			download_client_name,download_id,download_url,status)
		SELECT gen_random_uuid(),'`+movie+`',state,'fixture','torrent','client',external_id,'url',state
			FROM (VALUES ('queued',NULL), ('downloading','remote-id'), ('completed',NULL)) AS v(state,external_id);
		INSERT INTO app.media_component_sources(id,media_item_id,source_role,source_file_path,retained_path)
			VALUES (gen_random_uuid(),'`+movie+`','baseVideo','/input.mkv','/retained.mkv');
		INSERT INTO app.media_component_artifacts(id,media_item_id,source_id,stream_id,stream_type,output_path,status,job_id)
		SELECT gen_random_uuid(),media_item_id,id,1,'audio','/audio.mka','running','123'
			FROM app.media_component_sources;
		INSERT INTO app.media_component_assembly_runs(id,media_item_id,base_source_id,output_path,status,job_id)
		SELECT gen_random_uuid(),media_item_id,id,'/output.mkv',state,'456' FROM app.media_component_sources
			CROSS JOIN (VALUES ('queued'), ('succeeded')) AS v(state)`)
	data, _, err := source.Capture(ctx)
	if err != nil {
		t.Fatal(err)
	}
	db, pool := fresh(t, "temporary")
	if err := db.Restore(ctx, data); err != nil {
		t.Fatal(err)
	}
	var ok bool
	err = pool.QueryRow(ctx, `SELECT
		EXISTS (SELECT FROM app.download_activity WHERE release_title='queued' AND status='failed'
			AND failure_type='download' AND error LIKE '%restore%') AND
		EXISTS (SELECT FROM app.download_activity WHERE status='downloading' AND download_id='remote-id') AND
		EXISTS (SELECT FROM app.download_activity WHERE status='completed' AND error IS NULL) AND
		EXISTS (SELECT FROM app.media_component_artifacts WHERE status='failed' AND job_id IS NULL
			AND completed_at IS NOT NULL AND error_message LIKE '%restore%') AND
		EXISTS (SELECT FROM app.media_component_assembly_runs WHERE status='failed' AND job_id IS NULL
			AND completed_at IS NOT NULL AND error_message LIKE '%restore%') AND
		EXISTS (SELECT FROM app.media_component_assembly_runs WHERE status='succeeded' AND error_message IS NULL)`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("interrupted or externally tracked work inconsistent: %v", err)
	}
}

func TestRestoreRechecksWritesCommittedWhileWaitingForLock(t *testing.T) {
	data, _ := sample(t)
	db, pool := fresh(t, "temporary")
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	writer, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Rollback(ctx)
	if _, err := writer.Exec(ctx, "INSERT INTO app.tags(id,name) VALUES(gen_random_uuid(),'concurrent tag')"); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- db.Restore(ctx, data) }()
	for {
		select {
		case err := <-result:
			t.Fatalf("restore didn't wait for existing writer: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(25 * time.Millisecond):
		}
		var waiting bool
		err := pool.QueryRow(ctx, `
			SELECT EXISTS(SELECT FROM pg_locks
				WHERE database=(SELECT oid FROM pg_database WHERE datname=current_database())
				AND relation='app.tags'::regclass AND NOT granted AND mode='ShareRowExclusiveLock')`).Scan(&waiting)
		if err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
	}
	if err := writer.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-result; !errors.Is(err, backupdb.ErrNotEmpty) {
		t.Fatalf("overwrote a concurrent change: %v", err)
	}
	checkTemporary(t, pool)
}
