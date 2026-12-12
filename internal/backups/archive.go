package backups

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"time"
	"unicode/utf8"

	"media-manager/internal/backupdb"
)

const (
	Version      = 1
	MaxFileBytes = 128 << 20
	magic        = "MEMA\x00"
	saltBytes    = 16
	headerSize   = len(magic) + 1 + 8 + saltBytes
)

var (
	ErrPassphrase = errors.New("use at least 12 characters and at most 256 UTF-8 bytes for the backup passphrase")
	ErrInvalid    = errors.New("cannot open backup: check the passphrase and file integrity")
	ErrFormat     = errors.New("choose a compatible .mema backup (format version 1)")
)

func validatePassphrase(password string) error {
	if len(password) > 256 || !utf8.ValidString(password) || utf8.RuneCountInString(password) < 12 {
		return ErrPassphrase
	}
	return nil
}

// V1 authenticates the complete header, including the version, UTC timestamp
// and per-archive salt. Go's AEAD prepends a fresh random nonce to the payload.
func archiveCipher(password string, header []byte) (cipher.AEAD, error) {
	key, err := pbkdf2.Key(sha256.New, password, header[headerSize-saltBytes:], 600_000, 32)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func seal(data []byte, password string, created time.Time) ([]byte, error) {
	header := make([]byte, headerSize)
	copy(header, magic)
	header[len(magic)] = Version
	binary.BigEndian.PutUint64(header[len(magic)+1:], uint64(created.Unix()))
	rand.Read(header[headerSize-saltBytes:])
	aead, err := archiveCipher(password, header)
	if err != nil {
		return nil, err
	}
	var compressed bytes.Buffer
	defer func() { clear(compressed.Bytes()) }()
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	if headerSize+compressed.Len()+aead.Overhead() > MaxFileBytes {
		return nil, backupdb.ErrTooLarge
	}
	return aead.Seal(header, nil, compressed.Bytes(), header), nil
}

func openArchive(file []byte, password string) ([]byte, time.Time, error) {
	if len(file) > MaxFileBytes {
		return nil, time.Time{}, backupdb.ErrTooLarge
	}
	if len(file) < headerSize || string(file[:len(magic)]) != magic || file[len(magic)] != Version {
		return nil, time.Time{}, ErrFormat
	}
	header := file[:headerSize]
	aead, err := archiveCipher(password, header)
	if err != nil {
		return nil, time.Time{}, err
	}
	compressed, err := aead.Open(nil, nil, file[headerSize:], header)
	if err != nil {
		return nil, time.Time{}, ErrInvalid
	}
	defer clear(compressed)
	data, err := decompress(compressed, backupdb.MaxBytes)
	if err != nil {
		return nil, time.Time{}, err
	}
	created := time.Unix(int64(binary.BigEndian.Uint64(header[len(magic)+1:])), 0).UTC()
	if created.Year() < 1 || created.Year() > 9999 {
		clear(data)
		return nil, time.Time{}, ErrFormat
	}
	return data, created, nil
}

func decompress(compressed []byte, limit int64) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, ErrInvalid
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		clear(data)
		return nil, ErrInvalid
	}
	if int64(len(data)) > limit {
		clear(data)
		return nil, backupdb.ErrTooLarge
	}
	return data, nil
}
