package backupdb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Format 1: magic, SHA-256 layout fingerprint, then one frame per table
// (big-endian byte length, row count, PostgreSQL COPY text). All identifiers
// come from the trusted schema. No executable dump or archive paths are read.
const magic = "MemaDB\x01"
const frameSize = 8

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(data []byte) (int, error) {
	if len(data) > b.limit-b.buf.Len() {
		return 0, ErrTooLarge
	}
	return b.buf.Write(data)
}

func captureTables(ctx context.Context, tx pgx.Tx, schema layout) ([]byte, error) {
	out := &limitedBuffer{limit: MaxBytes}
	out.buf.WriteString(magic)
	out.buf.Write(schema.fingerprint)
	for _, t := range schema.tables {
		pos := out.buf.Len()
		if _, err := out.Write(make([]byte, frameSize)); err != nil {
			return nil, err
		}
		tag, err := tx.Conn().PgConn().CopyTo(ctx, out, "COPY "+t.source()+" TO STDOUT")
		if err != nil {
			return nil, err
		}
		frame := out.buf.Bytes()[pos:]
		binary.BigEndian.PutUint32(frame, uint32(len(frame)-frameSize))
		binary.BigEndian.PutUint32(frame[4:], uint32(tag.RowsAffected()))
	}
	return out.buf.Bytes(), nil
}

// Validate every frame before staging any rows. COPY text escapes field newlines.
func frames(schema layout, data []byte) ([][]byte, error) {
	header := append([]byte(magic), schema.fingerprint...)
	if !bytes.HasPrefix(data, header) {
		return nil, ErrIncompatible
	}
	data = data[len(header):]
	result := make([][]byte, len(schema.tables))
	for i := range result {
		if len(data) < frameSize {
			return nil, ErrIncompatible
		}
		n := int(binary.BigEndian.Uint32(data))
		count := int(binary.BigEndian.Uint32(data[4:]))
		data = data[frameSize:]
		if n < 0 || n > len(data) || (n > 0 && data[n-1] != '\n') || bytes.Count(data[:n], []byte{'\n'}) != count {
			return nil, ErrIncompatible
		}
		result[i], data = data[:n], data[n:]
	}
	if len(data) != 0 {
		return nil, ErrIncompatible
	}
	return result, nil
}

func stageTables(ctx context.Context, tx pgx.Tx, schema layout, data []byte) error {
	parts, err := frames(schema, data)
	if err != nil {
		return err
	}
	for i, t := range schema.tables {
		sql := "CREATE TEMP TABLE " + t.staged() + " (LIKE " + t.source() +
			" INCLUDING CONSTRAINTS INCLUDING INDEXES"
		// LIKE excludes foreign keys. Rebuild them against the staged tables
		// so an orphaned row cannot produce a successful preview.
		for _, key := range t.foreignKeys {
			sql += ", " + key
		}
		if _, err := tx.Exec(ctx, sql+") ON COMMIT DROP"); err != nil {
			return err
		}
		if len(parts[i]) == 0 {
			continue
		}
		tag, err := tx.Conn().PgConn().CopyFrom(ctx, bytes.NewReader(parts[i]), "COPY "+t.staged()+" FROM STDIN")
		if err != nil {
			return dataError(err)
		}
		if tag.RowsAffected() != int64(bytes.Count(parts[i], []byte{'\n'})) {
			return ErrIncompatible
		}
	}
	return nil
}

// PostgreSQL input and constraint errors can contain complete credential rows.
func dataError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return ErrIncompatible
	}
	return err
}
