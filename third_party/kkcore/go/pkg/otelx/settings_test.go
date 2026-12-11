// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package otelx

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
	_ "modernc.org/sqlite"
)

func TestSettingsSaveOverridesEnvOnNextAttach(t *testing.T) {
	resetOTel(t)
	db := openTestDB(t)
	ctx := context.Background()
	t.Setenv("OTEL_ENABLED", "1")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://env.example:4318")
	t.Setenv("OTEL_SERVICE_NAME", "from-env")

	if err := Attach(ctx, db); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("OTEL_ENABLED") != "1" {
		t.Fatal("unsaved row must leave the environment on")
	}

	rec := httptest.NewRecorder()
	readSettings(rec, httptest.NewRequest(http.MethodGet, "/admin/settings/otel", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"configured":false`) {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body.String())
	}

	body := strings.NewReader(`{"enabled":false,"endpoint":"http://collector:4318","service_name":"kk-test"}`)
	rec = httptest.NewRecorder()
	writeSettings(rec, httptest.NewRequest(http.MethodPut, "/admin/settings/otel", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	if Enabled() {
		t.Fatal("saved disabled row must override OTEL_ENABLED")
	}
	if Active() {
		t.Fatal("disabled save must tear exporters down")
	}
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "http://collector:4318" {
		t.Fatalf("endpoint: %s", os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	}
	if os.Getenv("OTEL_SERVICE_NAME") != "kk-test" {
		t.Fatalf("service: %s", os.Getenv("OTEL_SERVICE_NAME"))
	}
}

func TestSettingsReloadEnablesWithoutRestart(t *testing.T) {
	resetOTel(t)
	db := openTestDB(t)
	ctx := context.Background()
	t.Setenv("OTEL_ENABLED", "0")
	if err := Attach(ctx, db); err != nil {
		t.Fatal(err)
	}
	_ = Start(ctx, "kk-reload")
	if Active() {
		t.Fatal("disabled start must not install exporters")
	}

	body := strings.NewReader(`{"enabled":true,"endpoint":"http://127.0.0.1:4318","service_name":"kk-hot"}`)
	rec := httptest.NewRecorder()
	writeSettings(rec, httptest.NewRequest(http.MethodPut, "/admin/settings/otel", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	if !Enabled() || !Active() {
		t.Fatalf("enabled save must hot-reload exporters: enabled=%v active=%v body=%s", Enabled(), Active(), rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"active":true`) {
		t.Fatalf("response active: %s", rec.Body.String())
	}

	body = strings.NewReader(`{"enabled":false,"endpoint":"http://127.0.0.1:4318","service_name":"kk-hot"}`)
	rec = httptest.NewRecorder()
	writeSettings(rec, httptest.NewRequest(http.MethodPut, "/admin/settings/otel", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("disable: %d %s", rec.Code, rec.Body.String())
	}
	if Enabled() || Active() {
		t.Fatalf("disable must unload exporters: enabled=%v active=%v", Enabled(), Active())
	}
}

func TestEnsureIdempotentNoDupError(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	if err := ensure(ctx, db, true); err != nil {
		t.Fatal(err)
	}
	if err := ensure(ctx, db, true); err != nil {
		t.Fatalf("second ensure must be quiet: %v", err)
	}
}

func TestSettingsRejectsBadEndpoint(t *testing.T) {
	resetOTel(t)
	db := openTestDB(t)
	if err := Attach(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	body := strings.NewReader(`{"enabled":true,"endpoint":"collector:4318"}`)
	writeSettings(rec, httptest.NewRequest(http.MethodPut, "/admin/settings/otel", body))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

// namedSQLDB exposes DriverName so Attach uses sqldialect instead of probes.
type namedSQLDB struct {
	*sql.DB
	driver string
}

func (n namedSQLDB) DriverName() string { return n.driver }

func openTestDB(t *testing.T) namedSQLDB {
	t.Helper()
	name := strings.ReplaceAll(t.Name(), "/", "_")
	db, err := sql.Open("sqlite", "file:"+name+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = db.Close()
		storeMu.Lock()
		storeDB = nil
		storeMu.Unlock()
	})
	return namedSQLDB{DB: db, driver: "sqlite"}
}

func resetOTel(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		mu.Lock()
		_ = stopFn(context.Background())
		stopFn = func(context.Context) error { return nil }
		live = false
		product = ""
		chosen = ""
		mu.Unlock()
		otel.SetTracerProvider(tracenoop.NewTracerProvider())
		otel.SetMeterProvider(metricnoop.NewMeterProvider())
	})
}
