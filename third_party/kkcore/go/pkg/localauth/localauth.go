// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package localauth is the shared local-password contract for KK RPs
// (POST /api/v1/auth/change-password). Product handlers still load/update
// the user row; this package owns parse, session-only, and SSO reject.
package localauth

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/apiresponse"
)

const (
	TypeLocal = "local"
	TypeOIDC  = "oidc"

	MinPasswordLen = 6

	// SSOHint is the 400 body when an OIDC user tries to change password here.
	SSOHint = "this account uses SSO; change the password at the identity provider (e.g. KKSSO)"
)

// Error is an HTTP-shaped validation/guard failure. Products map it onto
// their own WriteError / writeErr helpers.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// Write sends the guard failure via the shared error envelope (includes trace_id).
func Write(w http.ResponseWriter, err *Error) {
	if err == nil {
		return
	}
	apiresponse.WriteError(w, err.Status, err.Code, err.Message)
}

func errBad(msg string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "BAD_REQUEST", Message: msg}
}

// IsLocal reports a local-password account. Empty auth_type is local (legacy).
// Any oidc_sub means SSO even if auth_type was left blank.
func IsLocal(authType, oidcSub string) bool {
	if strings.TrimSpace(oidcSub) != "" {
		return false
	}
	t := strings.TrimSpace(authType)
	return t == "" || t == TypeLocal
}

// RejectToken forbids API-token actors (session JWT only).
func RejectToken(viaToken bool) *Error {
	if viaToken {
		return &Error{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "session required"}
	}
	return nil
}

// RejectSSO forbids change-password for OIDC accounts.
func RejectSSO(authType, oidcSub string) *Error {
	if IsLocal(authType, oidcSub) {
		return nil
	}
	return errBad(SSOHint)
}

// Validate trims the new password and checks required + min length.
func Validate(current, newPassword string) (cur, newPw string, err *Error) {
	cur = current
	newPw = strings.TrimSpace(newPassword)
	if cur == "" || newPw == "" {
		return "", "", errBad("current and new password required")
	}
	if len(newPw) < MinPasswordLen {
		return "", "", errBad("new password min length 6")
	}
	return cur, newPw, nil
}

// ParseRequest decodes {current_password, new_password} from the body.
func ParseRequest(r *http.Request) (current, newPassword string, err *Error) {
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if r == nil || r.Body == nil {
		return "", "", errBad("invalid json")
	}
	if decErr := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); decErr != nil {
		return "", "", errBad("invalid json")
	}
	return Validate(body.CurrentPassword, body.NewPassword)
}
