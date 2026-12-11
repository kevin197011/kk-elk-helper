// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/httpserver"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/otelx"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/ratelimit"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/sessionjwt"
	"github.com/kevin197011/kkelk/internal/authctx"
	"github.com/kevin197011/kkelk/internal/config"
	"github.com/kevin197011/kkelk/internal/service/alert"
	"github.com/kevin197011/kkelk/internal/service/auth"
	"github.com/kevin197011/kkelk/internal/service/channel"
	es_config "github.com/kevin197011/kkelk/internal/service/esconfig"
	"github.com/kevin197011/kkelk/internal/service/query"
	"github.com/kevin197011/kkelk/internal/service/rule"
	"github.com/kevin197011/kkelk/internal/service/sso"
	system_config "github.com/kevin197011/kkelk/internal/service/systemconfig"
	"github.com/kevin197011/kkelk/internal/store"
)

type Server struct {
	Cfg      *config.Config
	Store    *store.Store
	Auth     *auth.Service
	SSO      *sso.Service
	Rules    *rule.Service
	Alerts   *alert.Service
	ES       *es_config.Service
	Channels *channel.Service
	System   *system_config.Service
	Query    *query.Service
	Static   http.Handler
	MCP      http.Handler
	loginLim *ratelimit.Limiter
}

func (s *Server) Handler() http.Handler {
	if s.loginLim == nil {
		s.loginLim = ratelimit.NewLogin()
	}
	r := httpserver.New(httpserver.Options{Ready: s.Store.Ping})
	r.Get("/api/docs", swaggerUI)
	r.Get("/api/docs/", swaggerUI)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/openapi.json", s.openAPI)
		r.Post("/auth/login", s.login)
		r.Post("/auth/local/login", s.login)
		r.Get("/auth/sso/providers", s.listPublicSSO)
		r.Get("/auth/sso/oidc/{id}/login", s.oidcLogin)
		r.Get("/auth/sso/oidc/{id}/callback", s.oidcCallback)

		r.Group(func(r chi.Router) {
			r.Use(s.authMW)
			r.Post("/auth/logout", s.logout)
			r.Get("/auth/me", s.me)
			r.Post("/auth/change-password", s.changePassword)
			r.Put("/auth/password", s.changePassword)

			r.Get("/rules", s.listRules)
			r.Get("/rules/export", s.exportRules)
			r.With(s.requireWrite).Post("/rules", s.createRule)
			r.With(s.requireWrite).Post("/rules/test", s.testRule)
			r.With(s.requireWrite).Post("/rules/import", s.importRules)
			r.With(s.requireWrite).Post("/rules/batch-delete", s.batchDeleteRules)
			r.Get("/rules/{id}", s.getRule)
			r.With(s.requireWrite).Put("/rules/{id}", s.updateRule)
			r.With(s.requireWrite).Delete("/rules/{id}", s.deleteRule)
			r.With(s.requireWrite).Post("/rules/{id}/toggle", s.toggleRule)
			r.With(s.requireWrite).Post("/rules/{id}/clone", s.cloneRule)

			r.Get("/alerts", s.listAlerts)
			r.Get("/alerts/stats", s.alertStats)
			r.Get("/alerts/rule-stats", s.ruleAlertStats)
			r.Get("/alerts/rule-timeseries", s.ruleTimeSeries)
			r.Get("/alerts/{id}", s.getAlert)
			r.With(s.requireWrite).Delete("/alerts/{id}", s.deleteAlert)
			r.With(s.requireWrite).Post("/alerts/batch-delete", s.batchDeleteAlerts)

			r.Get("/status", s.status)

			r.Get("/es-configs", s.listES)
			r.With(s.requireWrite).Post("/es-configs", s.createES)
			r.Get("/es-configs/{id}", s.getES)
			r.With(s.requireWrite).Put("/es-configs/{id}", s.updateES)
			r.With(s.requireWrite).Delete("/es-configs/{id}", s.deleteES)
			r.With(s.requireWrite).Post("/es-configs/{id}/test", s.testES)
			r.With(s.requireWrite).Post("/es-configs/{id}/set-default", s.defaultES)

			r.Get("/channels", s.listChannels)
			r.With(s.requireWrite).Post("/channels", s.createChannel)
			r.Get("/channels/{id}", s.getChannel)
			r.With(s.requireWrite).Put("/channels/{id}", s.updateChannel)
			r.With(s.requireWrite).Delete("/channels/{id}", s.deleteChannel)
			r.With(s.requireWrite).Post("/channels/{id}/test", s.testChannel)
			r.With(s.requireWrite).Post("/channels/{id}/set-default", s.defaultChannel)

			r.Get("/system-config/cleanup", s.getCleanup)
			r.With(httpserver.RequireRole("admin")).Put("/system-config/cleanup", s.putCleanup)
			otelx.Routes(r.With(httpserver.RequireRole("admin")))
			r.With(httpserver.RequireRole("admin")).Post("/system-config/cleanup/manual", s.manualCleanup)

			r.Get("/permissions", s.listPermissionsCatalog)
			r.Get("/roles", s.listRoles)
			r.Post("/roles", s.createRole)
			r.Patch("/roles/{id}", s.patchRole)
			r.Delete("/roles/{id}", s.deleteRole)
			r.Get("/roles/{id}/permissions", s.getRolePermissions)
			r.Put("/roles/{id}/permissions", s.putRolePermissions)

			r.Get("/users", s.listUsers)
			r.Post("/users", s.createUser)
			r.Get("/users/{id}", s.getUser)
			r.Put("/users/{id}", s.updateUser)
			r.Delete("/users/{id}", s.deleteUser)
			r.Post("/users/{id}/reset-password", s.resetPassword)

			r.Group(func(r chi.Router) {
				r.Use(httpserver.RequireRole("admin"))
				r.Get("/sso/providers", s.listAdminSSO)
				r.Post("/sso/providers", s.createSSO)
				r.Put("/sso/providers/{id}", s.updateSSO)
				r.Post("/sso/providers/{id}/toggle", s.toggleSSO)
				r.Delete("/sso/providers/{id}", s.deleteSSO)
			})
		})
	})

	if s.MCP != nil {
		r.Mount("/mcp", s.MCP)
	}

	if s.Static != nil {
		r.NotFound(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				writeErr(w, http.StatusNotFound, "not found")
				return
			}
			s.Static.ServeHTTP(w, r)
		})
	}
	return r
}

func (s *Server) lookup(ctx context.Context, _ *http.Request, _ string, claims *sessionjwt.Claims) (*httpserver.Actor, int, string) {
	if claims == nil {
		return nil, http.StatusUnauthorized, "unauthorized"
	}
	uid := auth.UserIDFromClaims(claims)
	user, err := s.Auth.GetUserByID(uid)
	if err != nil || user == nil || !user.Enabled {
		return nil, http.StatusUnauthorized, "unauthorized"
	}
	role := string(user.Role)
	perms, _ := s.Store.PermissionsForRoleCode(ctx, role)
	return &httpserver.Actor{
		UserID: strconv.FormatUint(uint64(user.ID), 10), Username: user.Username, Role: role,
		ActorType: "user_session", Permissions: perms,
	}, 0, ""
}

func (s *Server) authMW(next http.Handler) http.Handler {
	return httpserver.Authenticate(s.Auth.JWT, s.lookup)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := httpserver.ActorFrom(r.Context())
		id, _ := strconv.ParseUint(a.UserID, 10, 64)
		ctx := authctx.With(r.Context(), &authctx.Actor{UserID: uint(id), Username: a.Username, Role: a.Role})
		next.ServeHTTP(w, r.WithContext(ctx))
	}))
}

func (s *Server) requireWrite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := authctx.Get(r.Context())
		if a == nil || !authctx.CanWrite(a.Role) {
			writeErr(w, http.StatusForbidden, "operator required")
			return
		}
		next.ServeHTTP(w, r)
	})
}
