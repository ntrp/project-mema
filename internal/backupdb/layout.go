package backupdb

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
)

type table struct {
	name        string
	deps        []string
	foreignKeys []string
}

type layout struct {
	tables      []table
	fingerprint []byte
}

// Copy only regular tables in the local app schema. External configuration,
// binary media and the public River schema are deliberately outside this set.
// Never build identifiers, SQL or a dependency order from an uploaded archive.
const layoutSQL = `
SELECT c.relname::text,
	ARRAY(SELECT concat(a.attname, ':', format_type(a.atttypid, a.atttypmod), ':', a.attnotnull)
		FROM pg_attribute a WHERE a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped ORDER BY a.attnum),
	ARRAY(SELECT pg_get_constraintdef(k.oid) FROM pg_constraint k
		WHERE k.conrelid=c.oid ORDER BY k.conname COLLATE "C"),
	ARRAY(SELECT p.relname::text FROM pg_constraint k JOIN pg_class p ON p.oid=k.confrelid
		WHERE k.conrelid=c.oid AND k.contype='f' AND k.confrelid<>k.conrelid),
	ARRAY(SELECT format('FOREIGN KEY (%s) REFERENCES pg_temp.%I (%s)',
			string_agg(quote_ident(a.attname), ',' ORDER BY f.pos), p.relname,
			string_agg(quote_ident(b.attname), ',' ORDER BY f.pos))
		FROM pg_constraint k JOIN pg_class p ON p.oid=k.confrelid
		CROSS JOIN LATERAL unnest(k.conkey,k.confkey) WITH ORDINALITY f(src,dst,pos)
		JOIN pg_attribute a ON a.attrelid=k.conrelid AND a.attnum=f.src
		JOIN pg_attribute b ON b.attrelid=k.confrelid AND b.attnum=f.dst
		WHERE k.conrelid=c.oid AND k.contype='f'
		GROUP BY k.oid,p.relname)
FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
WHERE n.nspname='app' AND c.relkind='r'
	AND c.relname NOT IN ('goose_db_version', 'sessions', 'indexer_search_cache', 'metadata_search_cache',
		'system_job_executions', 'system_job_execution_logs')
ORDER BY c.relname COLLATE "C"`

func loadLayout(ctx context.Context, tx pgx.Tx) (layout, error) {
	// Keep textual dates and schema-qualified constraint definitions identical
	// across different server time zones and user search paths.
	_, err := tx.Exec(ctx, `SET LOCAL search_path TO pg_catalog;
		SET LOCAL DateStyle TO 'ISO, YMD'; SET LOCAL TIME ZONE 'UTC'`)
	if err != nil {
		return layout{}, err
	}
	var version int
	err = tx.QueryRow(ctx, "SELECT coalesce(max(version_id),0) FROM app.goose_db_version WHERE is_applied").Scan(&version)
	if err != nil {
		return layout{}, err
	}
	if version != 1 {
		return layout{}, ErrIncompatible
	}

	rows, err := tx.Query(ctx, layoutSQL)
	if err != nil {
		return layout{}, err
	}
	defer rows.Close()
	hash := sha256.New()
	var tables []table
	for rows.Next() {
		var t table
		var fields, constraints []string
		if err := rows.Scan(&t.name, &fields, &constraints, &t.deps, &t.foreignKeys); err != nil {
			return layout{}, err
		}
		fmt.Fprintf(hash, "%q %q %q\n", t.name, fields, constraints)
		tables = append(tables, t)
	}
	if err := rows.Err(); err != nil {
		return layout{}, err
	}
	ordered, err := dependencyOrder(tables)
	return layout{tables: ordered, fingerprint: hash.Sum(nil)}, err
}

// Resolve parents before their referencing rows. A new dependency on an
// excluded table or a cycle needs an explicit compatibility decision.
func dependencyOrder(tables []table) ([]table, error) {
	done := make(map[string]bool)
	out := make([]table, 0, len(tables))
	for len(out) < len(tables) {
		before := len(out)
		for _, t := range tables {
			if done[t.name] || slices.ContainsFunc(t.deps, func(dep string) bool { return !done[dep] }) {
				continue
			}
			out = append(out, t)
			done[t.name] = true
		}
		if len(out) == before {
			return nil, ErrIncompatible
		}
	}
	return out, nil
}

func (t table) source() string { return pgx.Identifier{"app", t.name}.Sanitize() }

func (t table) staged() string { return pgx.Identifier{"pg_temp", t.name}.Sanitize() }
