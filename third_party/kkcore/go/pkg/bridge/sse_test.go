// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package bridge

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestUnauthorizedChallenge(t *testing.T) {
	h := NewSSEHandler(Options{Product: "kkartifact"}, "https://kkartifact.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
	want := `Bearer resource_metadata="https://kkartifact.example/.well-known/oauth-protected-resource/mcp"`
	if got := rec.Header().Get("WWW-Authenticate"); got != want {
		t.Fatalf("WWW-Authenticate %q", got)
	}
}

func TestProtectedResourceMetadata(t *testing.T) {
	r := chi.NewRouter()
	MountProtectedResource(r)
	req := httptest.NewRequest(http.MethodGet, OAuthProtectedResourcePath, nil)
	req.Host = "kkartifact.example"
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var doc map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["resource"] != "https://kkartifact.example/mcp" {
		t.Fatalf("resource %v", doc["resource"])
	}
}

func TestBearerToken(t *testing.T) {
	r := httptest.NewRequest("GET", "/mcp", nil)
	r.Header.Set("Authorization", "Bearer kkd_test")
	if got := bearerToken(r); got != "kkd_test" {
		t.Fatalf("got %q", got)
	}
}

func TestResolveBaseURLConfigured(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "wrong.example"
	if got := resolveBaseURL("https://kkdns.example.com", r); got != "https://kkdns.example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestResolveBaseURLFromRequest(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "kkdns.example.com:8082"
	r.Header.Set("X-Forwarded-Proto", "https")
	if got := resolveBaseURL("", r); got != "https://kkdns.example.com:8082" {
		t.Fatalf("got %q", got)
	}
}
