// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package i18n

// English display for English API source messages (FR-CORE-GO-19).
// Handlers keep English literals; Message(LangEN, …) looks up here.
func init() {
	for src, en := range enAPIMessages {
		RegisterMessage(LangEN, src, en)
	}
	for code, en := range enAPICodes {
		RegisterCode(LangEN, code, en)
	}
}

var enAPICodes = map[string]string{
	"UNAUTHORIZED":        "Unauthorized",
	"FORBIDDEN":           "Forbidden",
	"NOT_FOUND":           "Not found",
	"BAD_REQUEST":         "Bad request",
	"CONFLICT":            "Conflict",
	"INTERNAL":            "Internal server error",
	"VALIDATION":          "Validation failed",
	"RATE_LIMITED":        "Too many requests",
	"USER_EXISTS":         "Username already taken",
	"INVALID_CREDENTIALS": "Invalid credentials",
}

var enAPIMessages = map[string]string{
	"unauthorized":                             "Unauthorized",
	"forbidden":                                "Forbidden",
	"admin required":                           "Admin required",
	"permission denied":                        "Permission denied",
	"invalid json":                             "Invalid JSON",
	"invalid role":                             "Invalid role",
	"invalid credentials":                      "Invalid credentials",
	"invalid request":                          "Invalid request",
	"invalid verification code":                "Invalid verification code",
	"invalid password or code":                 "Invalid password or code",
	"invalid namespace":                        "Invalid namespace",
	"current password incorrect":               "Current password is incorrect",
	"password min length 6":                    "Password must be at least 6 characters",
	"username already taken":                   "Username already taken",
	"user not found":                           "User not found",
	"too many requests":                        "Too many requests",
	"please sign in again":                     "Please sign in again",
	"session busy":                             "Session is busy",
	"title required":                           "Title is required",
	"space required":                           "Space is required",
	"space not found":                          "Space not found",
	"space name required":                      "Space name is required",
	"space slug already taken":                 "Space slug already taken",
	"role must be admin, operator, or viewer":  "Role must be admin, operator, or viewer",
	"space role cannot exceed global role":     "Space role cannot exceed the global role",
	"token role cannot exceed bound user":      "Token role cannot exceed the bound user",
	"must keep at least one enabled admin":     "Must keep at least one enabled admin",
	"remote record changed; refresh and retry": "Remote record changed; refresh and retry",
	"platform admin required":                  "Platform admin required",
	"tenant id required":                       "Tenant id required",
	"tenant id does not match the login token": "Tenant id does not match the login token",
	"this account uses SSO; change the password at the identity provider (e.g. KKSSO)": "This account uses SSO; change the password at the identity provider (e.g. KKSSO)",
	"SSO users must change password at the identity provider":                          "SSO users must change password at the identity provider",
	"SSO accounts cannot delete projects":                                              "SSO accounts cannot delete projects",
	"SSO accounts cannot view audits":                                                  "SSO accounts cannot view audits",
	"API token is not allowed to write":                                                "API token is not allowed to write",
	"file required":                                                                    "File is required",
	"file is empty":                                                                    "File is empty",
	"file exceeds 2MB":                                                                 "File exceeds 2MB",
	"configure LLM in Settings first":                                                  "Configure LLM in Settings first",
}
