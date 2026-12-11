// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package apiresponse defines the shared JSON API envelope for kk-* services.
package apiresponse

import (
	"encoding/json"
	"net/http"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/i18n"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/traceid"
)

// FieldError is a single field-level validation error.
type FieldError struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// ErrorBody is the standard API error envelope.
type ErrorBody struct {
	ErrorCode   string       `json:"error_code"`
	Message     string       `json:"message"`
	TraceID     string       `json:"trace_id,omitempty"`
	FieldErrors []FieldError `json:"field_errors,omitempty"`
	Remote      any          `json:"remote,omitempty"`
	Local       any          `json:"local,omitempty"`
}

func attachTrace(w http.ResponseWriter, body *ErrorBody) {
	if id := w.Header().Get(traceid.Header); id != "" {
		body.TraceID = id
	}
}

// WriteJSON writes a JSON response with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes a standard JSON error response.
// Message is localized from Accept-Language when AccessLog/i18n.Bind ran (FR-CORE-GO-19).
func WriteError(w http.ResponseWriter, status int, code, msg string, fields ...FieldError) {
	lang := i18n.LangFromWriter(w)
	body := ErrorBody{ErrorCode: code, Message: i18n.Message(lang, code, msg)}
	if len(fields) > 0 {
		body.FieldErrors = fields
	}
	attachTrace(w, &body)
	WriteJSON(w, status, body)
}

// WriteConflict writes a 409 conflict response with remote/local payloads.
func WriteConflict(w http.ResponseWriter, remote, local any) {
	msg := "remote record changed; refresh and retry"
	lang := i18n.LangFromWriter(w)
	body := ErrorBody{
		ErrorCode: "CONFLICT",
		Message:   i18n.Message(lang, "", msg),
		Remote:    remote,
		Local:     local,
	}
	attachTrace(w, &body)
	WriteJSON(w, http.StatusConflict, body)
}

func emptySlice[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// WriteItems writes a non-paginated list envelope.
func WriteItems[T any](w http.ResponseWriter, items []T) {
	WriteJSON(w, http.StatusOK, map[string]any{"items": emptySlice(items)})
}

// WriteList writes a page-based list envelope.
func WriteList(w http.ResponseWriter, items any, total, page, perPage int) {
	WriteJSON(w, http.StatusOK, map[string]any{
		"items":    items,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	})
}

// WriteListOffset writes a limit/offset list envelope (also includes page/per_page).
func WriteListOffset[T any](w http.ResponseWriter, items []T, total, limit, offset int) {
	page := 1
	perPage := limit
	if limit > 0 {
		page = offset/limit + 1
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"items":    emptySlice(items),
		"total":    total,
		"limit":    limit,
		"offset":   offset,
		"page":     page,
		"per_page": perPage,
	})
}
