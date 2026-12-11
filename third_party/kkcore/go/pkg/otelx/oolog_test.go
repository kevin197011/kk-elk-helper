// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package otelx

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestOpenObserveLogsFromSettings(t *testing.T) {
	resetOTel(t)
	t.Cleanup(stopLogShipper)
	t.Setenv("ENCRYPTION_KEY", "otel-test-key")

	var mu sync.Mutex
	var bodies []string
	var path, user, pass string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		u, p, _ := r.BasicAuth()
		mu.Lock()
		bodies = append(bodies, string(b))
		path, user, pass = r.URL.Path, u, p
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	db := openTestDB(t)
	if err := Attach(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	if err := ensure(t.Context(), db, true); err != nil {
		t.Fatal(err)
	}

	body := `{"enabled":false,"endpoint":"","service_name":"kk-test","oo_enabled":true,"oo_url":"` + srv.URL + `","oo_org":"default","oo_stream":"kk-test","oo_user":"root@example.com","oo_password":"s3cret"}`
	rec := httptest.NewRecorder()
	writeSettings(rec, httptest.NewRequest(http.MethodPut, "/admin/settings/otel", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "s3cret") {
		t.Fatalf("password leaked: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"oo_password_set":true`) || !strings.Contains(rec.Body.String(), `"oo_active":true`) {
		t.Fatalf("flags: %s", rec.Body.String())
	}

	slog.Info("hello oo", "path", "/health")
	flushLogs()

	mu.Lock()
	joined := strings.Join(bodies, "\n")
	gotPath, gotUser, gotPass := path, user, pass
	mu.Unlock()
	if gotPath != "/api/default/kk-test/_json" {
		t.Fatalf("path %s", gotPath)
	}
	if gotUser != "root@example.com" || gotPass != "s3cret" {
		t.Fatalf("basic auth %s %s", gotUser, gotPass)
	}
	if !strings.Contains(joined, "hello oo") || !strings.Contains(joined, "/health") {
		t.Fatalf("body %s", joined)
	}

	rec = httptest.NewRecorder()
	readSettings(rec, httptest.NewRequest(http.MethodGet, "/admin/settings/otel", nil))
	if strings.Contains(rec.Body.String(), "s3cret") {
		t.Fatalf("GET leaked password: %s", rec.Body.String())
	}

	again := `{"enabled":false,"endpoint":"","service_name":"kk-test","oo_enabled":true,"oo_url":"` + srv.URL + `","oo_org":"default","oo_stream":"kk-test","oo_user":"root@example.com"}`
	rec = httptest.NewRecorder()
	writeSettings(rec, httptest.NewRequest(http.MethodPut, "/admin/settings/otel", strings.NewReader(again)))
	if rec.Code != http.StatusOK {
		t.Fatalf("keep password: %d %s", rec.Code, rec.Body.String())
	}
	slog.Info("still shipping")
	flushLogs()
	mu.Lock()
	joined = strings.Join(bodies, "\n")
	mu.Unlock()
	if !strings.Contains(joined, "still shipping") {
		t.Fatalf("empty password cleared the stored one: %s", joined)
	}
}

func TestOpenObserveRejectsBadTarget(t *testing.T) {
	resetOTel(t)
	t.Cleanup(stopLogShipper)
	t.Setenv("ENCRYPTION_KEY", "otel-test-key")
	db := openTestDB(t)
	if err := Attach(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	body := strings.NewReader(`{"enabled":false,"oo_enabled":true,"oo_url":"http://openobserve:5080/api/default","oo_user":"root","oo_password":"x"}`)
	writeSettings(rec, httptest.NewRequest(http.MethodPut, "/admin/settings/otel", body))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}
