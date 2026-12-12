package httpapi

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"media-manager/internal/backupdb"
	"media-manager/internal/backups"
	"media-manager/internal/httpapi/backupupload"
	"media-manager/internal/storage"
)

func (s *Server) ListSystemJobs(w http.ResponseWriter, r *http.Request, params ListSystemJobsParams) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	jobs, err := s.settings.ListSystemJobs(r.Context(), storage.SystemJobFilters{
		States: stringList(params.Status),
		Queue:  optionalStringParam(params.Queue),
		Kind:   optionalStringParam(params.Kind),
		Query:  optionalStringParam(params.Query),
		Limit:  optionalInt32(params.Limit),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "system_jobs_failed", "Could not list system jobs")
		return
	}
	response := SystemJobListResponse{Jobs: make([]SystemJob, 0, len(jobs))}
	for _, job := range jobs {
		response.Jobs = append(response.Jobs, systemJobResponse(job))
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) AbortSystemJob(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	if err := s.jobs.AbortJob(r.Context(), id); err != nil {
		writeError(w, http.StatusBadRequest, "system_job_abort_failed", "Could not abort system job")
		s.recordEvent(r.Context(), eventSeverityError, "jobs", "Job abort failed", map[string]any{"jobId": id, "error": err.Error()})
		return
	}
	job, err := s.settings.GetSystemJob(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "system_job_not_found", "Could not find system job")
			return
		}
		writeError(w, http.StatusInternalServerError, "system_job_load_failed", "Could not load system job")
		return
	}
	s.recordEvent(r.Context(), eventSeverityWarning, "jobs", "Job aborted", map[string]any{"jobId": id, "kind": job.Kind, "queue": job.Queue})
	s.events.Publish("system.job.updated", systemJobResponse(job))
	if execution, err := s.settings.UpsertSystemJobExecution(r.Context(), systemJobExecutionInputFromJob(job, "cancelled")); err == nil {
		_, _ = s.settings.CreateSystemJobExecutionLog(r.Context(), id, "warning", "Job aborted", map[string]any{"kind": job.Kind, "queue": job.Queue})
		s.events.Publish("system.job.execution.updated", systemJobExecutionResponse(execution))
	}
	writeJSON(w, http.StatusOK, systemJobResponse(job))
}

func systemJobResponse(job storage.SystemJob) SystemJob {
	return SystemJob{
		Id:          job.ID,
		Status:      job.State,
		Kind:        job.Kind,
		Queue:       job.Queue,
		Attempt:     job.Attempt,
		MaxAttempts: job.MaxAttempts,
		Priority:    job.Priority,
		Args:        job.Args,
		Metadata:    job.Metadata,
		Errors:      job.Errors,
		InfoMessage: job.InfoMessage,
		ScheduledAt: job.ScheduledAt,
		CreatedAt:   job.CreatedAt,
		AttemptedAt: job.AttemptedAt,
		FinalizedAt: job.FinalizedAt,
	}
}

func stringList(value *[]string) []string {
	values := []string{}
	if value == nil {
		return values
	}
	for _, item := range *value {
		item = strings.TrimSpace(item)
		if item != "" {
			values = append(values, item)
		}
	}
	return values
}

func optionalStringParam(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func optionalInt32(value *int32) int32 {
	if value == nil {
		return 0
	}
	return *value
}

func (s *Server) backupEvent(ctx context.Context, failed bool, message string) {
	severity := eventSeverityInfo
	if failed {
		severity = eventSeverityError
	}
	s.recordEvent(ctx, severity, "backups", message, nil)
}

func (s *Server) backupAdmin(w http.ResponseWriter, r *http.Request) (session, bool) {
	w.Header().Set("Cache-Control", "no-store")
	if http.NewCrossOriginProtection().Check(r) != nil {
		writeError(w, http.StatusForbidden, "forbidden", "Use the same application origin for backups.")
		return session{}, false
	}
	return s.requireAdmin(w, r)
}

func backupJobResponse(job backups.Job) BackupJob {
	return BackupJob{Id: job.ID, CreatedAt: job.CreatedAt, Status: BackupJobStatus(job.Status), Message: job.Message}
}

func (s *Server) CreateBackup(w http.ResponseWriter, r *http.Request) {
	admin, ok := s.backupAdmin(w, r)
	if !ok {
		return
	}
	if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
		writeError(w, 400, "invalid_backup_request", "Expected a JSON backup request.")
		return
	}
	var body CreateBackupRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Passphrase == nil {
		writeBackupError(w, backups.ErrPassphrase)
		return
	}
	job, err := s.backups.Start(admin.userID(), *body.Passphrase)
	if err != nil {
		writeBackupError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, backupJobResponse(job))
}

func (s *Server) LatestBackup(w http.ResponseWriter, r *http.Request) {
	admin, ok := s.backupAdmin(w, r)
	if !ok {
		return
	}
	response := BackupJobResponse{}
	if job, found := s.backups.Latest(admin.userID()); found {
		mapped := backupJobResponse(job)
		response.Job = &mapped
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) GetBackupJob(w http.ResponseWriter, r *http.Request, id ResourceId) {
	admin, ok := s.backupAdmin(w, r)
	if !ok {
		return
	}
	job, found := s.backups.Latest(admin.userID())
	if !found || job.ID != id {
		writeBackupError(w, backups.ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, backupJobResponse(job))
}

func (s *Server) DownloadBackup(w http.ResponseWriter, r *http.Request, id ResourceId) {
	admin, ok := s.backupAdmin(w, r)
	if !ok {
		return
	}
	file, err := s.backups.Download(admin.userID(), id)
	if err != nil {
		writeBackupError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="backup-%s.mema"`, id))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Length", fmt.Sprint(len(file)))
	_, _ = w.Write(file)
}

func (s *Server) PreviewBackup(w http.ResponseWriter, r *http.Request) {
	s.uploadBackup(w, r, false)
}

func (s *Server) RestoreBackup(w http.ResponseWriter, r *http.Request) {
	s.uploadBackup(w, r, true)
}

func (s *Server) uploadBackup(w http.ResponseWriter, r *http.Request, restore bool) {
	admin, ok := s.backupAdmin(w, r)
	if !ok {
		return
	}
	preview, err := s.backups.Import(r.Context(), admin.userID(), restore, func() (backups.Upload, error) {
		return backupupload.Read(w, r)
	})
	if err != nil {
		writeBackupError(w, err)
		return
	}
	if restore {
		http.SetCookie(w, s.expiredSessionCookie())
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, BackupPreview{
		Version: backups.Version, CreatedAt: preview.CreatedAt, Digest: preview.Digest,
		Users: preview.Users, MediaItems: preview.MediaItems, LibraryFolders: preview.LibraryFolders,
		Profiles: preview.Profiles, Providers: preview.Providers, SetupComplete: preview.SetupComplete,
		CanRestore: preview.CanRestore,
	})
}

// Never surface driver errors. Even a failed COPY can include complete credential rows.
func writeBackupError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, backupdb.ErrNotEmpty):
		writeError(w, 409, "restore_not_empty", "Restore requires a fresh installation with only a temporary administrator.")
	case errors.Is(err, backupdb.ErrTooLarge):
		writeError(w, 413, "backup_too_large", "Maximum backup size is 128 MiB compressed and 256 MiB expanded.")
	case errors.Is(err, backupdb.ErrIncompatible):
		writeError(w, 400, "backup_incompatible", "Backup data is invalid or incompatible with this installation.")
	case err == backups.ErrNotFound:
		writeError(w, 404, "backup_not_found", err.Error())
	case err == backups.ErrBusy || err == backups.ErrNotReady:
		writeError(w, 409, "backup_unavailable", err.Error())
	case err == backups.ErrUpload || err == backups.ErrPassphrase || err == backups.ErrFormat ||
		err == backups.ErrInvalid || err == backups.ErrConfirm:
		writeError(w, 400, "invalid_backup", err.Error())
	default:
		writeError(w, 500, "backup_failed", "Backup operation failed. Check database connectivity and try again.")
	}
}
