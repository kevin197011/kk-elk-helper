// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/httpserver"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/rbac"
	"github.com/kevin197011/kkelk/internal/store"
)

func elkCatalog() []rbac.PermDef {
	return []rbac.PermDef{
		{Code: rbac.PermUsersRead, Name: "查看用户", Group: "用户"},
		{Code: rbac.PermUsersWrite, Name: "管理用户", Group: "用户"},
		{Code: rbac.PermRolesRead, Name: "查看角色", Group: "角色"},
		{Code: rbac.PermRolesWrite, Name: "管理角色与授权", Group: "角色"},
		{Code: rbac.PermSettingsWrite, Name: "修改系统设置", Group: "系统"},
		{Code: "rules:read", Name: "查看规则", Group: "业务"},
		{Code: "rules:write", Name: "管理规则", Group: "业务"},
		{Code: "alerts:read", Name: "查看告警", Group: "业务"},
		{Code: "alerts:write", Name: "管理告警", Group: "业务"},
		{Code: "sources:read", Name: "查看数据源", Group: "业务"},
		{Code: "sources:write", Name: "管理数据源", Group: "业务"},
		{Code: "channels:read", Name: "查看渠道", Group: "业务"},
		{Code: "channels:write", Name: "管理渠道", Group: "业务"},
	}
}

func (s *Server) requireAnyPerm(w http.ResponseWriter, r *http.Request, perms ...string) bool {
	a := httpserver.ActorFrom(r.Context())
	if a == nil {
		writeErr(w, http.StatusForbidden, "permission denied")
		return false
	}
	for _, p := range perms {
		if a.HasPermission(p) {
			return true
		}
	}
	writeErr(w, http.StatusForbidden, "permission denied")
	return false
}

func (s *Server) requirePerm(w http.ResponseWriter, r *http.Request, perm string) bool {
	a := httpserver.ActorFrom(r.Context())
	if a == nil || !a.HasPermission(perm) {
		writeErr(w, http.StatusForbidden, "permission denied: "+perm)
		return false
	}
	return true
}

func (s *Server) listPermissionsCatalog(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, rbac.PermRolesRead) {
		return
	}
	writeOK(w, map[string]any{"items": elkCatalog()})
}

func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, rbac.PermRolesRead) {
		return
	}
	items, err := s.Store.ListRoles(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []store.Role{}
	}
	writeOK(w, map[string]any{"items": items})
}

func (s *Server) createRole(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, rbac.PermRolesWrite) {
		return
	}
	var body struct {
		Code        string `json:"code"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	role, err := s.Store.CreateRole(r.Context(), body.Code, body.Name, body.Description)
	if err != nil {
		if errors.Is(err, store.ErrRoleExists) {
			writeErr(w, http.StatusConflict, err.Error())
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeCreated(w, role)
}

func (s *Server) patchRole(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, rbac.PermRolesWrite) {
		return
	}
	id := chi.URLParam(r, "id")
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := s.Store.UpdateRole(r.Context(), id, body.Name, body.Description); err != nil {
		if errors.Is(err, store.ErrRoleNotFound) {
			writeErr(w, http.StatusNotFound, err.Error())
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	role, _ := s.Store.GetRole(r.Context(), id)
	writeOK(w, role)
}

func (s *Server) deleteRole(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, rbac.PermRolesWrite) {
		return
	}
	id := chi.URLParam(r, "id")
	if err := s.Store.DeleteRole(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrRoleNotFound) {
			writeErr(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, store.ErrSystemRole) {
			writeErr(w, http.StatusForbidden, err.Error())
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getRolePermissions(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, rbac.PermRolesRead) {
		return
	}
	id := chi.URLParam(r, "id")
	if _, err := s.Store.GetRole(r.Context(), id); err != nil {
		writeErr(w, http.StatusNotFound, "role not found")
		return
	}
	perms, err := s.Store.ListRolePermissions(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if perms == nil {
		perms = []string{}
	}
	writeOK(w, map[string]any{"permissions": perms})
}

func (s *Server) putRolePermissions(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, rbac.PermRolesWrite) {
		return
	}
	id := chi.URLParam(r, "id")
	var body struct {
		Permissions []string `json:"permissions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := s.Store.ReplaceRolePermissions(r.Context(), id, body.Permissions); err != nil {
		if errors.Is(err, store.ErrRoleNotFound) {
			writeErr(w, http.StatusNotFound, err.Error())
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	perms, _ := s.Store.ListRolePermissions(r.Context(), id)
	writeOK(w, map[string]any{"permissions": perms})
}
