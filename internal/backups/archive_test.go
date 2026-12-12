package backups

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"errors"
	"strings"
	"testing"
	"time"

	"media-manager/internal/backupdb"
)

func TestArchiveAuthenticatesHeaderAndContents(t *testing.T) {
	password := rand.Text()
	data := []byte("private-token-" + rand.Text())
	now := time.Now().UTC().Truncate(time.Second)
	file, err := seal(data, password, now)
	if err != nil {
		t.Fatal(err)
	}
	other, err := seal(data, password, now)
	if err != nil || bytes.Equal(file, other) || bytes.Contains(file, data) || bytes.Contains(file, []byte(password)) {
		t.Fatal("files must be independently encrypted without plaintext credentials")
	}
	got, created, err := openArchive(file, password)
	if err != nil || !bytes.Equal(got, data) || !now.Equal(created) {
		t.Fatalf("round trip failed: %v", err)
	}
	for name, offset := range map[string]int{"magic": 0, "version": len(magic), "created": len(magic) + 1, "salt": headerSize - 1, "nonce": headerSize, "ciphertext": len(file) - 1} {
		t.Run(name, func(t *testing.T) {
			modified := bytes.Clone(file)
			modified[offset] ^= 1
			if raw, _, err := openArchive(modified, password); err == nil || raw != nil {
				t.Fatal("modified file accepted")
			}
		})
	}
	if _, _, err := openArchive(file, rand.Text()); err != ErrInvalid {
		t.Fatalf("wrong password: %v", err)
	}
	if _, _, err := openArchive(file[:3], password); err != ErrFormat {
		t.Fatalf("short file: %v", err)
	}
	if _, _, err := openArchive(file[:headerSize], password); err != ErrInvalid {
		t.Fatalf("missing ciphertext: %v", err)
	}
}

func TestExpansionLimitAndCompressionErrors(t *testing.T) {
	var compressed bytes.Buffer
	w := gzip.NewWriter(&compressed)
	if _, err := w.Write(bytes.Repeat([]byte{1}, 1024)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := decompress(compressed.Bytes(), 1023); !errors.Is(err, backupdb.ErrTooLarge) {
		t.Fatal(err)
	}
	if _, err := decompress(compressed.Bytes(), 1024); err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{nil, compressed.Bytes()[:compressed.Len()-1]} {
		if _, err := decompress(data, 1024); err != ErrInvalid {
			t.Fatal(err)
		}
	}
}

func TestPassphraseUsesCharactersAndBytes(t *testing.T) {
	for _, password := range []string{"", strings.Repeat("ü", 11), strings.Repeat("ü", 129), rand.Text() + "\xff"} {
		if validatePassphrase(password) != ErrPassphrase {
			t.Fatal("invalid passphrase accepted")
		}
	}
	for _, count := range []int{12, 128} {
		if err := validatePassphrase(strings.Repeat("ü", count)); err != nil {
			t.Fatal(err)
		}
	}
}
