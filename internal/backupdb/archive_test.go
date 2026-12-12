package backupdb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

// Expose the expected and measured defaults only to the storage integration tests.
const ExpectedDefaults = freshDefaults

var SeedDigestSQL = seedDigestSQL

func TestBoundedArchiveWritesAndFrameValidation(t *testing.T) {
	out := &limitedBuffer{limit: 5}
	if n, err := out.Write([]byte("abcd")); err != nil || n != 4 {
		t.Fatalf("write: %d %v", n, err)
	}
	if n, err := out.Write([]byte("ef")); !errors.Is(err, ErrTooLarge) || n != 0 || out.buf.String() != "abcd" {
		t.Fatalf("overflow wrote partial data: n=%d err=%v buf=%q", n, err, out.buf.String())
	}

	schema := layout{tables: []table{{name: "users"}}, fingerprint: []byte("fingerprint")}
	frame := func(length, count uint32, content string) []byte {
		data := append([]byte(magic), schema.fingerprint...)
		data = binary.BigEndian.AppendUint32(data, length)
		data = binary.BigEndian.AppendUint32(data, count)
		return append(data, content...)
	}
	for i, data := range [][]byte{
		nil, frame(0, 0, "")[:len(magic)+len(schema.fingerprint)],
		frame(0, 0, "x"), frame(1, 0, "x"), frame(1, 2, "\n"),
		frame(1<<32-1, 0, "x"), frame(2, 1, "\n"), frame(3, 0, "ok\n"),
	} {
		if _, err := frames(schema, data); !errors.Is(err, ErrIncompatible) {
			t.Fatalf("malformed frame %d was accepted: %v", i, err)
		}
	}
	valid := frame(4, 2, "a\nb\n")
	rows, err := frames(schema, valid)
	if err != nil || len(rows) != 1 || !bytes.Equal(rows[0], []byte("a\nb\n")) {
		t.Fatalf("read: %q, err=%v", rows, err)
	}
}

func TestTablesRequireRestorableDependencies(t *testing.T) {
	child := table{name: "child", deps: []string{"parent"}}
	root := table{name: "root"}
	parent := table{name: "parent", deps: []string{"root"}}
	order, err := dependencyOrder([]table{child, parent, root})
	if err != nil || len(order) != 3 || order[0].name != "root" || order[1].name != "parent" || order[2].name != "child" {
		t.Fatalf("restore order=%v err=%v", order, err)
	}
	for _, rows := range [][]table{
		{child},
		{child, {name: "parent", deps: []string{"child"}}},
	} {
		if _, err := dependencyOrder(rows); !errors.Is(err, ErrIncompatible) {
			t.Fatalf("unresolvable graph accepted: %v", err)
		}
	}
}
