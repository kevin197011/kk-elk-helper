// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package apipath defines KK platform REST URL conventions (see docs/API.md).
package apipath

const (
	V1Prefix           = "/api/v1"
	OpenAPI            = V1Prefix + "/openapi.json"
	AuthConfig         = V1Prefix + "/auth/config"
	AuthLocalLogin     = V1Prefix + "/auth/local/login"
	AuthLogin          = V1Prefix + "/auth/login"
	AuthCallback       = V1Prefix + "/auth/callback"
	AuthLogout         = V1Prefix + "/auth/logout"
	AuthChangePassword = V1Prefix + "/auth/change-password"
	AuthMe             = V1Prefix + "/auth/me"
	Health             = "/health"
	Ready              = "/ready"
	Version            = "/version"
)
