// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package db

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

//go:embed migrations/postgres/*.sql
var migrationsFS embed.FS

func Open(databaseURL string) (*sqlx.DB, error) {
	u := strings.TrimSpace(databaseURL)
	if u == "" {
		return nil, fmt.Errorf("empty DATABASE_URL")
	}
	if !strings.HasPrefix(u, "postgres://") && !strings.HasPrefix(u, "postgresql://") {
		return nil, fmt.Errorf("kkelk is Postgres-only (got %q)", u)
	}
	sqlDB, err := sql.Open("pgx", u)
	if err != nil {
		return nil, err
	}
	raw := sqlx.NewDb(sqlDB, "pgx")
	raw.SetMaxOpenConns(50)
	raw.SetMaxIdleConns(10)
	if err := raw.Ping(); err != nil {
		_ = raw.Close()
		return nil, err
	}
	if err := migrate(raw); err != nil {
		_ = raw.Close()
		return nil, err
	}
	return raw, nil
}

func migrate(db *sqlx.DB) error {
	if err := retireLegacyMigrateTable(db); err != nil {
		return err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		filename TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`); err != nil {
		return err
	}
	legacy, err := tablesExist(db)
	if err != nil {
		return err
	}
	entries, err := fs.ReadDir(migrationsFS, "migrations/postgres")
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var exists string
		_ = db.Get(&exists, `SELECT filename FROM schema_migrations WHERE filename = $1`, name)
		if exists != "" {
			continue
		}
		if legacy && name == "001_init.sql" {
			if _, err := db.Exec(`INSERT INTO schema_migrations (filename) VALUES ($1)`, name); err != nil {
				return err
			}
			continue
		}
		b, err := migrationsFS.ReadFile("migrations/postgres/" + name)
		if err != nil {
			return err
		}
		if _, err := db.Exec(string(b)); err != nil {
			return fmt.Errorf("migrate %s: %w", name, err)
		}
		if _, err := db.Exec(`INSERT INTO schema_migrations (filename) VALUES ($1)`, name); err != nil {
			return err
		}
	}
	return nil
}

func tablesExist(db *sqlx.DB) (bool, error) {
	var n int
	err := db.Get(&n, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='public' AND table_name='es_configs'`)
	return n > 0, err
}

// retireLegacyMigrateTable renames golang-migrate's (version, dirty) table.
func retireLegacyMigrateTable(db *sqlx.DB) error {
	var typ string
	err := db.Get(&typ, `SELECT data_type FROM information_schema.columns
		WHERE table_schema='public' AND table_name='schema_migrations' AND column_name='version'`)
	if err != nil {
		return nil
	}
	if typ == "" {
		return nil
	}
	_, err = db.Exec(`ALTER TABLE schema_migrations RENAME TO schema_migrations_legacy`)
	return err
}
