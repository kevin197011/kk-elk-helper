// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package retain

import (
	"context"
	"database/sql"
	"testing"
)

type fakeResult struct{ n int64 }

func (r fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (r fakeResult) RowsAffected() (int64, error) { return r.n, nil }

type fakeDB struct {
	driver  string
	queries []string
	n       int64
}

func (f *fakeDB) ExecContext(_ context.Context, query string, _ ...any) (sql.Result, error) {
	f.queries = append(f.queries, query)
	return fakeResult{n: f.n}, nil
}

func (f *fakeDB) Rebind(query string) string {
	if postgres(f.driver) {
		return dollar(query)
	}
	return query
}

func (f *fakeDB) DriverName() string { return f.driver }

func TestOlderSQLiteDeletesOnce(t *testing.T) {
	db := &fakeDB{driver: "sqlite", n: 3}
	n, err := Older(context.Background(), db, Spec{Table: "audits", Column: "created_at", Before: "2026-01-01T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 || len(db.queries) != 1 {
		t.Fatalf("n=%d queries=%v", n, db.queries)
	}
	if db.queries[0] != "DELETE FROM audits WHERE created_at < ?" {
		t.Fatalf("query %s", db.queries[0])
	}
}

func TestOlderPostgresBatches(t *testing.T) {
	db := &fakeDB{driver: "pgx", n: 2}
	n, err := Older(context.Background(), db, Spec{
		Table: "audit_logs", Column: "created_at", Before: "2026-01-01T00:00:00Z",
		And: "host_id IN (SELECT host_id FROM hosts WHERE last_heartbeat >= ?)", AndArgs: []any{"x"},
		Batch: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 || len(db.queries) != 1 {
		t.Fatalf("n=%d queries=%v", n, db.queries)
	}
	want := "DELETE FROM audit_logs WHERE ctid IN (SELECT ctid FROM audit_logs WHERE created_at < $1 AND host_id IN (SELECT host_id FROM hosts WHERE last_heartbeat >= $2) LIMIT $3)"
	if db.queries[0] != want {
		t.Fatalf("query %s", db.queries[0])
	}
}

func TestOlderRejectsBadIdentifier(t *testing.T) {
	db := &fakeDB{driver: "sqlite"}
	if _, err := Older(context.Background(), db, Spec{Table: "audits;drop", Column: "created_at", Before: "x"}); err == nil {
		t.Fatal("expected error")
	}
	if len(db.queries) != 0 {
		t.Fatal("executed")
	}
}

func TestOlderWhereReplacesAgePredicate(t *testing.T) {
	db := &fakeDB{driver: "sqlite", n: 1}
	n, err := Older(context.Background(), db, Spec{
		Table: "audits",
		Where: "id NOT IN (SELECT id FROM audits ORDER BY created_at DESC LIMIT 200)",
	})
	if err != nil || n != 1 || len(db.queries) != 1 {
		t.Fatalf("n=%d err=%v queries=%v", n, err, db.queries)
	}
	if db.queries[0] != "DELETE FROM audits WHERE id NOT IN (SELECT id FROM audits ORDER BY created_at DESC LIMIT 200)" {
		t.Fatalf("query %s", db.queries[0])
	}
}

func TestOlderWherePostgresBatches(t *testing.T) {
	db := &fakeDB{driver: "pgx", n: 4}
	n, err := Older(context.Background(), db, Spec{
		Table: "deploy_runs",
		Where: "id IN (SELECT id FROM deploy_runs WHERE finished_at < ? AND rn > ?)",
		Args:  []any{"t", 30},
		Batch: 10,
	})
	if err != nil || n != 4 || len(db.queries) != 1 {
		t.Fatalf("n=%d err=%v queries=%v", n, err, db.queries)
	}
	want := "DELETE FROM deploy_runs WHERE ctid IN (SELECT ctid FROM deploy_runs WHERE id IN (SELECT id FROM deploy_runs WHERE finished_at < $1 AND rn > $2) LIMIT $3)"
	if db.queries[0] != want {
		t.Fatalf("query %s", db.queries[0])
	}
}

func TestOlderNilCutoffDeletesNothing(t *testing.T) {
	db := &fakeDB{driver: "sqlite"}
	n, err := Older(context.Background(), db, Spec{Table: "audits", Column: "created_at", Cutoff: func() any { return CutoffText(0) }})
	if err != nil || n != 0 || len(db.queries) != 0 {
		t.Fatalf("n=%d err=%v queries=%v", n, err, db.queries)
	}
}
