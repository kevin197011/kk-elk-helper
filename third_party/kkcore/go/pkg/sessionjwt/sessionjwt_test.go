// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package sessionjwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestIssueParseRoundTrip(t *testing.T) {
	t.Parallel()
	iss := New("test-secret", time.Hour, "test")
	tok, err := iss.Issue("u1", "alice", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if !LooksLikeJWT(tok) {
		t.Fatal("expected jwt shape")
	}
	claims, err := iss.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Sub != "u1" || claims.Username != "alice" || claims.Role != "admin" {
		t.Fatalf("claims mismatch: %+v", claims)
	}
}

func TestParseRejectsForeignIssuer(t *testing.T) {
	t.Parallel()
	a := New("shared-secret", time.Hour, "kkcert")
	b := New("shared-secret", time.Hour, "kknow")
	tok, err := a.Issue("u1", "alice", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Parse(tok); err == nil {
		t.Fatal("expected foreign iss reject")
	}
	if _, err := a.Parse(tok); err != nil {
		t.Fatal(err)
	}
	blank := New("shared-secret", time.Hour, "")
	noIss, err := blank.Issue("u1", "alice", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Parse(noIss); err == nil {
		t.Fatal("expected missing iss reject")
	}
}

func TestParseRejectsAPIToken(t *testing.T) {
	t.Parallel()
	iss := New("test-secret", time.Hour, "test")
	if _, err := iss.Parse("kkdns_api_abc123"); err == nil {
		t.Fatal("expected error for api token string")
	}
}

func TestIssueOptsTenantAndJTI(t *testing.T) {
	t.Parallel()
	iss := New("test-secret", time.Hour, "kksec")
	tok, err := iss.Issue("alice", "alice", "admin",
		WithTenantID("t1"),
		WithPlatformAdmin(true),
		WithJTI("jti-1"),
	)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := iss.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.TenantID != "t1" || !claims.IsPlatformAdmin || claims.ID != "jti-1" {
		t.Fatalf("opts mismatch: %+v", claims)
	}
}

func TestDefaultTTLIsIdleHour(t *testing.T) {
	t.Parallel()
	iss := New("test-secret", 0, "test")
	tok, err := iss.Issue("u1", "alice", "admin")
	if err != nil {
		t.Fatal(err)
	}
	c, err := iss.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if d := c.ExpiresAt.Sub(c.IssuedAt.Time); d < time.Hour-time.Second || d > time.Hour+time.Second {
		t.Fatalf("ttl = %v, want ~1h", d)
	}
}

func TestRenewKeepsIdentityAndExtendsExpiry(t *testing.T) {
	t.Parallel()
	iss := New("test-secret", time.Hour, "test")
	tok, _ := iss.Issue("u1", "alice", "admin", WithTenantID("t1"))
	c, _ := iss.Parse(tok)
	if iss.ShouldRenew(c, c.IssuedAt.Time) {
		t.Fatal("fresh token must not renew")
	}
	late := c.ExpiresAt.Add(-29 * time.Minute)
	if !iss.ShouldRenew(c, late) {
		t.Fatal("token with <30m left must renew")
	}
	c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(10 * time.Minute))
	next, err := iss.Renew(c)
	if err != nil {
		t.Fatal(err)
	}
	nc, err := iss.Parse(next)
	if err != nil {
		t.Fatal(err)
	}
	if nc.Sub != "u1" || nc.TenantID != "t1" || nc.ExpiresAt.Sub(time.Now()) < 59*time.Minute {
		t.Fatalf("renewed claims wrong: %+v", nc)
	}
}

func TestDeployCommitInvalidatesOldTokens(t *testing.T) {
	t.Parallel()
	a := NewWithDeploy("s", time.Hour, "test", "commitA")
	b := NewWithDeploy("s", time.Hour, "test", "commitB")
	tok, _ := a.Issue("u1", "alice", "admin")
	if _, err := a.Parse(tok); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Parse(tok); err == nil {
		t.Fatal("token from another commit must be rejected")
	}
	for _, c := range []string{"", "unknown", "dev"} {
		raw := New("s", time.Hour, "test")
		if _, err := NewWithDeploy("s", time.Hour, "test", c).Parse(mustIssue(t, raw)); err != nil {
			t.Fatalf("commit %q must use raw secret: %v", c, err)
		}
	}
}

func mustIssue(t *testing.T, iss *Issuer) string {
	t.Helper()
	tok, err := iss.Issue("u1", "alice", "admin")
	if err != nil {
		t.Fatal(err)
	}
	return tok
}
