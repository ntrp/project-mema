package backups

import (
	"context"
	"crypto/rand"
	"testing"
	"time"

	"github.com/google/uuid"

	"media-manager/internal/backupdb"
)

type restoreDatabase struct {
	Database
	occupied bool
	restored int
}

func (d *restoreDatabase) Inspect(context.Context, []byte) (backupdb.Summary, error) {
	return backupdb.Summary{Users: 2}, nil
}

func (d *restoreDatabase) CanRestore(context.Context) (bool, error) {
	return !d.occupied, nil
}

func (d *restoreDatabase) Restore(context.Context, []byte) error {
	if d.occupied {
		return backupdb.ErrNotEmpty
	}
	d.restored++
	return nil
}

func TestPreviewApprovalIsBoundToAdminFileAndTime(t *testing.T) {
	db := &restoreDatabase{}
	var failures, successes int
	m := New(db, func(_ context.Context, failed bool, _ string) {
		if failed {
			failures++
		} else {
			successes++
		}
	})
	owner := uuid.New()
	password := rand.Text()
	file, err := seal([]byte("snapshot"), password, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	upload := Upload{Passphrase: password, File: file}
	read := func() (Upload, error) { return upload, nil }
	preview, err := m.Import(t.Context(), owner, false, read)
	if err != nil || !preview.CanRestore || preview.Users != 2 {
		t.Fatal(preview, err)
	}
	upload.Confirm, upload.Digest = "RESTORE", preview.Digest
	restore := func(actor uuid.UUID, want error) {
		t.Helper()
		if _, err := m.Import(t.Context(), actor, true, read); err != want {
			t.Fatalf("restore error = %v, want %v", err, want)
		}
	}
	restore(uuid.New(), ErrConfirm)
	upload.File = file[:len(file)-1]
	restore(owner, ErrConfirm)
	upload.File = file
	m.pending.expires = time.Now().Add(-time.Second)
	restore(owner, ErrConfirm)
	if _, err = m.Import(t.Context(), owner, false, read); err != nil {
		t.Fatal(err)
	}
	db.occupied = true
	restore(owner, backupdb.ErrNotEmpty)
	db.occupied = false
	restore(owner, nil)
	restore(owner, ErrConfirm)
	if failures != 5 || successes != 1 || db.restored != 1 {
		t.Fatalf("failures=%d successes=%d restores=%d", failures, successes, db.restored)
	}
}
