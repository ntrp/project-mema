package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"media-manager/internal/backups"
)

func requestSetupStep(router http.Handler, cookie *http.Cookie, id string, skip bool) *httptest.ResponseRecorder {
	return setupTestRequest(router, "POST", "/setup/step", fmt.Sprintf(`{"id":%q,"skip":%t}`, id, skip), cookie)
}

func assertSetupIDs(t *testing.T, status SetupStatus, want ...string) {
	t.Helper()
	var ids []string
	for _, step := range status.Steps {
		ids = append(ids, step.Id)
	}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("setup IDs = %v; want %v", ids, want)
	}
}

func assertSetupOutcome(t *testing.T, status SetupStatus, id string, ok, skipped bool) {
	t.Helper()
	for _, step := range status.Steps {
		if step.Id == id && step.Ok == ok && step.Skipped != nil && *step.Skipped == skipped {
			return
		}
	}
	t.Fatalf("expected step %q with ok=%t skipped=%t, got %+v", id, ok, skipped, status)
}

func readBackupJSON[T any](t *testing.T, res *httptest.ResponseRecorder, status int) T {
	t.Helper()
	assertSetupCode(t, res, status)
	if res.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("response may be cached")
	}
	var value T
	if err := json.Unmarshal(res.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func backupFileRequest(t *testing.T, router http.Handler, cookie *http.Cookie, action string, upload backups.Upload) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for k, v := range map[string]string{"passphrase": upload.Passphrase, "digest": upload.Digest, "confirm": upload.Confirm} {
		if v != "" {
			if err := form.WriteField(k, v); err != nil {
				t.Fatal(err)
			}
		}
	}
	file, err := form.CreateFormFile("file", "sample.mema")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(upload.File); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("POST", "/api"+backupPath+"/"+action, &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	if cookie != nil {
		request.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, request)
	return res
}
