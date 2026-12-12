package httpapi

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"media-manager/internal/backups"
	"media-manager/internal/storage"
)

func TestScenarioSCNSystem006AdminInspectsRuntimeSettings(t *testing.T) {
	client := newAcceptanceClient(t, "SCN-SYSTEM-006")

	var status SystemStatusResponse
	client.doJSON(t, http.MethodGet, "/system/status", nil, http.StatusOK, &status)
	if status.License != "AGPL-3.0-or-later" || status.DatabaseType == "" {
		t.Fatalf("system status = %#v", status)
	}

	var level SystemLogLevelResponse
	client.doJSON(t, http.MethodGet, "/system/log-level", nil, http.StatusOK, &level)
	client.doJSON(t, http.MethodPut, "/system/log-level", SystemLogLevelRequest{
		Level: level.Level,
	}, http.StatusOK, &level)

	logDir := filepath.Join(t.TempDir(), "logs")
	var fileSettings SystemLogFileSettings
	client.doJSON(t, http.MethodPut, "/system/log-file-settings", SystemLogFileSettingsRequest{
		Enabled:       false,
		Directory:     logDir,
		RetentionDays: 3,
	}, http.StatusOK, &fileSettings)
	if fileSettings.Directory != logDir || fileSettings.RetentionDays != 3 {
		t.Fatalf("file settings = %#v", fileSettings)
	}

	var files SystemLogFileListResponse
	client.doJSON(t, http.MethodGet, "/system/log-files", nil, http.StatusOK, &files)
	if files.Files == nil {
		t.Fatalf("log files should default to an empty list: %#v", files)
	}

	var events SystemEventListResponse
	client.doJSON(t, http.MethodGet, "/system/events?limit=2", nil, http.StatusOK, &events)
	if events.Events == nil {
		t.Fatalf("events should default to an empty list: %#v", events)
	}

	var eventSettings SystemEventSettings
	client.doJSON(t, http.MethodGet, "/system/event-settings", nil, http.StatusOK, &eventSettings)
	eventSettings.RetentionDays = 5
	client.doJSON(t, http.MethodPut, "/system/event-settings", SystemEventSettingsRequest{
		RetentionDays: eventSettings.RetentionDays,
	}, http.StatusOK, &eventSettings)
	if eventSettings.RetentionDays != 5 {
		t.Fatalf("event settings = %#v", eventSettings)
	}
	client.doJSON(t, http.MethodDelete, "/system/events", nil, http.StatusNoContent, nil)
}

func TestScenarioSCNSystem009HealthToolsAndLogFileEdges(t *testing.T) {
	client := newAcceptanceClient(t, "SCN-SYSTEM-009")

	healthResponse := httptest.NewRecorder()
	client.router.ServeHTTP(healthResponse, httptest.NewRequest(http.MethodGet, "/health", nil))
	if healthResponse.Code != http.StatusOK {
		t.Fatalf("health status = %d, body = %q", healthResponse.Code, healthResponse.Body.String())
	}
	var health HealthResponse
	if err := json.Unmarshal(healthResponse.Body.Bytes(), &health); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if health.Status != Ok || health.Time.IsZero() {
		t.Fatalf("health response = %#v", health)
	}

	var tools ToolStatusResponse
	client.doJSON(t, http.MethodGet, "/system/tools", nil, http.StatusOK, &tools)
	if len(tools.Tools) == 0 {
		t.Fatalf("expected tool status entries, got %#v", tools)
	}

	client.doJSON(t, http.MethodPut, "/system/log-level", SystemLogLevelRequest{
		Level: SystemLogLevel("scenario-invalid"),
	}, http.StatusBadRequest, nil)

	logDir := filepath.Join(t.TempDir(), "downloadable-logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(logDir, "app-scenario.log")
	if err := os.WriteFile(logPath, []byte("scenario log content"), 0o644); err != nil {
		t.Fatal(err)
	}
	client.doJSON(t, http.MethodPut, "/system/log-file-settings", SystemLogFileSettingsRequest{
		Enabled:       false,
		Directory:     logDir,
		RetentionDays: 7,
	}, http.StatusOK, nil)

	download := client.doRaw(t, http.MethodGet, "/system/log-files/app-scenario.log/download", true)
	if download.Code != http.StatusOK {
		t.Fatalf("download status = %d, body = %q", download.Code, download.Body.String())
	}
	if !strings.Contains(download.Header().Get("Content-Disposition"), `filename="app-scenario.log"`) {
		t.Fatalf("download disposition = %q", download.Header().Get("Content-Disposition"))
	}
	if download.Body.String() != "scenario log content" {
		t.Fatalf("download body = %q", download.Body.String())
	}

	missing := client.doRaw(t, http.MethodGet, "/system/log-files/missing.log/download", true)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing log status = %d, body = %q", missing.Code, missing.Body.String())
	}
}

func (c acceptanceClient) doRaw(t *testing.T, method string, path string, authenticated bool) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	if authenticated {
		request.AddCookie(c.cookie)
	}
	response := httptest.NewRecorder()
	c.router.ServeHTTP(response, request)
	return response
}

const backupPath = "/system/backups"

func createTestArchive(t *testing.T, router http.Handler, admin *http.Cookie, password string) (string, []byte) {
	t.Helper()
	if readBackupJSON[BackupJobResponse](t, setupTestRequest(router, "GET", backupPath, "", admin), 200).Job != nil {
		t.Fatal("fresh installation should have no active backup")
	}
	body := fmt.Sprintf(`{"passphrase":%q}`, password)
	job := readBackupJSON[BackupJob](t, setupTestRequest(router, "POST", backupPath, body, admin), 202)
	if job.Status != "running" {
		t.Fatal(job.Status)
	}
	path := backupPath + "/" + job.Id.String()
	deadline := time.Now().Add(20 * time.Second)
	for job.Status == "running" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		job = readBackupJSON[BackupJob](t, setupTestRequest(router, "GET", path, "", admin), 200)
	}
	if job.Status != "ready" || strings.Contains(job.Message, password) {
		t.Fatal("backup failed or exposed a password")
	}
	latest := readBackupJSON[BackupJobResponse](t, setupTestRequest(router, "GET", backupPath, "", admin), 200)
	if latest.Job == nil || latest.Job.Id != job.Id {
		t.Fatal("cannot resume after reload")
	}
	download := setupTestRequest(router, "GET", path+"/download", "", admin)
	assertSetupCode(t, download, 200)
	if !strings.HasSuffix(download.Header().Get("Content-Disposition"), `.mema"`) ||
		download.Header().Get("Cache-Control") != "no-store" || download.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatal("invalid download headers")
	}
	return path, download.Body.Bytes()
}

func TestAdminBackupAndFreshSetupRestore(t *testing.T) {
	store, pool := setupTestStore(t)
	createSetupTestAdmin(t, store)
	source := setupTestRouter(store, http.DefaultClient)
	admin := setupTestLogin(t, source, "admin", "admin-password")
	if _, err := pool.Exec(t.Context(), "update app.setup_state set completed=true"); err != nil {
		t.Fatal(err)
	}
	providerSecret := rand.Text()
	if _, err := pool.Exec(t.Context(), "update app.metadata_providers set api_key=$1 where type='tmdb'", providerSecret); err != nil {
		t.Fatal(err)
	}
	password := rand.Text()
	path, file := createTestArchive(t, source, admin, password)
	if bytes.Contains(file, []byte(providerSecret)) || bytes.Contains(file, []byte(password)) {
		t.Fatal("plaintext secret in backup")
	}
	upload := backups.Upload{File: file, Passphrase: password}
	occupied := readBackupJSON[BackupPreview](t, backupFileRequest(t, source, admin, "preview", upload), 200)
	if occupied.CanRestore || occupied.Users != 1 || !occupied.SetupComplete {
		t.Fatal(occupied)
	}
	upload.Digest, upload.Confirm = occupied.Digest, "RESTORE"
	assertSetupCode(t, backupFileRequest(t, source, admin, "restore", upload), 409)
	otherPassword := rand.Text()
	if _, err := store.CreateUser(t.Context(), storage.UserInput{Username: "another", Role: "admin", Password: &otherPassword}); err != nil {
		t.Fatal(err)
	}
	other := setupTestLogin(t, source, "another", otherPassword)
	for _, suffix := range []string{"", "/download"} {
		assertSetupCode(t, setupTestRequest(source, "GET", path+suffix, "", other), 404)
	}
	targetStore, targetPool := setupTestStore(t)
	target := setupTestRouter(targetStore, http.DefaultClient)
	bootstrap := setupTestRequest(target, "POST", "/setup/bootstrap", `{"username":"temporary","password":"bootstrap-password"}`, nil)
	assertSetupCode(t, bootstrap, 204)
	temp := bootstrap.Result().Cookies()[0]
	assertSetupCode(t, setupTestRequest(target, "GET", backupPath, "", temp), 409)
	assertSetupCode(t, backupFileRequest(t, target, temp, "restore", upload), 400)
	preview := backupFileRequest(t, target, temp, "preview", upload)
	info := readBackupJSON[BackupPreview](t, preview, 200)
	digest := sha256.Sum256(file)
	if !info.CanRestore || info.Version != 1 || info.Digest != hex.EncodeToString(digest[:]) || info.Providers < 1 ||
		bytes.Contains(preview.Body.Bytes(), []byte(providerSecret)) {
		t.Fatal("invalid preview")
	}
	wrong := upload
	wrong.Passphrase = rand.Text()
	assertSetupCode(t, backupFileRequest(t, target, temp, "restore", wrong), 400)
	wrong = upload
	wrong.Confirm = "no"
	assertSetupCode(t, backupFileRequest(t, target, temp, "restore", wrong), 400)
	if completed, err := targetStore.IsSetupCompleted(t.Context()); err != nil || completed {
		t.Fatal("changed setup on failure")
	}
	events, err := targetStore.ListSystemEvents(t.Context(), 50, nil)
	if err != nil || len(events) == 0 || events[0].Severity != "error" || events[0].Category != "backups" {
		t.Fatal("missing failure event", err)
	}
	if strings.Contains(fmt.Sprint(events), password) {
		t.Fatal("passphrase in system events")
	}
	restored := backupFileRequest(t, target, temp, "restore", upload)
	assertSetupCode(t, restored, 204)
	if !hasExpiredSessionCookie(restored.Result().Cookies()) {
		t.Fatal("missing expired cookie")
	}
	for _, cookie := range []*http.Cookie{admin, temp} {
		assertSetupCode(t, setupTestRequest(target, "GET", backupPath, "", cookie), 401)
	}
	setupTestLogin(t, target, "admin", "admin-password")
	var stored string
	if err := targetPool.QueryRow(t.Context(), "select api_key from app.metadata_providers where type='tmdb'").Scan(&stored); err != nil || stored != providerSecret {
		t.Fatal("provider secret did not survive restore")
	}
}

func TestBackupPermissionsAndInput(t *testing.T) {
	store, pool := setupTestStore(t)
	createSetupTestAdmin(t, store)
	password := rand.Text()
	if _, err := store.CreateUser(t.Context(), storage.UserInput{Username: "viewer", Role: "user", Password: &password}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "update app.setup_state set completed=true"); err != nil {
		t.Fatal(err)
	}
	router := setupTestRouter(store, http.DefaultClient)
	viewer := setupTestLogin(t, router, "viewer", password)
	admin := setupTestLogin(t, router, "admin", "admin-password")
	path := backupPath + "/" + uuid.NewString()
	for _, request := range []struct{ method, path string }{
		{"GET", backupPath}, {"GET", path}, {"GET", path + "/download"}, {"POST", backupPath},
		{"POST", backupPath + "/preview"}, {"POST", backupPath + "/restore"},
	} {
		assertSetupCode(t, setupTestRequest(router, request.method, request.path, "", nil), 401)
		assertSetupCode(t, setupTestRequest(router, request.method, request.path, "", viewer), 403)
	}
	for _, input := range []string{"", `{}`, `{"passphrase":"too-short"}`, "{"} {
		assertSetupCode(t, setupTestRequest(router, "POST", backupPath, input, admin), 400)
	}
	assertSetupCode(t, setupTestRequest(router, "POST", backupPath+"/preview", "{}", admin), 400)
	req := httptest.NewRequest("POST", "/api"+backupPath+"/restore", nil)
	req.AddCookie(admin)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	assertSetupCode(t, res, 403)
}
