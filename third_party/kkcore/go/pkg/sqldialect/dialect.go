// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package sqldialect names the process database without running probes that
// log ERROR on the wrong engine (for example SELECT sqlite_version() on Postgres).
package sqldialect

import "strings"

// IsSQLite reports whether driver is a SQLite sql/sqlx name.
func IsSQLite(driver string) bool {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "sqlite", "sqlite3":
		return true
	default:
		return false
	}
}

// IsPostgres reports whether driver is a Postgres sql/sqlx name.
func IsPostgres(driver string) bool {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "postgres", "postgresql", "pgx", "pgxq":
		return true
	default:
		return false
	}
}

type driverNamer interface {
	DriverName() string
}

// DriverName returns db.DriverName when present (*sqlx.DB, retain adapters).
func DriverName(db any) string {
	if db == nil {
		return ""
	}
	if n, ok := db.(driverNamer); ok {
		return n.DriverName()
	}
	return ""
}

// IsSQLiteDB uses DriverName when available. Unknown drivers return false
// (Postgres-shaped products). Do not fall back to SELECT sqlite_version().
func IsSQLiteDB(db any) bool {
	name := DriverName(db)
	if name == "" {
		return false
	}
	return IsSQLite(name)
}
