// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/sessionjwt"
)

func TestRequireJWT(t *testing.T) {
	iss := sessionjwt.New("test-secret-32-bytes-minimum!!", 0, "t")
	tok, err := iss.Issue("u1", "alice", "admin")
	if err != nil {
		t.Fatal(err)
	}

	h := RequireJWT(iss)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := ClaimsFrom(r.Context())
		if c == nil || c.Sub != "u1" || c.Role != "admin" {
			t.Errorf("claims %#v", c)
		}
		if a := ActorFrom(r.Context()); a == nil || a.UserID != "u1" {
			t.Errorf("actor %#v", a)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer kknow_api_notjwt")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("api token: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("jwt: %d %s", rec.Code, rec.Body.String())
	}
}

func TestRequireRole(t *testing.T) {
	iss := sessionjwt.New("test-secret-32-bytes-minimum!!", 0, "t")
	viewer, err := iss.Issue("u2", "bob", "viewer")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := iss.Issue("u1", "alice", "admin")
	if err != nil {
		t.Fatal(err)
	}

	h := RequireJWT(iss)(RequireRole("operator")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+viewer)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("viewer: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+admin)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("admin: %d %s", rec.Code, rec.Body.String())
	}
}

func TestAuthenticateLookup(t *testing.T) {
	iss := sessionjwt.New("test-secret-32-bytes-minimum!!", 0, "t")
	lookup := func(_ context.Context, _ *http.Request, tok string, claims *sessionjwt.Claims) (*Actor, int, string) {
		if tok == "kknow_api_ok" {
			return &Actor{UserID: "tok", Role: "operator", ViaToken: true}, 0, ""
		}
		if claims != nil {
			return &Actor{UserID: claims.Sub, Role: claims.Role}, 0, ""
		}
		return nil, http.StatusUnauthorized, "unauthorized"
	}
	h := Authenticate(iss, lookup)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := ActorFrom(r.Context())
		if a == nil {
			t.Error("missing actor")
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer kknow_api_ok")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("api token: %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer kknow_api_nope")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad api: %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"error_code":"UNAUTHORIZED"`) {
		t.Fatalf("envelope %s", rec.Body.String())
	}

	deny := Authenticate(iss, func(_ context.Context, _ *http.Request, _ string, _ *sessionjwt.Claims) (*Actor, int, string) {
		return nil, http.StatusForbidden, "disabled"
	})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("should not run")
	}))
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer kknow_api_ok")
	deny.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"error_code":"FORBIDDEN"`) {
		t.Fatalf("forbidden: %d %s", rec.Code, rec.Body.String())
	}

	tok, err := iss.Issue("u1", "alice", "admin")
	if err != nil {
		t.Fatal(err)
	}
	fill := Authenticate(iss, func(_ context.Context, _ *http.Request, _ string, _ *sessionjwt.Claims) (*Actor, int, string) {
		return nil, 0, "" // validate-only
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := ActorFrom(r.Context())
		if a == nil || a.UserID != "u1" || a.Role != "admin" {
			t.Errorf("filled actor %#v", a)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	fill.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("jwt fill: %d %s", rec.Code, rec.Body.String())
	}
}

func TestSkipAndConsolePublic(t *testing.T) {
	iss := sessionjwt.New("test-secret-32-bytes-minimum!!", 0, "t")
	inner := Authenticate(iss, nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	h := Skip(PublicPath(ConsolePublic), func(http.Handler) http.Handler { return inner })(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusTeapot {
		t.Fatalf("public health: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("protected: %d", rec.Code)
	}

	if !ConsolePublic("/ready") || !ConsolePublic("/version") || ConsolePublic("/api/v1/users") {
		t.Fatal("ConsolePublic")
	}
}

func TestActorHelpers(t *testing.T) {
	if (&Actor{ViaToken: true, ChannelIDs: []string{"a"}}).AllowsChannel("b") {
		t.Fatal("bound channel")
	}
	if !(&Actor{ViaToken: true, Scopes: []string{"notify"}}).HasScope("notify") {
		t.Fatal("scope")
	}
	if !(&Actor{ActorType: "api_token"}).IsToken() {
		t.Fatal("actor type")
	}
}

func TestWithActor(t *testing.T) {
	ctx := WithActor(context.Background(), &Actor{UserID: "u1", Role: "admin"})
	a := ActorFrom(ctx)
	if a == nil || a.UserID != "u1" {
		t.Fatalf("actor %#v", a)
	}
}

func TestAuthenticateJWTOnly(t *testing.T) {
	iss := sessionjwt.New("test-secret-32-bytes-minimum!!", 0, "t")
	tok, err := iss.Issue("u1", "alice", "viewer")
	if err != nil {
		t.Fatal(err)
	}
	h := Authenticate(iss, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a := ActorFrom(r.Context()); a == nil || a.Role != "viewer" {
			t.Errorf("actor %#v", a)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("jwt-only: %d", rec.Code)
	}
}

func TestSessionRenewHeader(t *testing.T) {
	iss := sessionjwt.New("test-secret-32-bytes-minimum!!", time.Hour, "t")
	fresh, _ := iss.Issue("u1", "alice", "admin")
	c, _ := iss.Parse(fresh)
	// Craft a near-expiry token by signing claims directly.
	c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(10 * time.Minute))
	stale, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte("test-secret-32-bytes-minimum!!"))
	if err != nil {
		t.Fatal(err)
	}

	call := func(mw func(http.Handler) http.Handler, tok string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })).ServeHTTP(rec, req)
		return rec
	}

	if rec := call(RequireJWT(iss), fresh); rec.Header().Get(sessionjwt.HeaderSessionToken) != "" {
		t.Fatal("fresh token must not renew")
	}
	for name, mw := range map[string]func(http.Handler) http.Handler{
		"RequireJWT":   RequireJWT(iss),
		"Authenticate": Authenticate(iss, nil),
	} {
		rec := call(mw, stale)
		next := rec.Header().Get(sessionjwt.HeaderSessionToken)
		if next == "" {
			t.Fatalf("%s: stale token must renew", name)
		}
		if _, err := iss.Parse(next); err != nil {
			t.Fatalf("%s: renewed token invalid: %v", name, err)
		}
	}

	apiLookup := func(_ context.Context, _ *http.Request, _ string, _ *sessionjwt.Claims) (*Actor, int, string) {
		return &Actor{UserID: "t", ViaToken: true}, 0, ""
	}
	if rec := call(Authenticate(iss, apiLookup), stale); rec.Header().Get(sessionjwt.HeaderSessionToken) != "" {
		t.Fatal("token actor must not get X-Session-Token")
	}
}
