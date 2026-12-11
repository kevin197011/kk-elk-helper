// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package httpserver

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/apipath"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/apiresponse"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/oidcrp"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/rbac"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/sessionjwt"
)

type claimsKey struct{}
type actorKey struct{}

// Actor is the request principal after Authenticate (session or API token).
// Product Lookup fills only the fields it uses; the rest stay zero.
type Actor struct {
	UserID          string
	Username        string
	Role            string
	ViaToken        bool
	Scopes          []string
	ActorType       string // human_ui | user_session | api_token | system
	TokenID         string
	AllowWrite      bool
	AllowDelete     bool
	ChannelIDs      []string // notify: empty = all channels
	JobPatterns     []string // deploy user job RE2
	TokenJobPattern string   // deploy token job RE2
	Permissions     []string // console RBAC codes from role_permissions (FR-CORE-GO-18)
}

func (a *Actor) IsToken() bool {
	return a != nil && (a.ViaToken || a.ActorType == "api_token")
}

func (a *Actor) HasScope(scope string) bool {
	if a == nil || !a.IsToken() {
		return true
	}
	for _, s := range a.Scopes {
		if s == scope || s == "admin" {
			return true
		}
	}
	return false
}

func (a *Actor) AllowsChannel(channelID string) bool {
	if a == nil || !a.IsToken() || len(a.ChannelIDs) == 0 {
		return true
	}
	for _, id := range a.ChannelIDs {
		if id == channelID {
			return true
		}
	}
	return false
}

// HasPermission reports whether the actor may perform need (admin role bypasses).
func (a *Actor) HasPermission(need string) bool {
	if a == nil {
		return false
	}
	return rbac.Allowed(a.Role, a.Permissions, need)
}

// Skip runs h only when public is false (or nil). Use in front of Authenticate.
func Skip(public func(*http.Request) bool, h func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if public != nil && public(r) {
				next.ServeHTTP(w, r)
				return
			}
			h(next).ServeHTTP(w, r)
		})
	}
}

// PublicPath adapts a path predicate for Skip.
func PublicPath(fn func(string) bool) func(*http.Request) bool {
	return func(r *http.Request) bool { return fn != nil && fn(r.URL.Path) }
}

// ConsolePublic is the shared probe + OIDC login + OpenAPI + SPA surface.
// Product extras (agent WS, /mcp, /metrics) stay in the product isPublic.
func ConsolePublic(path string) bool {
	switch path {
	case apipath.Health, apipath.Ready, apipath.Version, "/api/v1/health", "/api/v1/ready", "/api/v1/health/ready":
		return true
	case apipath.AuthConfig, apipath.AuthLocalLogin, apipath.AuthLogin, apipath.AuthCallback:
		return true
	case apipath.OpenAPI, "/api/docs", "/api/docs/":
		return true
	}
	if strings.HasPrefix(path, "/api/docs") {
		return true
	}
	return !strings.HasPrefix(path, "/api/")
}

// Lookup resolves a bearer token the product owns (API token table, user row).
// claims is set when the bearer is a valid session JWT; nil for API tokens.
// Non-zero status is written with apiresponse (do not write the response yourself).
// On status 0, a nil actor is filled from claims when the bearer was a JWT.
type Lookup func(ctx context.Context, r *http.Request, tok string, claims *sessionjwt.Claims) (actor *Actor, status int, msg string)

func actorFromClaims(c *sessionjwt.Claims) *Actor {
	if c == nil {
		return nil
	}
	return &Actor{UserID: c.Sub, Username: c.Username, Role: c.Role}
}

// ClaimsFrom returns session JWT claims stored by RequireJWT / Authenticate.
func ClaimsFrom(ctx context.Context) *sessionjwt.Claims {
	c, _ := ctx.Value(claimsKey{}).(*sessionjwt.Claims)
	return c
}

// ActorFrom returns the principal stored by Authenticate.
func ActorFrom(ctx context.Context) *Actor {
	a, _ := ctx.Value(actorKey{}).(*Actor)
	return a
}

// WithActor stores actor on ctx (optional auth, or product Actor mirrored for RequireRole).
func WithActor(ctx context.Context, a *Actor) context.Context {
	if a == nil {
		return ctx
	}
	return context.WithValue(ctx, actorKey{}, a)
}

func roleOf(r *http.Request) string {
	if a := ActorFrom(r.Context()); a != nil {
		return a.Role
	}
	if c := ClaimsFrom(r.Context()); c != nil {
		return c.Role
	}
	return ""
}

func statusErrorCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "BAD_REQUEST"
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusConflict:
		return "CONFLICT"
	case http.StatusTooManyRequests:
		return "RATE_LIMITED"
	case http.StatusLocked:
		return "LOCKED"
	case http.StatusServiceUnavailable:
		return "NOT_READY"
	default:
		if status >= 500 {
			return "INTERNAL"
		}
		return "UNAUTHORIZED"
	}
}

func writeAuthErr(w http.ResponseWriter, status int, msg string) {
	if msg == "" {
		msg = "unauthorized"
	}
	apiresponse.WriteError(w, status, statusErrorCode(status), msg)
}

// WriteAuthError writes the shared auth envelope. Use when the product still
// owns Lookup-equivalent logic (extra Actor fields, query tokens).
func WriteAuthError(w http.ResponseWriter, status int, msg string) {
	writeAuthErr(w, status, msg)
}

// RenewSession sets X-Session-Token when claims are past half their idle window.
// Call before the handler writes; it is a no-op for nil claims (API tokens).
func RenewSession(w http.ResponseWriter, iss *sessionjwt.Issuer, claims *sessionjwt.Claims) {
	if !iss.ShouldRenew(claims, time.Now()) {
		return
	}
	if tok, err := iss.Renew(claims); err == nil {
		w.Header().Set(sessionjwt.HeaderSessionToken, tok)
	}
}

// RequireJWT accepts a session JWT only (LooksLikeJWT). API tokens stay in
// Authenticate+Lookup. Missing/invalid → 401 UNAUTHORIZED.
func RequireJWT(iss *sessionjwt.Issuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if iss == nil {
				writeAuthErr(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			tok := sessionjwt.BearerToken(r)
			if tok == "" || !sessionjwt.LooksLikeJWT(tok) {
				writeAuthErr(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			claims, err := iss.Parse(tok)
			if err != nil {
				writeAuthErr(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			RenewSession(w, iss, claims)
			ctx := context.WithValue(r.Context(), claimsKey{}, claims)
			ctx = context.WithValue(ctx, actorKey{}, actorFromClaims(claims))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Authenticate parses a session JWT when the bearer looks like one, then calls
// lookup for API tokens / user load. lookup nil → JWT-only (same as RequireJWT).
func Authenticate(iss *sessionjwt.Issuer, lookup Lookup) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if iss == nil {
				writeAuthErr(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			tok := sessionjwt.BearerToken(r)
			if tok == "" {
				writeAuthErr(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			var claims *sessionjwt.Claims
			if sessionjwt.LooksLikeJWT(tok) {
				parsed, err := iss.Parse(tok)
				if err != nil {
					writeAuthErr(w, http.StatusUnauthorized, "unauthorized")
					return
				}
				claims = parsed
			}
			if lookup == nil {
				if claims == nil {
					writeAuthErr(w, http.StatusUnauthorized, "unauthorized")
					return
				}
				RenewSession(w, iss, claims)
				ctx := context.WithValue(r.Context(), claimsKey{}, claims)
				ctx = context.WithValue(ctx, actorKey{}, actorFromClaims(claims))
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
			actor, status, msg := lookup(r.Context(), r, tok, claims)
			if status != 0 {
				writeAuthErr(w, status, msg)
				return
			}
			if actor == nil {
				actor = actorFromClaims(claims)
			}
			if actor == nil {
				writeAuthErr(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			ctx := r.Context()
			if claims != nil {
				if !actor.IsToken() {
					RenewSession(w, iss, claims)
				}
				ctx = context.WithValue(ctx, claimsKey{}, claims)
			}
			ctx = context.WithValue(ctx, actorKey{}, actor)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole allows callers whose Actor (or JWT) role is at least min.
func RequireRole(min string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !oidcrp.RoleAtLeast(roleOf(r), min) {
				writeAuthErr(w, http.StatusForbidden, "forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
