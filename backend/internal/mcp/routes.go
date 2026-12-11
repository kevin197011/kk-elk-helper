// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package mcp

import "github.com/kevin/kk-aiops/kkcore/go/pkg/catalog"

// Routes mirrors auth-protected REST (FR-MCP-01/04).
// Excludes public login/OIDC, health/docs, and OpenAPI JSON (served as kkelk_openapi).
func Routes() []catalog.Route {
	return []catalog.Route{
		catalog.R("GET", "/api/v1/auth/me", "Current user"),
		catalog.R("POST", "/api/v1/auth/logout", "Logout"),
		catalog.R("POST", "/api/v1/auth/change-password", "Change local user password"),
		catalog.R("PUT", "/api/v1/auth/password", "Change local user password (legacy path)"),

		catalog.R("GET", "/api/v1/rules", "List rules"),
		catalog.R("GET", "/api/v1/rules/export", "Export rules"),
		catalog.R("POST", "/api/v1/rules", "Create rule"),
		catalog.R("POST", "/api/v1/rules/test", "Test rule query"),
		catalog.R("POST", "/api/v1/rules/import", "Import rules"),
		catalog.R("POST", "/api/v1/rules/batch-delete", "Batch delete rules"),
		catalog.R("GET", "/api/v1/rules/{id}", "Get rule"),
		catalog.R("PUT", "/api/v1/rules/{id}", "Update rule"),
		catalog.R("DELETE", "/api/v1/rules/{id}", "Delete rule"),
		catalog.R("POST", "/api/v1/rules/{id}/toggle", "Toggle rule"),
		catalog.R("POST", "/api/v1/rules/{id}/clone", "Clone rule"),

		catalog.R("GET", "/api/v1/alerts", "List alerts"),
		catalog.R("GET", "/api/v1/alerts/stats", "Alert stats"),
		catalog.R("GET", "/api/v1/alerts/rule-stats", "Alert stats by rule"),
		catalog.R("GET", "/api/v1/alerts/rule-timeseries", "Alert timeseries by rule"),
		catalog.R("GET", "/api/v1/alerts/{id}", "Get alert"),
		catalog.R("DELETE", "/api/v1/alerts/{id}", "Delete alert"),
		catalog.R("POST", "/api/v1/alerts/batch-delete", "Batch delete alerts"),

		catalog.R("GET", "/api/v1/status", "Service status"),

		catalog.R("GET", "/api/v1/es-configs", "List Elasticsearch configs"),
		catalog.R("POST", "/api/v1/es-configs", "Create Elasticsearch config"),
		catalog.R("GET", "/api/v1/es-configs/{id}", "Get Elasticsearch config"),
		catalog.R("PUT", "/api/v1/es-configs/{id}", "Update Elasticsearch config"),
		catalog.R("DELETE", "/api/v1/es-configs/{id}", "Delete Elasticsearch config"),
		catalog.R("POST", "/api/v1/es-configs/{id}/test", "Test Elasticsearch config"),
		catalog.R("POST", "/api/v1/es-configs/{id}/set-default", "Set default Elasticsearch config"),

		catalog.R("GET", "/api/v1/channels", "List notification channels"),
		catalog.R("POST", "/api/v1/channels", "Create notification channel"),
		catalog.R("GET", "/api/v1/channels/{id}", "Get notification channel"),
		catalog.R("PUT", "/api/v1/channels/{id}", "Update notification channel"),
		catalog.R("DELETE", "/api/v1/channels/{id}", "Delete notification channel"),
		catalog.R("POST", "/api/v1/channels/{id}/test", "Test notification channel webhook"),
		catalog.R("POST", "/api/v1/channels/{id}/set-default", "Set default notification channel"),

		catalog.R("GET", "/api/v1/system-config/cleanup", "Get cleanup config"),
		catalog.R("PUT", "/api/v1/system-config/cleanup", "Update cleanup config"),
		catalog.R("POST", "/api/v1/system-config/cleanup/manual", "Run cleanup now"),

		catalog.R("GET", "/api/v1/users", "List users"),
		catalog.R("POST", "/api/v1/users", "Create user"),
		catalog.R("GET", "/api/v1/users/{id}", "Get user"),
		catalog.R("PUT", "/api/v1/users/{id}", "Update user"),
		catalog.R("DELETE", "/api/v1/users/{id}", "Delete user"),
		catalog.R("POST", "/api/v1/users/{id}/reset-password", "Reset user password"),
		catalog.R("GET", "/api/v1/permissions", "List permission catalog"),
		catalog.R("GET", "/api/v1/roles", "List roles"),
		catalog.R("POST", "/api/v1/roles", "Create role"),
		catalog.R("PATCH", "/api/v1/roles/{id}", "Update role"),
		catalog.R("DELETE", "/api/v1/roles/{id}", "Delete role"),
		catalog.R("GET", "/api/v1/roles/{id}/permissions", "Get role permissions"),
		catalog.R("PUT", "/api/v1/roles/{id}/permissions", "Replace role permissions"),

		catalog.R("GET", "/api/v1/sso/providers", "List SSO providers"),
		catalog.R("POST", "/api/v1/sso/providers", "Create SSO provider"),
		catalog.R("PUT", "/api/v1/sso/providers/{id}", "Update SSO provider"),
		catalog.R("POST", "/api/v1/sso/providers/{id}/toggle", "Toggle SSO provider"),
		catalog.R("DELETE", "/api/v1/sso/providers/{id}", "Delete SSO provider"),
	}
}
