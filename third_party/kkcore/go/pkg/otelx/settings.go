// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package otelx

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"unicode"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/apiresponse"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/sqldialect"
)

// Settings is the console copy of the OpenTelemetry export switch and the
// OpenObserve log target. Configured is false until an admin saves the form.
// Active is the running trace/metric export. OOActive is the log shipper.
// ooPass and ooBlob stay out of JSON.
type Settings struct {
	Enabled       bool   `json:"enabled"`
	Endpoint      string `json:"endpoint"`
	ServiceName   string `json:"service_name"`
	Configured    bool   `json:"configured"`
	Active        bool   `json:"active"`
	OOEnabled     bool   `json:"oo_enabled"`
	OOURL         string `json:"oo_url"`
	OOOrg         string `json:"oo_org"`
	OOStream      string `json:"oo_stream"`
	OOUser        string `json:"oo_user"`
	OOPasswordSet bool   `json:"oo_password_set"`
	OOActive      bool   `json:"oo_active"`
	ooPass        string
	ooBlob        string
}

// Store is the process database. Prefer *sqlx.DB (DriverName) so Attach can
// pick SQLite vs Postgres without SELECT sqlite_version() / other ERROR probes.
type Store interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type routeReg interface {
	Get(pattern string, h http.HandlerFunc)
	Put(pattern string, h http.HandlerFunc)
}

var (
	storeMu     sync.Mutex
	storeDB     Store
	storeSQLite bool
)

// Attach creates otel_settings and, when a row was saved, copies it onto the
// process environment. Call it after the database is open and before Start.
// A row that was never saved leaves the environment alone.
func Attach(ctx context.Context, db Store) error {
	if db == nil {
		return errors.New("otel settings: nil db")
	}
	sqlite := sqldialect.IsSQLiteDB(db)
	if err := ensure(ctx, db, sqlite); err != nil {
		return err
	}
	saved, err := load(ctx, db, sqlite)
	if err != nil {
		return err
	}
	Apply(saved)
	storeMu.Lock()
	storeDB = db
	storeSQLite = sqlite
	storeMu.Unlock()
	return nil
}

// Apply copies a saved row onto OTEL_* so Reload / Start export that config,
// and starts or stops the OpenObserve log shipper. An unsaved row leaves
// OTEL_* alone and ships logs only when OPENOBSERVE_LOGS is on.
func Apply(s Settings) {
	if !s.Configured {
		noteLogsOwner(false)
		bindLogs(ooFromEnv())
		return
	}
	if s.Enabled {
		os.Setenv("OTEL_ENABLED", "1")
	} else {
		os.Setenv("OTEL_ENABLED", "0")
	}
	setOrClear("OTEL_EXPORTER_OTLP_ENDPOINT", s.Endpoint)
	setOrClear("OTEL_SERVICE_NAME", s.ServiceName)
	noteLogsOwner(true)
	bindLogs(ooFromSettings(s))
}

// Routes registers GET and PUT /admin/settings/otel on r.
// Mount it on the same admin gate as the rest of /settings.
func Routes(r routeReg) {
	r.Get("/admin/settings/otel", readSettings)
	r.Put("/admin/settings/otel", writeSettings)
}

func readSettings(w http.ResponseWriter, r *http.Request) {
	db, sqlite, ok := currentStore()
	if !ok {
		apiresponse.WriteError(w, http.StatusServiceUnavailable, "OTEL_NOT_READY", "可观测配置还没接到数据库")
		return
	}
	saved, err := load(r.Context(), db, sqlite)
	if err != nil {
		apiresponse.WriteError(w, http.StatusInternalServerError, "OTEL_READ_FAILED", "读取可观测配置失败")
		return
	}
	apiresponse.WriteJSON(w, http.StatusOK, preview(saved))
}

func writeSettings(w http.ResponseWriter, r *http.Request) {
	db, sqlite, ok := currentStore()
	if !ok {
		apiresponse.WriteError(w, http.StatusServiceUnavailable, "OTEL_NOT_READY", "可观测配置还没接到数据库")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 8192))
	if err != nil {
		apiresponse.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是 JSON")
		return
	}
	var in struct {
		Enabled     bool   `json:"enabled"`
		Endpoint    string `json:"endpoint"`
		ServiceName string `json:"service_name"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		apiresponse.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是 JSON")
		return
	}
	saved, err := load(r.Context(), db, sqlite)
	if err != nil {
		apiresponse.WriteError(w, http.StatusInternalServerError, "OTEL_READ_FAILED", "读取可观测配置失败")
		return
	}
	next := saved
	next.Enabled = in.Enabled
	next.Endpoint = strings.TrimSpace(in.Endpoint)
	next.ServiceName = strings.TrimSpace(in.ServiceName)
	next.Configured = true
	next, err = applyOO(next, raw)
	if err != nil {
		apiresponse.WriteError(w, http.StatusBadRequest, "INVALID_OO", err.Error())
		return
	}
	if err := validate(next); err != nil {
		apiresponse.WriteError(w, http.StatusBadRequest, "INVALID_OTEL", err.Error())
		return
	}
	if err := save(r.Context(), db, sqlite, next); err != nil {
		apiresponse.WriteError(w, http.StatusInternalServerError, "OTEL_WRITE_FAILED", "保存可观测配置失败")
		return
	}
	Apply(next)
	if err := Reload(r.Context()); err != nil {
		apiresponse.WriteError(w, http.StatusInternalServerError, "OTEL_RELOAD_FAILED", "配置已保存，但本进程重载失败")
		return
	}
	apiresponse.WriteJSON(w, http.StatusOK, preview(next))
}

func preview(s Settings) Settings {
	s.Active = Active()
	if !s.Configured {
		s.Enabled = Enabled()
		s.Endpoint = strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
		s.ServiceName = strings.TrimSpace(os.Getenv("OTEL_SERVICE_NAME"))
	}
	return fillOO(s)
}

func validate(s Settings) error {
	if s.Endpoint != "" {
		u, err := url.ParseRequestURI(s.Endpoint)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("OTLP 地址须是 http 或 https")
		}
	}
	if len(s.ServiceName) > 128 {
		return errors.New("服务名最长 128 个字符")
	}
	for _, r := range s.ServiceName {
		if unicode.IsControl(r) {
			return errors.New("服务名含有控制字符")
		}
	}
	return nil
}

func currentStore() (Store, bool, bool) {
	storeMu.Lock()
	defer storeMu.Unlock()
	if storeDB == nil {
		return nil, false, false
	}
	return storeDB, storeSQLite, true
}

func ensure(ctx context.Context, db Store, sqlite bool) error {
	if _, err := db.ExecContext(ctx, rebind(sqlite, `
		CREATE TABLE IF NOT EXISTS otel_settings (
			id INTEGER PRIMARY KEY,
			enabled INTEGER NOT NULL DEFAULT 0,
			endpoint TEXT NOT NULL DEFAULT '',
			service_name TEXT NOT NULL DEFAULT '',
			configured INTEGER NOT NULL DEFAULT 0,
			oo_enabled INTEGER NOT NULL DEFAULT 0,
			oo_url TEXT NOT NULL DEFAULT '',
			oo_org TEXT NOT NULL DEFAULT '',
			oo_stream TEXT NOT NULL DEFAULT '',
			oo_user TEXT NOT NULL DEFAULT '',
			oo_pass TEXT NOT NULL DEFAULT ''
		)`)); err != nil {
		return err
	}
	cols := []struct{ name, def string }{
		{"oo_enabled", "INTEGER NOT NULL DEFAULT 0"},
		{"oo_url", "TEXT NOT NULL DEFAULT ''"},
		{"oo_org", "TEXT NOT NULL DEFAULT ''"},
		{"oo_stream", "TEXT NOT NULL DEFAULT ''"},
		{"oo_user", "TEXT NOT NULL DEFAULT ''"},
		{"oo_pass", "TEXT NOT NULL DEFAULT ''"},
	}
	if sqlite {
		have, err := sqliteTableColumns(ctx, db, "otel_settings")
		if err != nil {
			return err
		}
		for _, c := range cols {
			if have[c.name] {
				continue
			}
			if _, err := db.ExecContext(ctx, "ALTER TABLE otel_settings ADD COLUMN "+c.name+" "+c.def); err != nil {
				return err
			}
		}
		return nil
	}
	// Postgres: IF NOT EXISTS stays quiet when the column is already there.
	for _, c := range cols {
		q := "ALTER TABLE otel_settings ADD COLUMN IF NOT EXISTS " + c.name + " " + c.def
		if _, err := db.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

type rowsQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func sqliteTableColumns(ctx context.Context, db Store, table string) (map[string]bool, error) {
	q, ok := db.(rowsQuerier)
	if !ok {
		return nil, errors.New("otel settings: db missing QueryContext for SQLite column check")
	}
	rows, err := q.QueryContext(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		out[name] = true
	}
	return out, rows.Err()
}

func load(ctx context.Context, db Store, sqlite bool) (Settings, error) {
	var enabled, configured, ooEnabled int
	var endpoint, name, ooURL, ooOrg, ooStream, ooUser, ooBlob string
	err := db.QueryRowContext(ctx, rebind(sqlite, `
		SELECT enabled, endpoint, service_name, configured,
			oo_enabled, oo_url, oo_org, oo_stream, oo_user, oo_pass
		FROM otel_settings WHERE id = ?`), 1).
		Scan(&enabled, &endpoint, &name, &configured, &ooEnabled, &ooURL, &ooOrg, &ooStream, &ooUser, &ooBlob)
	if errors.Is(err, sql.ErrNoRows) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	return Settings{
		Enabled:       enabled != 0,
		Endpoint:      endpoint,
		ServiceName:   name,
		Configured:    configured != 0,
		OOEnabled:     ooEnabled != 0,
		OOURL:         ooURL,
		OOOrg:         ooOrg,
		OOStream:      ooStream,
		OOUser:        ooUser,
		OOPasswordSet: ooBlob != "",
		ooPass:        openPass(ooBlob),
		ooBlob:        ooBlob,
	}, nil
}

func save(ctx context.Context, db Store, sqlite bool, s Settings) error {
	enabled, configured := 0, 0
	if s.Enabled {
		enabled = 1
	}
	if s.Configured {
		configured = 1
	}
	ooEnabled := 0
	if s.OOEnabled {
		ooEnabled = 1
	}
	_, err := db.ExecContext(ctx, rebind(sqlite, `
		INSERT INTO otel_settings (
			id, enabled, endpoint, service_name, configured,
			oo_enabled, oo_url, oo_org, oo_stream, oo_user, oo_pass)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			enabled = excluded.enabled,
			endpoint = excluded.endpoint,
			service_name = excluded.service_name,
			configured = excluded.configured,
			oo_enabled = excluded.oo_enabled,
			oo_url = excluded.oo_url,
			oo_org = excluded.oo_org,
			oo_stream = excluded.oo_stream,
			oo_user = excluded.oo_user,
			oo_pass = excluded.oo_pass`),
		1, enabled, s.Endpoint, s.ServiceName, configured,
		ooEnabled, s.OOURL, s.OOOrg, s.OOStream, s.OOUser, s.ooBlob)
	return err
}

func rebind(sqlite bool, query string) string {
	if sqlite {
		return query
	}
	n := 0
	var b strings.Builder
	for _, r := range query {
		if r == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(itoa(n))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [4]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func setOrClear(key, value string) {
	if value == "" {
		os.Unsetenv(key)
		return
	}
	os.Setenv(key, value)
}
