package backupupload

import (
	"errors"
	"io"
	"net/http"
	"time"

	"media-manager/internal/backupdb"
	"media-manager/internal/backups"
)

// Read streams parts explicitly so passwords and plaintext never enter multipart
// temporary files. File names and content types are not trusted as format hints.
func Read(w http.ResponseWriter, r *http.Request) (backups.Upload, error) {
	const limit = backups.MaxFileBytes + (64 << 10)
	if r.ContentLength > limit {
		return backups.Upload{}, backupdb.ErrTooLarge
	}
	// One import owns the backup worker. Bound the time spent waiting for a
	// stalled client, then release the deadline before database validation.
	controller := http.NewResponseController(w)
	if controller.SetReadDeadline(time.Now().Add(10*time.Minute)) == nil {
		defer controller.SetReadDeadline(time.Time{})
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	reader, err := r.MultipartReader()
	if err != nil {
		return backups.Upload{}, backups.ErrUpload
	}
	var input backups.Upload
	seen := map[string]bool{}
	for {
		part, err := reader.NextRawPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return backups.Upload{}, uploadReadError(err)
		}
		key := part.FormName()
		if seen[key] {
			return backups.Upload{}, backups.ErrUpload
		}
		seen[key] = true
		size := int64(256)
		switch key {
		case "file":
			size = backups.MaxFileBytes
		case "passphrase", "confirm", "digest":
		default:
			return backups.Upload{}, backups.ErrUpload
		}
		value, err := io.ReadAll(io.LimitReader(part, size+1))
		if err != nil {
			return backups.Upload{}, uploadReadError(err)
		}
		if int64(len(value)) > size {
			if key == "file" {
				return backups.Upload{}, backupdb.ErrTooLarge
			}
			return backups.Upload{}, backups.ErrUpload
		}
		switch key {
		case "file":
			input.File = value
		case "passphrase":
			input.Passphrase = string(value)
			clear(value)
		case "confirm":
			input.Confirm = string(value)
		case "digest":
			input.Digest = string(value)
		}
	}
	if len(input.File) == 0 || !seen["passphrase"] {
		return backups.Upload{}, backups.ErrUpload
	}
	return input, nil
}

func uploadReadError(err error) error {
	var size *http.MaxBytesError
	if errors.As(err, &size) {
		return backupdb.ErrTooLarge
	}
	return backups.ErrUpload
}
