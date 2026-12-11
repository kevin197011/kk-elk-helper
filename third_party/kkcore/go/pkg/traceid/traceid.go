// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package traceid correlates a console request from browser to access logs.
package traceid

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/crypto"
)

const (
	// Header is the canonical correlation header (FR-CORE-GO-11).
	Header = "X-Trace-ID"
	// HeaderRequestID is accepted inbound for gateways / chi leftovers.
	HeaderRequestID = "X-Request-ID"
	maxLen          = 128
	minLen          = 8
)

type ctxKey struct{}

// New returns a 32-char hex id.
func New() string {
	id := crypto.NewID()
	if id != "" {
		return id
	}
	return "00000000000000000000000000000000"
}

// Valid reports whether s is a safe inbound correlation id.
func Valid(s string) bool {
	if n := len(s); n < minLen || n > maxLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' {
			continue
		}
		return false
	}
	return true
}

// FromRequest prefers X-Trace-ID, then X-Request-ID, else generates.
func FromRequest(r *http.Request) string {
	if r == nil {
		return New()
	}
	if id := strings.TrimSpace(r.Header.Get(Header)); Valid(id) {
		return id
	}
	if id := strings.TrimSpace(r.Header.Get(HeaderRequestID)); Valid(id) {
		return id
	}
	return New()
}

// FromContext returns the request trace id, or "".
func FromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, _ := ctx.Value(ctxKey{}).(string); id != "" {
		return id
	}
	if id := middleware.GetReqID(ctx); id != "" {
		return id
	}
	return ""
}

// WithContext stores id on ctx and mirrors chi RequestIDKey.
func WithContext(ctx context.Context, id string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx = context.WithValue(ctx, ctxKey{}, id)
	return context.WithValue(ctx, middleware.RequestIDKey, id)
}

// SetHeader writes the id on the response (and exposes it to browsers).
func SetHeader(w http.ResponseWriter, id string) {
	if w == nil || id == "" {
		return
	}
	w.Header().Set(Header, id)
	w.Header().Set(HeaderRequestID, id)
	expose(w)
}

func expose(w http.ResponseWriter) {
	const key = "Access-Control-Expose-Headers"
	cur := w.Header().Get(key)
	if cur == "" {
		w.Header().Set(key, Header)
		return
	}
	if !strings.Contains(strings.ToLower(cur), strings.ToLower(Header)) {
		w.Header().Set(key, cur+", "+Header)
	}
}

// Bind honors/generates an id, stores it on the request context, and echoes headers.
func Bind(w http.ResponseWriter, r *http.Request) *http.Request {
	id := FromRequest(r)
	SetHeader(w, id)
	return r.WithContext(WithContext(r.Context(), id))
}

// Middleware binds a trace id for net/http (chi) servers.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, Bind(w, r))
	})
}

// Inject sets the outbound header from ctx, or generates one.
func Inject(req *http.Request) {
	if req == nil {
		return
	}
	if req.Header.Get(Header) != "" {
		return
	}
	id := FromContext(req.Context())
	if id == "" {
		id = New()
	}
	req.Header.Set(Header, id)
}
