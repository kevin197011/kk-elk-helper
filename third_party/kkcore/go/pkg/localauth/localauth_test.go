// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package localauth

import (
	"net/http"
	"strings"
	"testing"
)

func TestIsLocal(t *testing.T) {
	if !IsLocal("", "") || !IsLocal(TypeLocal, "") {
		t.Fatal("empty/local should be local")
	}
	if IsLocal(TypeOIDC, "") || IsLocal(TypeLocal, "sub-1") || IsLocal("", "sub-1") {
		t.Fatal("oidc type or sub must not be local")
	}
}

func TestRejectTokenAndSSO(t *testing.T) {
	if err := RejectToken(false); err != nil {
		t.Fatal(err)
	}
	tok := RejectToken(true)
	if tok == nil || tok.Status != http.StatusForbidden || tok.Code != "FORBIDDEN" {
		t.Fatalf("token: %#v", tok)
	}
	if err := RejectSSO(TypeLocal, ""); err != nil {
		t.Fatal(err)
	}
	sso := RejectSSO(TypeOIDC, "")
	if sso == nil || sso.Status != http.StatusBadRequest || sso.Message != SSOHint {
		t.Fatalf("sso: %#v", sso)
	}
}

func TestParseRequest(t *testing.T) {
	r, _ := http.NewRequest(http.MethodPost, "/", strings.NewReader(`{"current_password":"old","new_password":"secret1"}`))
	cur, nw, err := ParseRequest(r)
	if err != nil || cur != "old" || nw != "secret1" {
		t.Fatalf("ok: %q %q %#v", cur, nw, err)
	}
	r, _ = http.NewRequest(http.MethodPost, "/", strings.NewReader(`{"current_password":"old","new_password":"123"}`))
	if _, _, err := ParseRequest(r); err == nil || !strings.Contains(err.Message, "min length") {
		t.Fatalf("short: %#v", err)
	}
	r, _ = http.NewRequest(http.MethodPost, "/", strings.NewReader(`{`))
	if _, _, err := ParseRequest(r); err == nil || err.Message != "invalid json" {
		t.Fatalf("json: %#v", err)
	}
}
