// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package sso

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/oidcrp"
	"github.com/kevin197011/kkelk/internal/config"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/security"
	"github.com/kevin197011/kkelk/internal/store"
)

// OIDCConfig holds OIDC IdP settings stored in config_json.
type OIDCConfig struct {
	Issuer        string   `json:"issuer"`
	ClientID      string   `json:"client_id"`
	ClientSecret  string   `json:"client_secret"`
	RedirectURL   string   `json:"redirect_url"`
	Scopes        []string `json:"scopes"`
	UsernameClaim string   `json:"username_claim"`
	SkipTLSVerify bool     `json:"skip_tls_verify"`
}

// ProviderInfo is returned to the login page (enabled, loaded providers only).
type ProviderInfo struct {
	ID   uint   `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
}

// AdminProviderItem includes parsed config for the admin UI.
type AdminProviderItem struct {
	ID      uint                   `json:"id"`
	Type    string                 `json:"type"`
	Name    string                 `json:"name"`
	Enabled bool                   `json:"enabled"`
	Config  map[string]interface{} `json:"config"`
}

// ExchangeResult is the verified identity from an OIDC code exchange.
type ExchangeResult struct {
	Username string
	Sub      string
	Roles    []string
}

type oidcRuntime struct {
	id   uint
	name string
	cfg  OIDCConfig
}

// Service manages SSO providers and OIDC login runtime.
type Service struct {
	Store *store.Store
	rp    *oidcrp.Client

	mu      sync.RWMutex
	oidcSet map[uint]*oidcRuntime
	all     []models.SSOProvider
}

func NewService(st *store.Store) *Service {
	s := &Service{Store: st, rp: oidcrp.NewClient(nil)}
	if err := s.Reload(); err != nil {
		slog.Warn("SSO provider reload failed", "error", err)
	}
	return s
}

func (s *Service) Reload() error {
	list, err := s.Store.ListSSOProviders(context.Background())
	if err != nil {
		return err
	}

	newOIDC := make(map[uint]*oidcRuntime)
	for _, p := range list {
		if !p.Enabled || p.Type != models.SSOTypeOIDC {
			continue
		}
		rt, err := buildOIDCRuntime(p)
		if err != nil {
			slog.Warn("OIDC provider init failed", "id", p.ID, "name", p.Name, "error", err)
			continue
		}
		newOIDC[p.ID] = rt
	}

	s.mu.Lock()
	s.oidcSet = newOIDC
	s.all = list
	s.mu.Unlock()
	return nil
}

// ListProviders returns enabled OIDC providers that loaded successfully.
func (s *Service) ListProviders() ([]ProviderInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	infos := make([]ProviderInfo, 0)
	for _, p := range s.all {
		if !p.Enabled || p.Type != models.SSOTypeOIDC {
			continue
		}
		if _, ok := s.oidcSet[p.ID]; !ok {
			continue
		}
		infos = append(infos, ProviderInfo{ID: p.ID, Type: p.Type, Name: p.Name})
	}
	return infos, nil
}

func (s *Service) runtime(id uint) *oidcRuntime {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.oidcSet[id]
}

func httpClientFor(cfg OIDCConfig) *http.Client {
	httpClient := &http.Client{Timeout: 15 * time.Second}
	if cfg.SkipTLSVerify {
		httpClient.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // admin-configured for private IdP
		}
	}
	return httpClient
}

func (s *Service) rpClient(cfg OIDCConfig) *oidcrp.Client {
	c := oidcrp.NewClient(s.rp.State)
	if len(cfg.Scopes) > 0 {
		c.Scopes = cfg.Scopes
	}
	c.HTTPClient = httpClientFor(cfg)
	return c
}

func (s *Service) rpConfig(cfg OIDCConfig) oidcrp.Config {
	return oidcrp.Config{
		Enabled:      true,
		Issuer:       cfg.Issuer,
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
	}
}

// BuildOIDCAuthURL returns the IdP authorization URL for the given provider.
func (s *Service) BuildOIDCAuthURL(ctx context.Context, id uint, state string) (string, error) {
	rt := s.runtime(id)
	if rt == nil {
		return "", errors.New("OIDC provider not found or not enabled")
	}
	return s.rpClient(rt.cfg).AuthCodeURL(ctx, s.rpConfig(rt.cfg), state)
}

// ExchangeOIDC exchanges the authorization code via oidcrp and returns identity claims.
func (s *Service) ExchangeOIDC(ctx context.Context, id uint, code, state string) (*ExchangeResult, error) {
	rt := s.runtime(id)
	if rt == nil {
		return nil, errors.New("OIDC provider not found or not enabled")
	}
	claims, err := s.rpClient(rt.cfg).Exchange(ctx, s.rpConfig(rt.cfg), code, state)
	if err != nil {
		return nil, err
	}
	username := pickUsername(rt.cfg.UsernameClaim, claims)
	if username == "" {
		return nil, errors.New("could not extract username from id_token")
	}
	return &ExchangeResult{
		Username: username,
		Sub:      claims.Sub,
		Roles:    claims.Roles,
	}, nil
}

// ListAll returns all SSO providers for admin (including disabled).
func (s *Service) ListAll() ([]AdminProviderItem, error) {
	list, err := s.Store.ListSSOProviders(context.Background())
	if err != nil {
		return nil, err
	}
	items := make([]AdminProviderItem, 0, len(list))
	for _, p := range list {
		var cfg map[string]interface{}
		_ = json.Unmarshal([]byte(p.ConfigJSON), &cfg)
		if cfg == nil {
			cfg = map[string]interface{}{}
		}
		if secret, _ := cfg["client_secret"].(string); strings.TrimSpace(secret) != "" {
			cfg["client_secret_set"] = true
			cfg["client_secret"] = ""
		} else {
			cfg["client_secret_set"] = false
		}
		items = append(items, AdminProviderItem{
			ID:      p.ID,
			Type:    p.Type,
			Name:    p.Name,
			Enabled: p.Enabled,
			Config:  cfg,
		})
	}
	return items, nil
}

// GetByID loads a provider by ID.
func (s *Service) GetByID(id uint) (*models.SSOProvider, error) {
	p, err := s.Store.GetSSOProvider(context.Background(), id)
	if err == store.ErrNotFound {
		return nil, fmt.Errorf("SSO provider not found")
	}
	return p, err
}

// CreateProvider inserts a new SSO provider.
func (s *Service) CreateProvider(p *models.SSOProvider) (*models.SSOProvider, error) {
	sealed, err := sealProviderConfigJSON(p.ConfigJSON, "")
	if err != nil {
		return nil, err
	}
	p.ConfigJSON = sealed
	if err := s.Store.CreateSSOProvider(context.Background(), p); err != nil {
		return nil, err
	}
	_ = s.Reload()
	return p, nil
}

// UpdateProvider updates an existing provider.
func (s *Service) UpdateProvider(p *models.SSOProvider) error {
	prev, _ := s.GetByID(p.ID)
	prevJSON := ""
	if prev != nil {
		prevJSON = prev.ConfigJSON
	}
	sealed, err := sealProviderConfigJSON(p.ConfigJSON, prevJSON)
	if err != nil {
		return err
	}
	p.ConfigJSON = sealed
	if err := s.Store.UpdateSSOProvider(context.Background(), p); err != nil {
		return err
	}
	return s.Reload()
}

// sealProviderConfigJSON encrypts client_secret at rest (security.MaybeEncrypt / APP_ENCRYPTION_KEY).
// Empty or masked incoming secret keeps the previous stored value.
func sealProviderConfigJSON(configJSON, prevJSON string) (string, error) {
	var cfg map[string]interface{}
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return "", fmt.Errorf("invalid config json: %w", err)
	}
	if cfg == nil {
		cfg = map[string]interface{}{}
	}
	key := config.EncKey()
	secret, _ := cfg["client_secret"].(string)
	secret = strings.TrimSpace(secret)
	if secret == "" || strings.HasPrefix(secret, "****") || secret == "********" {
		if prevJSON != "" {
			var prev OIDCConfig
			if err := json.Unmarshal([]byte(prevJSON), &prev); err == nil && prev.ClientSecret != "" {
				secret = prev.ClientSecret
			}
		}
	}
	if secret != "" {
		enc, err := security.MaybeEncrypt(secret, key)
		if err != nil {
			return "", err
		}
		cfg["client_secret"] = enc
	}
	delete(cfg, "client_secret_set")
	b, err := json.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// SetEnabled toggles provider enabled flag.
func (s *Service) SetEnabled(id uint, enabled bool) error {
	p, err := s.GetByID(id)
	if err != nil {
		return err
	}
	p.Enabled = enabled
	if err := s.Store.UpdateSSOProvider(context.Background(), p); err != nil {
		return err
	}
	return s.Reload()
}

func (s *Service) DeleteProvider(id uint) error {
	if err := s.Store.DeleteSSOProvider(context.Background(), id); err != nil {
		return err
	}
	return s.Reload()
}

// ValidateProviderConfig checks required OIDC fields in admin payload.
func ValidateProviderConfig(providerType string, cfg map[string]interface{}) string {
	if providerType != models.SSOTypeOIDC {
		return "type must be oidc"
	}
	for _, k := range []string{"issuer", "client_id", "client_secret", "redirect_url"} {
		if v, _ := cfg[k].(string); strings.TrimSpace(v) == "" {
			return "OIDC missing required field: " + k
		}
	}
	return ""
}

// GenerateState creates a random OIDC state value.
func GenerateState() (string, error) {
	return oidcrp.RandomState()
}

func buildOIDCRuntime(p models.SSOProvider) (*oidcRuntime, error) {
	var cfg OIDCConfig
	if err := json.Unmarshal([]byte(p.ConfigJSON), &cfg); err != nil {
		return nil, fmt.Errorf("invalid oidc config: %w", err)
	}
	plain, err := security.MaybeDecrypt(cfg.ClientSecret, config.EncKey())
	if err != nil {
		return nil, fmt.Errorf("oidc client_secret: %w", err)
	}
	cfg.ClientSecret = plain
	if cfg.Issuer == "" || cfg.ClientID == "" || cfg.RedirectURL == "" {
		return nil, errors.New("issuer, client_id, and redirect_url are required")
	}
	if len(cfg.Scopes) == 0 {
		cfg.Scopes = oidcrp.DefaultScopes()
	}
	if cfg.UsernameClaim == "" {
		cfg.UsernameClaim = "preferred_username"
	}

	// Discovery deferred to first AuthCodeURL/Exchange via oidcrp.
	return &oidcRuntime{id: p.ID, name: p.Name, cfg: cfg}, nil
}

func pickUsername(preferredClaim string, claims *oidcrp.Claims) string {
	switch preferredClaim {
	case "email":
		if v := strings.TrimSpace(claims.Email); v != "" {
			return v
		}
	case "sub":
		if v := strings.TrimSpace(claims.Sub); v != "" {
			return v
		}
	case "name":
		if v := strings.TrimSpace(claims.Name); v != "" {
			return v
		}
	}
	if v := strings.TrimSpace(claims.PreferredUsername); v != "" {
		return v
	}
	if v := strings.TrimSpace(claims.Email); v != "" {
		return v
	}
	return strings.TrimSpace(claims.Sub)
}

// ResolveLocalRole maps IdP roles onto admin/operator/viewer.
func ResolveLocalRole(sub string, roles []string) models.UserRole {
	role := oidcrp.ResolveLocalRoleMapped("", "", sub, roles, oidcrp.DefaultLadder(), oidcrp.IdentityAliases())
	parsed, ok := models.ParseRole(role)
	if !ok {
		return models.RoleViewer
	}
	return parsed
}
