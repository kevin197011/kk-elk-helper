// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStartingGate(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-App", "up")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("app:" + r.URL.Path))
	})
	gate := NewStarting()
	h := gate.Handler(next)

	page := httptest.NewRecorder()
	h.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "正在启动") {
		t.Fatalf("home %d %s", page.Code, page.Body.String())
	}
	if page.Header().Get("X-App") != "" {
		t.Fatal("home reached the app")
	}

	api := httptest.NewRecorder()
	h.ServeHTTP(api, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if api.Code != http.StatusServiceUnavailable || !strings.Contains(api.Body.String(), `"STARTING"`) {
		t.Fatalf("api %d %s", api.Code, api.Body.String())
	}

	live := httptest.NewRecorder()
	h.ServeHTTP(live, httptest.NewRequest(http.MethodGet, "/health", nil))
	if live.Code != http.StatusOK || live.Header().Get("X-App") != "up" {
		t.Fatalf("liveness %d %s", live.Code, live.Body.String())
	}

	asset := httptest.NewRecorder()
	h.ServeHTTP(asset, httptest.NewRequest(http.MethodGet, "/assets/index.js", nil))
	if asset.Code != http.StatusServiceUnavailable {
		t.Fatalf("asset %d", asset.Code)
	}

	gate.SetReady()
	after := httptest.NewRecorder()
	h.ServeHTTP(after, httptest.NewRequest(http.MethodGet, "/", nil))
	if after.Body.String() != "app:/" {
		t.Fatalf("after ready %s", after.Body.String())
	}
}
