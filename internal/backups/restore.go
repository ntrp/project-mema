package backups

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"

	"media-manager/internal/backupdb"
)

var (
	ErrConfirm = errors.New("preview this backup first, then type RESTORE to confirm")
	ErrUpload  = errors.New("choose one backup file and supply its passphrase")
)

type Upload struct {
	File       []byte
	Passphrase string
	Digest     string
	Confirm    string
}

type Preview struct {
	backupdb.Summary
	CreatedAt  time.Time
	Digest     string
	CanRestore bool
}

type approval struct {
	owner   uuid.UUID
	digest  string
	expires time.Time
}

// Import acquires the operation slot before reading a potentially large upload.
// Only the verified digest survives a preview. Restore reauthenticates the
// uploaded bytes and the database rechecks emptiness inside its transaction.
func (m *Manager) Import(ctx context.Context, owner uuid.UUID, restore bool, read func() (Upload, error)) (preview Preview, err error) {
	if !m.active.TryLock() {
		return Preview{}, ErrBusy
	}
	defer m.active.Unlock()
	defer func() {
		switch {
		case err != nil && restore:
			m.report(true, "Backup restore failed. Check the file, passphrase and target, then retry.")
		case err != nil:
			m.report(true, "Backup preview failed. Verify the file and passphrase before retrying.")
		case restore:
			m.pending = approval{}
			m.report(false, "Backup restored. Sign in with a restored account.")
		}
	}()
	input, err := read()
	if err != nil {
		return Preview{}, err
	}
	if err := validatePassphrase(input.Passphrase); err != nil {
		return Preview{}, err
	}
	hash := sha256.Sum256(input.File)
	digest := hex.EncodeToString(hash[:])
	if restore && (input.Confirm != "RESTORE" || input.Digest != digest || m.pending.owner != owner ||
		m.pending.digest != digest || !time.Now().Before(m.pending.expires)) {
		return Preview{}, ErrConfirm
	}
	data, created, err := openArchive(input.File, input.Passphrase)
	if err != nil {
		return Preview{}, err
	}
	defer clear(data)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if restore {
		return Preview{}, m.db.Restore(ctx, data)
	}
	summary, err := m.db.Inspect(ctx, data)
	if err != nil {
		return Preview{}, err
	}
	allowed, err := m.db.CanRestore(ctx)
	if err != nil {
		return Preview{}, err
	}
	m.pending = approval{owner: owner, digest: digest, expires: time.Now().Add(Lifetime)}
	return Preview{Summary: summary, CreatedAt: created, Digest: digest, CanRestore: allowed}, nil
}
