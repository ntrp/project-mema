package backups

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"

	"media-manager/internal/backupdb"
)

const (
	Lifetime = 15 * time.Minute
	timeout  = 10 * time.Minute
	// Bound retained ciphertext even on installations with many admins.
	maxJobs = 2
)

var (
	ErrBusy     = errors.New("another backup operation is active or both download slots are in use")
	ErrNotFound = errors.New("backup unavailable or expired, create a new backup")
	ErrNotReady = errors.New("backup is not ready to download")
)

type Database interface {
	Capture(context.Context) ([]byte, backupdb.Summary, error)
	Inspect(context.Context, []byte) (backupdb.Summary, error)
	CanRestore(context.Context) (bool, error)
	Restore(context.Context, []byte) error
}

type Job struct {
	ID        uuid.UUID
	CreatedAt time.Time
	Status    string
	Message   string
}

type download struct {
	job  Job
	file []byte
}

// Passwords must never become durable queue arguments. A single worker owns
// snapshot and restore operations, and only encrypted downloads survive a job.
type Manager struct {
	db      Database
	notify  func(context.Context, bool, string)
	active  sync.Mutex
	pending approval
	mu      sync.Mutex
	jobs    map[uuid.UUID]download
}

func New(db Database, notify func(context.Context, bool, string)) *Manager {
	return &Manager{db: db, notify: notify, jobs: make(map[uuid.UUID]download)}
}

func (m *Manager) Start(owner uuid.UUID, password string) (Job, error) {
	if err := validatePassphrase(password); err != nil {
		return Job{}, err
	}
	if !m.active.TryLock() {
		return Job{}, ErrBusy
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.jobs[owner]; !ok && len(m.jobs) >= maxJobs {
		m.active.Unlock()
		return Job{}, ErrBusy
	}
	job := Job{ID: uuid.New(), CreatedAt: time.Now().UTC().Truncate(time.Second),
		Status: "running", Message: "Creating encrypted backup…"}
	m.jobs[owner] = download{job: job}
	go m.run(owner, job, password)
	return job, nil
}

func (m *Manager) run(owner uuid.UUID, job Job, password string) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	file, err := m.export(ctx, job.CreatedAt, password)
	job.Status, job.Message = "ready", "Encrypted backup ready to download for 15 minutes."
	if err != nil {
		job.Status, job.Message = "failed", "Backup failed. Check database connectivity and try again."
		if errors.Is(err, backupdb.ErrTooLarge) {
			job.Message = "Backup exceeds the in-app size limit. Use the command-line recovery tools."
		}
	}
	m.report(err != nil, job.Message)
	m.mu.Lock()
	m.jobs[owner] = download{job: job, file: file}
	time.AfterFunc(Lifetime, func() { m.expire(owner, job.ID) })
	// A client that sees a terminal status can immediately retry or preview.
	m.active.Unlock()
	m.mu.Unlock()
}

func (m *Manager) export(ctx context.Context, created time.Time, password string) ([]byte, error) {
	data, _, err := m.db.Capture(ctx)
	if err != nil {
		return nil, err
	}
	defer clear(data)
	return seal(data, password, created)
}

func (m *Manager) report(failed bool, message string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	m.notify(ctx, failed, message)
}

func (m *Manager) expire(owner, id uuid.UUID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.jobs[owner].job.ID == id {
		delete(m.jobs, owner)
	}
}

func (m *Manager) Latest(owner uuid.UUID) (Job, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.jobs[owner]
	return d.job, ok
}

func (m *Manager) Download(owner, id uuid.UUID) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.jobs[owner]
	if !ok || d.job.ID != id {
		return nil, ErrNotFound
	}
	if d.job.Status != "ready" {
		return nil, ErrNotReady
	}
	return d.file, nil
}
