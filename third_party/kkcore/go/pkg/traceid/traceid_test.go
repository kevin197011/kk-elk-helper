// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package traceid

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
)

func TestValid(t *testing.T) {
	if Valid("short") || Valid("") {
		t.Fatal("too short")
	}
	if !Valid("abcd1234") || !Valid("a1b2c3d4-e5f6-7890-abcd-ef1234567890") {
		t.Fatal("good ids")
	}
	if Valid("bad id!!") {
		t.Fatal("charset")
	}
}

func TestBindHonorsTraceHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(Header, "frontend-trace-id-001")
	got := Bind(rec, req)
	if FromContext(got.Context()) != "frontend-trace-id-001" {
		t.Fatalf("ctx=%q", FromContext(got.Context()))
	}
	if middleware.GetReqID(got.Context()) != "frontend-trace-id-001" {
		t.Fatal("chi RequestIDKey mismatch")
	}
	if rec.Header().Get(Header) != "frontend-trace-id-001" {
		t.Fatalf("resp header=%q", rec.Header().Get(Header))
	}
}

func TestBindFallsBackToRequestID(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(HeaderRequestID, "gateway-req-id-aaaa")
	got := Bind(rec, req)
	if FromContext(got.Context()) != "gateway-req-id-aaaa" {
		t.Fatalf("ctx=%q", FromContext(got.Context()))
	}
}

func TestBindGenerates(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	got := Bind(rec, req)
	id := FromContext(got.Context())
	if !Valid(id) {
		t.Fatalf("generated %q", id)
	}
	if rec.Header().Get(Header) != id {
		t.Fatal("echo")
	}
}

func TestInjectFromContext(t *testing.T) {
	ctx := WithContext(context.Background(), "outbound-trace-id-01")
	req := httptest.NewRequest(http.MethodGet, "http://example", nil).WithContext(ctx)
	Inject(req)
	if req.Header.Get(Header) != "outbound-trace-id-01" {
		t.Fatalf("header=%q", req.Header.Get(Header))
	}
}
