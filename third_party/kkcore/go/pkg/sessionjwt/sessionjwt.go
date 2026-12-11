// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package sessionjwt issues HS256 JWTs for KK console UI sessions.
package sessionjwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/versionstamp"
)

// DefaultTTL is the idle window: a session JWT renews while the user keeps calling the API.
const DefaultTTL = time.Hour

// HeaderSessionToken carries a renewed session JWT on authenticated responses.
const HeaderSessionToken = "X-Session-Token"

var ErrInvalid = errors.New("invalid session token")

// Claims are standard KK UI session JWT claims.
// TenantID / IsPlatformAdmin are optional (omitempty) for multi-tenant products such as kksec.
type Claims struct {
	Sub             string `json:"sub"`
	Username        string `json:"username,omitempty"`
	Role            string `json:"role,omitempty"`
	TenantID        string `json:"tenant_id,omitempty"`
	IsPlatformAdmin bool   `json:"is_platform_admin,omitempty"`
	jwt.RegisteredClaims
}

// IssueOption mutates claims before signing (tenant, jti, …).
type IssueOption func(*Claims)

// WithTenantID sets the multi-tenant claim.
func WithTenantID(id string) IssueOption {
	return func(c *Claims) { c.TenantID = id }
}

// WithPlatformAdmin marks a platform-wide admin.
func WithPlatformAdmin(v bool) IssueOption {
	return func(c *Claims) { c.IsPlatformAdmin = v }
}

// WithJTI sets RegisteredClaims.ID (needed for logout blacklists).
func WithJTI(id string) IssueOption {
	return func(c *Claims) { c.ID = id }
}

// Issuer signs and verifies session JWTs with a shared secret (SESSION_SECRET).
type Issuer struct {
	secret []byte
	ttl    time.Duration
	issuer string
}

// Material derives the JWT signing key for one deploy. A real commit changes
// the key, so tokens signed by the previous image stop verifying. Local builds
// ("", "unknown", "dev") keep the raw secret. Never use this for encryption keys.
func Material(secret, deployCommit string) []byte {
	switch deployCommit {
	case "", "unknown", "dev":
		return []byte(secret)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(deployCommit))
	return mac.Sum(nil)
}

// New signs with the raw secret (no deploy binding). Console RPs use NewConsole.
func New(secret string, ttl time.Duration, issuer string) *Issuer {
	return NewWithDeploy(secret, ttl, issuer, "")
}

// NewWithDeploy signs with Material(secret, deployCommit).
func NewWithDeploy(secret string, ttl time.Duration, issuer, deployCommit string) *Issuer {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return &Issuer{secret: Material(secret, deployCommit), ttl: ttl, issuer: issuer}
}

// NewConsole is the console RP issuer: DefaultTTL, bound to the running image commit.
func NewConsole(secret, issuer string) *Issuer {
	return NewWithDeploy(secret, DefaultTTL, issuer, versionstamp.Read().Commit)
}

// ShouldRenew reports whether claims have less than half the TTL left.
func (i *Issuer) ShouldRenew(c *Claims, now time.Time) bool {
	return c != nil && c.ExpiresAt != nil && c.ExpiresAt.Sub(now) < i.ttl/2
}

// Renew re-signs claims with a fresh idle window.
func (i *Issuer) Renew(c *Claims) (string, error) {
	next := *c
	now := time.Now()
	next.IssuedAt = jwt.NewNumericDate(now)
	next.NotBefore = jwt.NewNumericDate(now)
	next.ExpiresAt = jwt.NewNumericDate(now.Add(i.ttl))
	return jwt.NewWithClaims(jwt.SigningMethodHS256, next).SignedString(i.secret)
}

func (i *Issuer) Issue(sub, username, role string, opts ...IssueOption) (string, error) {
	if sub == "" {
		return "", fmt.Errorf("sessionjwt: empty sub")
	}
	now := time.Now()
	claims := Claims{
		Sub:      sub,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    i.issuer,
			Subject:   sub,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(i.ttl)),
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&claims)
		}
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(i.secret)
}

func (i *Issuer) Parse(token string) (*Claims, error) {
	if token == "" {
		return nil, ErrInvalid
	}
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalid
		}
		return i.secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return nil, ErrInvalid
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid || claims.Sub == "" {
		return nil, ErrInvalid
	}
	if i.issuer != "" && claims.Issuer != i.issuer {
		return nil, ErrInvalid
	}
	return claims, nil
}

func BearerToken(r *http.Request) string {
	return strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
}

// LooksLikeJWT reports whether s is plausibly a JWT (not an API token prefix).
func LooksLikeJWT(s string) bool {
	return strings.Count(s, ".") == 2 && strings.HasPrefix(s, "eyJ")
}

func (i *Issuer) ParseRequest(r *http.Request) (*Claims, error) {
	return i.Parse(BearerToken(r))
}
