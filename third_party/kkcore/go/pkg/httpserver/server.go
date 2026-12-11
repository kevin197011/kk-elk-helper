// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package httpserver is the shared chi process skeleton for KK consoles.
//
//	r := New(Options{Ready: store.Ping})
//	r.Route("/api/v1", func(r chi.Router) {
//		r.Use(Authenticate(iss, lookup)) // lookup nil = JWT only
//		r.With(RequireRole("operator")).Post("/docs", create)
//	})
package httpserver

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/apipath"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/apiresponse"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/bridge"
	kklog "github.com/kevin/kk-aiops/kkcore/go/pkg/log"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/otelx"
)

// Options configures New. Ready nil → /ready matches /health.
type Options struct {
	Ready func(context.Context) error
}

// New returns a chi mux with Recoverer, AccessLog, /health, /ready, and /version.
// otelhttp is added only when OTEL_ENABLED is set; otherwise the chain is unchanged.
// Do not call Use on the mux afterwards (chi forbids it once probes exist).
// Product middleware goes on With(mux, ...) or inside Route groups.
func New(opts Options) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RealIP, middleware.Recoverer)
	otelx.Use(r)
	r.Use(kklog.AccessLog)
	MountProbes(r, opts.Ready)
	bridge.MountProtectedResource(r)
	return r
}

// With returns a group so products can Use middleware after New.
// Probes on the parent mux stay public.
func With(r chi.Router, mw ...func(http.Handler) http.Handler) chi.Router {
	return r.Group(func(g chi.Router) {
		if len(mw) > 0 {
			g.Use(mw...)
		}
	})
}

// MountProbes registers GET /health, GET /ready, and GET /version on r.
func MountProbes(r chi.Router, ready func(context.Context) error) {
	r.Get(apipath.Health, Health)
	r.Get(apipath.Ready, Ready(ready))
	r.Get(apipath.Version, Version)
}

// Health is GET /health (liveness).
func Health(w http.ResponseWriter, _ *http.Request) {
	apiresponse.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Ready is GET /ready. On probe failure writes 503 NOT_READY without the
// dependency error text (may contain DSNs).
func Ready(fn func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if fn != nil {
			if err := fn(r.Context()); err != nil {
				apiresponse.WriteError(w, http.StatusServiceUnavailable, "NOT_READY", "dependency unavailable")
				return
			}
		}
		apiresponse.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
