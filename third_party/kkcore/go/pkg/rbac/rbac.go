// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package rbac is the shared console permission model (resource:action).
package rbac

// Built-in role codes (also seeded as is_system roles).
const (
	CodeAdmin    = "admin"
	CodeOperator = "operator"
	CodeViewer   = "viewer"
	PermAll      = "*"
)

// Common permission codes used across consoles.
const (
	PermUsersRead     = "users:read"
	PermUsersWrite    = "users:write"
	PermRolesRead     = "roles:read"
	PermRolesWrite    = "roles:write"
	PermTokensRead    = "tokens:read"
	PermTokensWrite   = "tokens:write"
	PermSettingsWrite = "settings:write"
	PermAuditsRead    = "audits:read"
	PermJobsRead      = "jobs:read"
	PermJobsWrite     = "jobs:write"
	PermHostsWrite    = "hosts:write"
)

// PermDef is one entry in a product permission catalog (for授权管理 UI).
type PermDef struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Group string `json:"group"`
}

// ConsoleCatalog is the default permission list for KK control consoles.
func ConsoleCatalog() []PermDef {
	return []PermDef{
		{Code: PermUsersRead, Name: "查看用户", Group: "用户"},
		{Code: PermUsersWrite, Name: "管理用户", Group: "用户"},
		{Code: PermRolesRead, Name: "查看角色", Group: "角色"},
		{Code: PermRolesWrite, Name: "管理角色与授权", Group: "角色"},
		{Code: PermTokensRead, Name: "查看令牌", Group: "令牌"},
		{Code: PermTokensWrite, Name: "管理令牌", Group: "令牌"},
		{Code: PermSettingsWrite, Name: "修改系统设置", Group: "系统"},
		{Code: PermAuditsRead, Name: "查看审计", Group: "系统"},
		{Code: PermJobsRead, Name: "查看任务/部署", Group: "业务"},
		{Code: PermJobsWrite, Name: "执行与修改任务", Group: "业务"},
		{Code: PermHostsWrite, Name: "管理主机", Group: "业务"},
	}
}

// Allowed reports whether roleCode may perform need given granted codes.
// Built-in admin always passes. Wildcard "*" grants everything.
func Allowed(roleCode string, granted []string, need string) bool {
	if roleCode == CodeAdmin {
		return true
	}
	if need == "" {
		return true
	}
	for _, g := range granted {
		if g == PermAll || g == need {
			return true
		}
	}
	return false
}

// DefaultGrants returns seed permissions for a built-in role code.
func DefaultGrants(roleCode string) []string {
	switch roleCode {
	case CodeAdmin:
		return []string{PermAll}
	case CodeOperator:
		return []string{
			PermJobsRead, PermJobsWrite,
			PermHostsWrite,
		}
	case CodeViewer:
		return []string{
			PermJobsRead,
		}
	default:
		return nil
	}
}

// RevokedGrants are console permissions a built-in role must not keep.
// Products delete these rows on startup so an old seed matches DefaultGrants.
// Checking them again in 授权管理 does not stick past the next process start.
// Custom roles are left alone.
func RevokedGrants(roleCode string) []string {
	switch roleCode {
	case CodeOperator:
		return []string{PermUsersRead, PermRolesRead, PermAuditsRead, PermTokensRead}
	case CodeViewer:
		return []string{PermUsersRead, PermRolesRead, PermAuditsRead, PermTokensRead}
	default:
		return nil
	}
}

// SystemRoles is the seed set for roles table.
func SystemRoles() []struct{ Code, Name, Desc string } {
	return []struct{ Code, Name, Desc string }{
		{CodeAdmin, "管理员", "全部权限"},
		{CodeOperator, "运维", "可写业务，不能查看用户、角色、审计、令牌"},
		{CodeViewer, "只读", "只读业务，不能查看用户、角色、审计、令牌"},
	}
}
