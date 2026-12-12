package backupdb

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
)

func applyTables(ctx context.Context, tx pgx.Tx, schema layout) error {
	// Serialize writers, allowing readers to see a consistent pre-commit
	// database. READ COMMITTED gets a fresh snapshot after other writers finish.
	tables := []string{"app.setup_state", "app.users", "app.sessions", "app.system_job_executions"}
	for _, t := range schema.tables {
		if t.name != "users" && t.name != "setup_state" {
			tables = append(tables, t.source())
		}
	}
	if _, err := tx.Exec(ctx, "LOCK TABLE "+strings.Join(tables, ",")+" IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return err
	}
	ok, err := canRestore(ctx, tx)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotEmpty
	}

	// Delete children first, then insert parents first with all foreign keys
	// enabled. Deleting users also invalidates the temporary admin's sessions.
	for i := len(schema.tables) - 1; i >= 0; i-- {
		if _, err := tx.Exec(ctx, "DELETE FROM "+schema.tables[i].source()); err != nil {
			return err
		}
	}
	for _, t := range schema.tables {
		if _, err := tx.Exec(ctx, "INSERT INTO "+t.source()+" SELECT * FROM "+t.staged()); err != nil {
			return dataError(err)
		}
	}
	// River jobs aren't portable. Keep downloads with an external client ID
	// available for status sync, but release work that has no surviving owner.
	_, err = tx.Exec(ctx, `
		UPDATE app.download_activity SET status='failed', failure_type='download', progress_percent=NULL,
			error='Interrupted by restore. Check the client before retrying.', updated_at=now()
		WHERE status IN ('queued','grabbed','downloading') AND nullif(btrim(download_id),'') IS NULL;
		UPDATE app.media_component_artifacts SET status='failed', job_id=NULL,
			error_message='Interrupted by restore. Retry extraction.', completed_at=now(), updated_at=now()
		WHERE status IN ('queued','running');
		UPDATE app.media_component_assembly_runs SET status='failed', job_id=NULL,
			error_message='Interrupted by restore. Retry assembly.', completed_at=now(), updated_at=now()
		WHERE status IN ('queued','running')`)
	return err
}
