// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package retain deletes old rows.
// The product names the table and the business predicate. This package owns the DELETE.
// One process only. A nil cutoff with no Where means keep the rows.
package retain

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/schedule"
)

const (
	// AuditDays is the default audit retention: 3 months.
	AuditDays = 90
	batchRows = 1000
	maxLoops  = 50
)

var ident = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// DB is the subset of *sqlx.DB this package needs.
type DB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Rebind(query string) string
	DriverName() string
}

// Spec is one delete.
// Cutoff is called on every run when Before is nil.
// The default predicate is column < cutoff. And is an extra predicate with ? placeholders.
// Where replaces that predicate when the scenario is not a plain age compare
// (keep newest N, delete children of expired parents). Where and And are product SQL, not user input.
// Batch and Loops default to 1000 and 50. Postgres deletes in batches; other drivers delete once.
type Spec struct {
	Table   string
	Column  string
	Before  any
	Cutoff  func() any
	And     string
	AndArgs []any
	Where   string
	Args    []any
	Batch   int
	Loops   int
}

// SQL adapts database/sql for products that do not use sqlx.
func SQL(db *sql.DB, driver string) DB {
	return sqlDB{db: db, driver: driver}
}

type sqlDB struct {
	db     *sql.DB
	driver string
}

func (s sqlDB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return s.db.ExecContext(ctx, query, args...)
}

func (s sqlDB) Rebind(query string) string {
	if postgres(s.driver) {
		return dollar(query)
	}
	return query
}

func (s sqlDB) DriverName() string { return s.driver }

// CutoffText is an RFC3339 UTC instant. It matches TEXT columns and timestamptz.
// days <= 0 returns nil, and Older deletes nothing.
func CutoffText(days int) any {
	if days <= 0 {
		return nil
	}
	return time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
}

// AuditSpec is the usual audits / audit_logs job: created_at older than AuditDays.
func AuditSpec(table string) Spec {
	return Spec{
		Table:  table,
		Column: "created_at",
		Cutoff: func() any { return CutoffText(AuditDays) },
	}
}

// Every runs each spec once now, then once a day, until ctx is done.
// interval <= 0 means 24h.
func Every(ctx context.Context, db DB, interval time.Duration, specs ...Spec) {
	if db == nil || len(specs) == 0 {
		return
	}
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	schedule.Every(ctx, interval, func(ctx context.Context) {
		for _, spec := range specs {
			n, err := Older(ctx, db, spec)
			if err != nil {
				log.Printf("retain: %s: %v", spec.Table, err)
				continue
			}
			if n > 0 {
				log.Printf("retain: %s deleted %d", spec.Table, n)
			}
		}
	})
}

// Older deletes rows matching the spec.
// A nil db deletes nothing. With no Where, a nil cutoff deletes nothing.
func Older(ctx context.Context, db DB, spec Spec) (int64, error) {
	if db == nil {
		return 0, nil
	}
	if strings.Contains(spec.And, ";") || strings.Contains(spec.Where, ";") {
		return 0, fmt.Errorf("retain: extra predicate refused")
	}
	if !ident.MatchString(spec.Table) {
		return 0, fmt.Errorf("retain: bad identifier %q", spec.Table)
	}
	var where string
	var args []any
	if spec.Where != "" {
		where = spec.Where
		args = append(args, spec.Args...)
	} else {
		before := spec.Before
		if before == nil && spec.Cutoff != nil {
			before = spec.Cutoff()
		}
		if before == nil {
			return 0, nil
		}
		if !ident.MatchString(spec.Column) {
			return 0, fmt.Errorf("retain: bad identifier %q.%q", spec.Table, spec.Column)
		}
		where = spec.Column + " < ?"
		args = []any{before}
		if spec.And != "" {
			where += " AND " + spec.And
			args = append(args, spec.AndArgs...)
		}
	}
	if !postgres(db.DriverName()) {
		res, err := db.ExecContext(ctx, db.Rebind("DELETE FROM "+spec.Table+" WHERE "+where), args...)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		return n, nil
	}
	batch := spec.Batch
	if batch <= 0 {
		batch = batchRows
	}
	loops := spec.Loops
	if loops <= 0 {
		loops = maxLoops
	}
	q := db.Rebind(fmt.Sprintf(
		"DELETE FROM %s WHERE ctid IN (SELECT ctid FROM %s WHERE %s LIMIT ?)",
		spec.Table, spec.Table, where,
	))
	args = append(args, batch)
	var total int64
	for range loops {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		res, err := db.ExecContext(ctx, q, args...)
		if err != nil {
			return total, err
		}
		n, _ := res.RowsAffected()
		total += n
		if n < int64(batch) {
			break
		}
	}
	return total, nil
}

func postgres(driver string) bool {
	switch driver {
	case "postgres", "postgresql", "pgx", "pgxq":
		return true
	default:
		return false
	}
}

func dollar(query string) string {
	var b strings.Builder
	n := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			n++
			continue
		}
		b.WriteByte(query[i])
	}
	return b.String()
}
