// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package api

import (
	"fmt"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/httpserver"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/oidcrp"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/ratelimit"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/service/auth"
	"github.com/kevin197011/kkelk/internal/service/sso"
)

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if s.loginLim != nil && !s.loginLim.Allow(ratelimit.LoginKey(req.Username)) {
		writeErr(w, http.StatusTooManyRequests, ratelimit.Message)
		return
	}
	token, user, err := s.Auth.Login(req.Username, req.Password)
	if err != nil {
		switch err {
		case auth.ErrInvalidCredentials:
			writeErr(w, http.StatusUnauthorized, "invalid username or password")
		case auth.ErrUserDisabled:
			writeErr(w, http.StatusForbidden, "user is disabled")
		case auth.ErrSSOOnlyLogin:
			writeErr(w, http.StatusForbidden, "this account uses SSO login; password login is not available")
		default:
			writeErr(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	user.Password = ""
	user.FillAuthType()
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user, "expires_at": "24h"})
}

func (s *Server) logout(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	user, err := s.Auth.GetUserByID(actorID(r))
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	user.Password = ""
	user.FillAuthType()
	perms := httpserver.ActorFrom(r.Context()).Permissions
	if len(perms) == 0 {
		perms, _ = s.Store.PermissionsForRoleCode(r.Context(), string(user.Role))
	}
	writeOK(w, map[string]any{
		"id": user.ID, "username": user.Username, "email": user.Email,
		"role": user.Role, "enabled": user.Enabled, "auth_type": user.AuthType,
		"auth_source": user.AuthSource, "created_at": user.CreatedAt, "updated_at": user.UpdatedAt,
		"last_login_at": user.LastLoginAt, "permissions": perms,
	})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CurrentPassword string `json:"current_password"`
		OldPassword     string `json:"old_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	old := req.CurrentPassword
	if old == "" {
		old = req.OldPassword
	}
	if err := s.Auth.UpdatePassword(actorID(r), old, req.NewPassword); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) listPublicSSO(w http.ResponseWriter, _ *http.Request) {
	list, err := s.SSO.ListProviders()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeItems(w, list)
}

func oidcStateCookie(id uint) string { return fmt.Sprintf("kkelk_oidc_state_%d", id) }

func (s *Server) oidcLogin(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid provider id")
		return
	}
	state, err := sso.GenerateState()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	authURL, err := s.SSO.BuildOIDCAuthURL(r.Context(), id, state)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{Name: oidcStateCookie(id), Value: state, Path: "/", MaxAge: 600, HttpOnly: true, Secure: secure})
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (s *Server) oidcCallback(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		http.Redirect(w, r, "/login?error=oidc", http.StatusFound)
		return
	}
	base := frontendBase(r, s.Cfg.BaseURL)
	if errStr := r.URL.Query().Get("error"); errStr != "" {
		http.Redirect(w, r, base+"/login?error="+urlQuery(errStr), http.StatusFound)
		return
	}
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	if code == "" || state == "" {
		http.Redirect(w, r, base+"/login?error=oidc", http.StatusFound)
		return
	}
	if c, _ := r.Cookie(oidcStateCookie(id)); c != nil && c.Value != "" && c.Value != state {
		http.Redirect(w, r, base+"/login?error=oidc", http.StatusFound)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: oidcStateCookie(id), Path: "/", MaxAge: -1})
	result, err := s.SSO.ExchangeOIDC(r.Context(), id, code, state)
	if err != nil {
		http.Redirect(w, r, base+"/login?error=oidc", http.StatusFound)
		return
	}
	role := sso.ResolveLocalRole(result.Sub, result.Roles)
	user, err := s.Auth.FindOrCreateSSOUser(result.Username, fmt.Sprintf("oidc:%d", id), role)
	if err != nil {
		http.Redirect(w, r, base+"/login?error=disabled", http.StatusFound)
		return
	}
	token, err := s.Auth.IssueSessionToken(user)
	if err != nil {
		slog.Error("SSO issue token failed", "error", err)
		http.Redirect(w, r, base+"/login?error=oidc", http.StatusFound)
		return
	}
	http.Redirect(w, r, oidcrp.TokenRedirect(token, base+"/sso-callback"), http.StatusFound)
}

func urlQuery(s string) string {
	return strings.ReplaceAll(s, " ", "+")
}

func redactUser(u *models.User) *models.User {
	if u == nil {
		return nil
	}
	u.Password = ""
	u.FillAuthType()
	return u
}
