// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package apiresponse

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/i18n"
)

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	// No Bind → default zh; error_code wins over raw message.
	WriteError(rec, http.StatusBadRequest, "BAD_REQUEST", "invalid json", FieldError{Field: "name", Reason: "required"})

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error_code"] != "BAD_REQUEST" {
		t.Fatalf("error_code=%v", body["error_code"])
	}
	if body["message"] != "请求格式不正确" {
		t.Fatalf("message=%v", body["message"])
	}
	fields, ok := body["field_errors"].([]any)
	if !ok || len(fields) != 1 {
		t.Fatalf("field_errors=%v", body["field_errors"])
	}

	recEN := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Language", "en")
	i18n.Bind(recEN, req)
	WriteError(recEN, http.StatusBadRequest, "BAD_REQUEST", "invalid json")
	var en map[string]any
	if err := json.Unmarshal(recEN.Body.Bytes(), &en); err != nil {
		t.Fatal(err)
	}
	if en["message"] != "Invalid JSON" {
		t.Fatalf("en message=%v", en["message"])
	}
}

func TestWriteErrorIncludesTraceID(t *testing.T) {
	rec := httptest.NewRecorder()
	rec.Header().Set("X-Trace-ID", "test-trace-id-aaaa")
	WriteError(rec, http.StatusBadRequest, "BAD_REQUEST", "nope")

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["trace_id"] != "test-trace-id-aaaa" {
		t.Fatalf("trace_id=%v", body["trace_id"])
	}
}

func TestWriteListOffset(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteListOffset(rec, []string{"a"}, 10, 5, 5)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["page"].(float64) != 2 {
		t.Fatalf("page=%v", body["page"])
	}
	if body["per_page"].(float64) != 5 {
		t.Fatalf("per_page=%v", body["per_page"])
	}
}
