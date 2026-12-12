package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"media-manager/internal/backupdb"
	storagegen "media-manager/internal/storage/generated"
)

var (
	ErrDuplicateUser = errors.New("user already exists")
	ErrLastAdmin     = errors.New("at least one admin user is required")
	ErrInvalidInput  = errors.New("invalid input")
	ErrNotFound      = errors.New("resource not found")
	ErrRequestClosed = errors.New("media request is not pending")
)

type SettingsStore struct {
	pool    *pgxpool.Pool
	queries *storagegen.Queries
}

func NewSettingsStore(pool *pgxpool.Pool) *SettingsStore {
	return &SettingsStore{pool: pool, queries: storagegen.New(pool)}
}

func (s *SettingsStore) PingDatabase(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *SettingsStore) BackupDatabase() *backupdb.Database {
	return backupdb.New(s.pool)
}
