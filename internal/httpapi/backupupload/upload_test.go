package backupupload

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"media-manager/internal/backupdb"
	"media-manager/internal/backups"
)

type backupDeadlineRecorder struct {
	*httptest.ResponseRecorder
	deadlines []time.Time
}

func (w *backupDeadlineRecorder) SetReadDeadline(deadline time.Time) error {
	w.deadlines = append(w.deadlines, deadline)
	return nil
}

func TestBackupUploadBoundsAndDeadlines(t *testing.T) {
	for _, tt := range []struct {
		name   string
		fields []string
	}{
		{"missing passphrase", []string{"file", "abc"}},
		{"empty file", []string{"file", "", "passphrase", "abc"}},
		{"duplicate", []string{"file", "a", "file", "b", "passphrase", "abc"}},
		{"unknown", []string{"filename", "wrong"}},
		{"too long", []string{"passphrase", strings.Repeat("x", 257)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			for i := 0; i < len(tt.fields); i += 2 {
				if err := form.WriteField(tt.fields[i], tt.fields[i+1]); err != nil {
					t.Fatal(err)
				}
			}
			if err := form.Close(); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest("POST", "/", &body)
			req.Header.Set("Content-Type", form.FormDataContentType())
			w := &backupDeadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
			before := time.Now()
			if _, err := Read(w, req); !errors.Is(err, backups.ErrUpload) {
				t.Fatal(err)
			}
			if len(w.deadlines) != 2 || !w.deadlines[0].After(before) ||
				w.deadlines[0].After(time.Now().Add(10*time.Minute)) || !w.deadlines[1].IsZero() {
				t.Fatalf("missing or uncleared upload deadline: %v", w.deadlines)
			}
		})
	}
	req := httptest.NewRequest("POST", "/", nil)
	req.ContentLength = backups.MaxFileBytes + (1 << 20)
	if _, err := Read(httptest.NewRecorder(), req); !errors.Is(err, backupdb.ErrTooLarge) {
		t.Fatal(err)
	}
}
