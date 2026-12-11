// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package oidcrp

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const DefaultStateTTL = 10 * time.Minute

// DefaultScopes are requested for KKSSO (includes roles / groups claims).
func DefaultScopes() []string {
	return []string{oidc.ScopeOpenID, "profile", "email", "roles", "groups"}
}

// Config is the runtime OIDC client configuration (secret already decrypted).
type Config struct {
	Enabled      bool
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

func (c Config) Validate() error {
	if !c.Enabled {
		return fmt.Errorf("oidc not enabled")
	}
	if strings.TrimSpace(c.Issuer) == "" || strings.TrimSpace(c.ClientID) == "" {
		return fmt.Errorf("oidc not configured")
	}
	if strings.TrimSpace(c.RedirectURL) == "" {
		return fmt.Errorf("oidc redirect url required")
	}
	return nil
}

// Claims extracted from a verified id_token.
type Claims struct {
	Sub               string
	Email             string
	Name              string
	PreferredUsername string
	Roles             []string
}

// Client performs Authorization Code Flow against an OIDC provider.
type Client struct {
	State StateStore
	// Scopes overrides DefaultScopes when non-empty.
	Scopes []string
	// HTTPClient optional (e.g. custom TLS for private IdPs).
	HTTPClient *http.Client
}

func NewClient(state StateStore) *Client {
	if state == nil {
		state = NewMemoryState(DefaultStateTTL)
	}
	return &Client{State: state}
}

func (c *Client) scopes() []string {
	if len(c.Scopes) > 0 {
		return c.Scopes
	}
	return DefaultScopes()
}

func (c *Client) ctx(ctx context.Context) context.Context {
	if c != nil && c.HTTPClient != nil {
		return oidc.ClientContext(ctx, c.HTTPClient)
	}
	return ctx
}

func (c *Client) oauth(ctx context.Context, cfg Config) (*oidc.Provider, *oauth2.Config, error) {
	if err := cfg.Validate(); err != nil {
		return nil, nil, err
	}
	provider, err := oidc.NewProvider(c.ctx(ctx), cfg.Issuer)
	if err != nil {
		return nil, nil, err
	}
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       c.scopes(),
	}
	return provider, oauthCfg, nil
}

// RandomState returns a URL-safe oauth state value.
func RandomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// AuthCodeURL remembers state and returns the IdP authorize URL.
func (c *Client) AuthCodeURL(ctx context.Context, cfg Config, state string) (string, error) {
	if state == "" {
		return "", fmt.Errorf("oauth state required")
	}
	_, oauthCfg, err := c.oauth(ctx, cfg)
	if err != nil {
		return "", err
	}
	c.State.Put(state)
	return oauthCfg.AuthCodeURL(state), nil
}

// AuthCodeURLNew generates state, stores it, and returns (url, state, err).
func (c *Client) AuthCodeURLNew(ctx context.Context, cfg Config) (authURL, state string, err error) {
	state, err = RandomState()
	if err != nil {
		return "", "", err
	}
	authURL, err = c.AuthCodeURL(ctx, cfg, state)
	return authURL, state, err
}

// Exchange consumes state, exchanges code, verifies id_token, returns claims.
func (c *Client) Exchange(ctx context.Context, cfg Config, code, state string) (*Claims, error) {
	if !c.State.Consume(state) {
		return nil, fmt.Errorf("invalid oauth state")
	}
	return c.ExchangeWithoutState(ctx, cfg, code)
}

// ExchangeWithoutState exchanges code and verifies id_token without oauth state
// (for callers that already validated state via cookie / external store).
func (c *Client) ExchangeWithoutState(ctx context.Context, cfg Config, code string) (*Claims, error) {
	provider, oauthCfg, err := c.oauth(ctx, cfg)
	if err != nil {
		return nil, err
	}
	tok, err := oauthCfg.Exchange(c.ctx(ctx), code)
	if err != nil {
		return nil, fmt.Errorf("token exchange: %w", err)
	}
	raw, ok := tok.Extra("id_token").(string)
	if !ok || raw == "" {
		return nil, fmt.Errorf("no id_token")
	}
	idt, err := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}).Verify(c.ctx(ctx), raw)
	if err != nil {
		return nil, fmt.Errorf("verify id_token: %w", err)
	}
	var rawClaims struct {
		Email             string   `json:"email"`
		Name              string   `json:"name"`
		PreferredUsername string   `json:"preferred_username"`
		Roles             []string `json:"roles"`
	}
	if err := idt.Claims(&rawClaims); err != nil {
		return nil, err
	}
	return &Claims{
		Sub:               idt.Subject,
		Email:             rawClaims.Email,
		Name:              rawClaims.Name,
		PreferredUsername: rawClaims.PreferredUsername,
		Roles:             rawClaims.Roles,
	}, nil
}

// TokenRedirect builds the SPA return URL. successURL empty → /login?token=.
func TokenRedirect(token, successURL string) string {
	base := strings.TrimSpace(successURL)
	if base == "" {
		base = "/login"
	}
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" && !strings.HasPrefix(base, "/") {
		u, _ = url.Parse("/login")
	}
	q := u.Query()
	q.Set("token", token)
	u.RawQuery = q.Encode()
	return u.String()
}
