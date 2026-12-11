// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package oidcrp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthCodeURLAndBadState(t *testing.T) {
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/openid-configuration" {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"issuer":                 ts.URL,
				"authorization_endpoint": ts.URL + "/authorize",
				"token_endpoint":         ts.URL + "/token",
				"jwks_uri":               ts.URL + "/jwks",
			})
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(ts.Close)

	c := NewClient(NewMemoryState(DefaultStateTTL))
	cfg := Config{Enabled: true, Issuer: ts.URL, ClientID: "cid", ClientSecret: "sec", RedirectURL: "http://rp/cb"}
	authURL, state, err := c.AuthCodeURLNew(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if state == "" || !strings.Contains(authURL, "client_id=cid") {
		t.Fatalf("url=%q state=%q", authURL, state)
	}
	if !c.State.Consume(state) {
		t.Fatal("state not stored")
	}

	_, err = c.Exchange(context.Background(), cfg, "code", "nope")
	if err == nil || !strings.Contains(err.Error(), "invalid oauth state") {
		t.Fatalf("bad state: %v", err)
	}
}
