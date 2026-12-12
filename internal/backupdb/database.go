// Package backupdb snapshots the durable application schema. The caller must
// encrypt and authenticate the result before storage or transport.
package backupdb

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const MaxBytes = 256 << 20

var (
	ErrIncompatible = errors.New("incompatible application backup")
	ErrNotEmpty     = errors.New("restore requires a fresh installation")
	ErrTooLarge     = errors.New("application backup exceeds the size limit")
)

type Summary struct {
	Users, MediaItems, LibraryFolders, Providers, Profiles int
	SetupComplete                                          bool
}

type Database struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Database { return &Database{pool: pool} }

func (d *Database) Capture(ctx context.Context) ([]byte, Summary, error) {
	var data []byte
	var summary Summary
	err := pgx.BeginTxFunc(ctx, d.pool, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		layout, err := loadLayout(ctx, tx)
		if err != nil {
			return err
		}
		summary, err = readSummary(ctx, tx, "app")
		if err != nil {
			return err
		}
		data, err = captureTables(ctx, tx, layout)
		return err
	})
	if err != nil {
		return nil, Summary{}, err
	}
	return data, summary, nil
}

func (d *Database) Inspect(ctx context.Context, data []byte) (Summary, error) {
	return d.process(ctx, data, false)
}

func (d *Database) Restore(ctx context.Context, data []byte) error {
	_, err := d.process(ctx, data, true)
	return err
}

// Both paths validate in session-local temporary tables. Restore additionally
// locks the target, rechecks eligibility and commits all changes together.
func (d *Database) process(ctx context.Context, data []byte, apply bool) (Summary, error) {
	if len(data) > MaxBytes {
		return Summary{}, ErrTooLarge
	}
	var summary Summary
	err := pgx.BeginTxFunc(ctx, d.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		layout, err := loadLayout(ctx, tx)
		if err != nil {
			return err
		}
		if err := stageTables(ctx, tx, layout, data); err != nil {
			return err
		}
		summary, err = readSummary(ctx, tx, "pg_temp")
		if err != nil || !apply {
			return err
		}
		return applyTables(ctx, tx, layout)
	})
	if err != nil {
		return Summary{}, err
	}
	return summary, nil
}

func readSummary(ctx context.Context, tx pgx.Tx, schema string) (Summary, error) {
	const selectSummary = `SELECT
		(SELECT count(*) FROM users),
		(SELECT count(*) FROM media_items),
		(SELECT count(*) FROM library_folders),
		(SELECT count(*) FROM metadata_providers) + (SELECT count(*) FROM subtitle_providers),
		(SELECT count(*) FROM media_profiles),
		EXISTS (SELECT 1 FROM users WHERE role='admin' AND username <> '' AND password_hash <> ''),
		completed
		FROM setup_state WHERE singleton`
	if _, err := tx.Exec(ctx, "SET LOCAL search_path TO "+pgx.Identifier{schema}.Sanitize()+", pg_catalog"); err != nil {
		return Summary{}, err
	}
	var summary Summary
	var hasAdmin bool
	err := tx.QueryRow(ctx, selectSummary).Scan(&summary.Users, &summary.MediaItems, &summary.LibraryFolders,
		&summary.Providers, &summary.Profiles, &hasAdmin, &summary.SetupComplete)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !hasAdmin) {
		return Summary{}, ErrIncompatible
	}
	return summary, err
}
