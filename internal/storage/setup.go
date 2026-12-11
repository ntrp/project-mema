package storage

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	storagegen "media-manager/internal/storage/generated"
)

var ErrBootstrapClosed = errors.New("initial admin already exists")

type SetupState struct {
	BootstrapRequired bool
	Completed         bool
	Steps             json.RawMessage
}

func (s *SettingsStore) GetSetupState(ctx context.Context) (SetupState, error) {
	row, err := storagegen.New(s.pool).GetSetupState(ctx)
	return SetupState{BootstrapRequired: row.BootstrapRequired, Completed: row.Completed, Steps: row.Steps}, err
}

func (s *SettingsStore) IsSetupCompleted(ctx context.Context) (bool, error) {
	completed, err := storagegen.New(s.pool).IsSetupCompleted(ctx)
	return completed.Bool, err
}

// UpdateSetupState serializes setup attempts, reset, and writes to the settings being validated.
// Validation reads use the locking transaction so checks don't need a second pool connection.
func (s *SettingsStore) UpdateSetupState(ctx context.Context, update func(*SettingsStore, SetupState) (bool, json.RawMessage, error)) (SetupState, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return SetupState{}, err
	}
	defer tx.Rollback(ctx)
	checks := &SettingsStore{queries: storagegen.New(tx)}
	row, err := checks.queries.GetSetupStateForUpdate(ctx)
	if err != nil {
		return SetupState{}, err
	}
	state := SetupState{BootstrapRequired: row.BootstrapRequired, Completed: row.Completed, Steps: row.Steps}
	if !state.Completed {
		// Keep the checked configuration stable until the setup outcome is committed.
		if _, err := tx.Exec(ctx, `lock table app.download_clients, app.indexers, app.library_folders,
			app.metadata_providers, app.path_mappings in share mode`); err != nil {
			return SetupState{}, err
		}
	}
	completed, steps, err := update(checks, state)
	if err != nil {
		return SetupState{}, err
	}
	if steps != nil {
		row, err := checks.queries.SaveSetupAttempt(ctx, storagegen.SaveSetupAttemptParams{CheckedSteps: steps, Passed: completed})
		if err != nil {
			return SetupState{}, err
		}
		state.Completed, state.Steps = row.Completed, row.Steps
	}
	return state, tx.Commit(ctx)
}

func (s *SettingsStore) ResetSetupState(ctx context.Context) error {
	rows, err := storagegen.New(s.pool).ResetSetupState(ctx)
	if err == nil && rows == 0 {
		return ErrNotFound
	}
	return err
}

func (s *SettingsStore) BootstrapAdmin(ctx context.Context, username, password, sessionID string, expiresAt time.Time) error {
	state, err := s.GetSetupState(ctx)
	if err != nil {
		return err
	}
	if !state.BootstrapRequired {
		return ErrBootstrapClosed
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Serialize the empty-table check with every user write. The insert takes
	// a fresh snapshot after acquiring the lock, so it sees a prior winner.
	if _, err := tx.Exec(ctx, `lock table app.users in share row exclusive mode`); err != nil {
		return err
	}
	queries := storagegen.New(tx)
	userID := uuid.New()
	rows, err := queries.CreateBootstrapAdmin(ctx, storagegen.CreateBootstrapAdminParams{
		ID: userID, Username: username, PasswordHash: hash,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrBootstrapClosed
	}
	if err := queries.CreateSession(ctx, storagegen.CreateSessionParams{ID: sessionID, UserID: userID, ExpiresAt: expiresAt}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
