package backups

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"media-manager/internal/backupdb"
)

type fakeDatabase struct {
	Database
	capture func() ([]byte, error)
}

func (d fakeDatabase) Capture(context.Context) ([]byte, backupdb.Summary, error) {
	data, err := d.capture()
	return data, backupdb.Summary{}, err
}

func awaitJob(t *testing.T, m *Manager, owner uuid.UUID) Job {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		j, ok := m.Latest(owner)
		if ok && j.Status != "running" {
			return j
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("backup worker timed out")
	return Job{}
}

func TestJobOwnershipExclusionAndExpiry(t *testing.T) {
	release := make(chan struct{})
	done := make(chan bool, 1)
	db := fakeDatabase{capture: func() ([]byte, error) { <-release; return []byte("archive data"), nil }}
	m := New(db, func(_ context.Context, failed bool, _ string) { done <- failed })
	owner, other := uuid.New(), uuid.New()
	if _, err := m.Start(owner, ""); err != ErrPassphrase {
		t.Fatal(err)
	}
	job, err := m.Start(owner, rand.Text())
	if err != nil || job.Status != "running" {
		t.Fatal(job, err)
	}
	if _, err := m.Start(other, rand.Text()); err != ErrBusy {
		t.Fatal(err)
	}
	if _, err := m.Import(t.Context(), owner, false, nil); err != ErrBusy {
		t.Fatal(err)
	}
	if _, err := m.Download(owner, job.ID); err != ErrNotReady {
		t.Fatal(err)
	}
	close(release)
	if final := awaitJob(t, m, owner); final.ID != job.ID || final.Status != "ready" || <-done {
		t.Fatal(final)
	}
	if _, ok := m.Latest(other); ok {
		t.Fatal("another admin saw the archive")
	}
	if _, err := m.Download(other, job.ID); err != ErrNotFound {
		t.Fatal(err)
	}
	m.expire(owner, uuid.New())
	if file, err := m.Download(owner, job.ID); err != nil || len(file) == 0 {
		t.Fatal(err)
	}
	m.expire(owner, job.ID)
	if _, ok := m.Latest(owner); ok {
		t.Fatal("expired job still visible")
	}
	if _, err := m.Download(owner, job.ID); err != ErrNotFound {
		t.Fatal(err)
	}
}

func TestFailureIsSanitizedAndRetryable(t *testing.T) {
	secret := rand.Text()
	events := make(chan string, 3)
	db := fakeDatabase{capture: func() ([]byte, error) { return nil, errors.New(secret) }}
	m := New(db, func(_ context.Context, failed bool, msg string) {
		if !failed {
			t.Error("expected failure event")
		}
		events <- msg
	})
	owner := uuid.New()
	for i := 0; i < maxJobs; i++ {
		if i > 0 {
			owner = uuid.New()
		}
		if _, err := m.Start(owner, secret); err != nil {
			t.Fatal(err)
		}
		job := awaitJob(t, m, owner)
		if job.Status != "failed" || strings.Contains(job.Message, secret) || <-events != job.Message {
			t.Fatal("unsafe job status")
		}
		if _, err := m.Download(owner, job.ID); err != ErrNotReady {
			t.Fatal(err)
		}
	}
	if _, err := m.Start(uuid.New(), secret); err != ErrBusy {
		t.Fatal(err)
	}
	m.db = fakeDatabase{capture: func() ([]byte, error) { return nil, backupdb.ErrTooLarge }}
	if _, err := m.Start(owner, secret); err != nil {
		t.Fatal(err)
	}
	job := awaitJob(t, m, owner)
	if !strings.Contains(job.Message, "size limit") {
		t.Fatalf("unexpected failure %v", job)
	}
}
