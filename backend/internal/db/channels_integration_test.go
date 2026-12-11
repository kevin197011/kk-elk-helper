//go:build integration

// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package db

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/store"
)

// Each case gets its own throwaway database; DATABASE_URL is only used to create and drop it.
func scratchDB(t *testing.T, name string) (*sqlx.DB, string) {
	t.Helper()
	admin := os.Getenv("DATABASE_URL")
	if admin == "" {
		t.Skip("DATABASE_URL not set")
	}
	root, err := sqlx.Connect("pgx", admin)
	if err != nil {
		t.Fatal(err)
	}
	dbName := "kkelk_mig_" + name
	_, _ = root.Exec(`DROP DATABASE IF EXISTS ` + dbName)
	if _, err := root.Exec(`CREATE DATABASE ` + dbName); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(admin)
	u.Path = "/" + dbName
	conn, err := sqlx.Connect("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
		_, _ = root.Exec(`DROP DATABASE IF EXISTS ` + dbName)
		_ = root.Close()
	})
	return conn, u.String()
}

func execFiles(t *testing.T, db *sqlx.DB, paths ...string) {
	t.Helper()
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			b, err = migrationsFS.ReadFile(p)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(b)); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
	}
}

func legacyELKHelper(t *testing.T, db *sqlx.DB, upTo int) {
	t.Helper()
	files, _ := filepath.Glob("testdata/elk_helper/*.up.sql")
	sort.Strings(files)
	execFiles(t, db, files[:upTo]...)
	db.MustExec(`CREATE TABLE schema_migrations (version BIGINT PRIMARY KEY, dirty BOOLEAN NOT NULL)`)
	db.MustExec(`INSERT INTO schema_migrations VALUES ($1, false)`, upTo)
}

// seedLarkConfigs is the pre-channels shape: two configs, rule 1 bound to config 2.
func seedLarkConfigs(db *sqlx.DB) {
	db.MustExec(`INSERT INTO lark_configs (id, name, webhook_url) VALUES (1, 'ops', 'https://1.2.3.4/a'), (2, 'dev', 'https://1.2.3.4/b')`)
	db.MustExec(`INSERT INTO rules (id, name, index_pattern, lark_config_id) VALUES (1, 'r1', 'logs-*', 2), (2, 'r2', 'logs-*', NULL)`)
}

func TestMigrateChannelsFromEveryStartingPoint(t *testing.T) {
	cases := []struct {
		name string
		prep func(t *testing.T, db *sqlx.DB)
	}{
		{"kkelk_lark_configs", func(t *testing.T, db *sqlx.DB) {
			db.MustExec(`CREATE TABLE schema_migrations (filename TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
			for _, f := range []string{"001_init.sql", "002_sso.sql", "003_roles.sql", "004_role_manual.sql", "005_roles_rbac.sql"} {
				execFiles(t, db, "migrations/postgres/"+f)
				db.MustExec(`INSERT INTO schema_migrations (filename) VALUES ($1)`, f)
			}
			seedLarkConfigs(db)
		}},
		{"elk_helper_before_000004", func(t *testing.T, db *sqlx.DB) {
			legacyELKHelper(t, db, 3)
			seedLarkConfigs(db)
		}},
		{"elk_helper_after_000004", func(t *testing.T, db *sqlx.DB) {
			legacyELKHelper(t, db, 3)
			seedLarkConfigs(db)
			execFiles(t, db, "testdata/elk_helper/000004_unify_channels.up.sql")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw, dsn := scratchDB(t, c.name)
			c.prep(t, raw)

			db, err := Open(dsn)
			if err != nil {
				t.Fatalf("open: %v", err)
			}
			defer db.Close()
			assertChannelsMigrated(t, db)

			if err := migrate(db); err != nil {
				t.Fatalf("second migrate must be a no-op: %v", err)
			}
		})
	}
}

func assertChannelsMigrated(t *testing.T, db *sqlx.DB) {
	t.Helper()
	ctx := context.Background()
	var legacy *string
	_ = db.Get(&legacy, `SELECT to_regclass('public.lark_configs')::text`)
	if legacy != nil {
		t.Fatal("lark_configs should be gone")
	}

	st := store.New(db)
	chans, err := st.ListChannels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%d %s %d", len(chans), chans[0].Name, chans[1].ID); got != "2 ops 2" {
		t.Fatalf("channels = %s", got)
	}
	r1, err := st.GetRule(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r1.ChannelIDs, []uint{2}) {
		t.Fatalf("rule 1 channel_ids = %v", r1.ChannelIDs)
	}

	r1.ChannelIDs = []uint{1, 2}
	if err := st.UpdateRule(ctx, 1, r1); err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetRule(ctx, 1)
	if !reflect.DeepEqual(got.ChannelIDs, []uint{1, 2}) || len(got.Channels) != 2 {
		t.Fatalf("multi-channel round trip = %v", got.ChannelIDs)
	}
	if n, _ := st.CountRulesUsingChannel(ctx, 1); n != 1 {
		t.Fatalf("rules using channel 1 = %d", n)
	}

	created := &models.Channel{Name: "teams", Type: models.ChannelTeams, WebhookURL: "https://1.2.3.4/t", Enabled: true}
	if err := st.CreateChannel(ctx, created); err != nil || created.ID != 3 {
		t.Fatalf("sequence after migration: id=%d err=%v", created.ID, err)
	}
}
