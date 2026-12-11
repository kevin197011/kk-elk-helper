// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package bridge

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/client"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/config"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/register"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// OAuthProtectedResourcePath is the RFC 9728 well-known URL for the MCP resource at /mcp.
const OAuthProtectedResourcePath = "/.well-known/oauth-protected-resource/mcp"

// MountProtectedResource serves the protected-resource metadata document on the root mux.
// The URL stays outside API auth groups. KK still authenticates with a pre-shared API token,
// so the document has no authorization_servers entry.
func MountProtectedResource(r chi.Router) {
	r.Get(OAuthProtectedResourcePath, serveProtectedResource)
	r.Options(OAuthProtectedResourcePath, serveProtectedResource)
}

// NewSSEHandler serves MCP over HTTP SSE at /mcp (mount with chi.Mount("/mcp", h)).
// Cursor and other clients connect with Authorization: Bearer <api_token>.
// A missing bearer is HTTP 401 with WWW-Authenticate (MCP authorization, 2026-07-28).
func NewSSEHandler(opts Options, configuredBaseURL string) http.Handler {
	inner := mcp.NewSSEHandler(func(r *http.Request) *mcp.Server {
		token := bearerToken(r)
		if token == "" {
			return nil
		}
		cfg, err := config.New(opts.Product, resolveBaseURL(configuredBaseURL, r), token)
		if err != nil {
			return nil
		}
		api := client.New(cfg)
		server := mcp.NewServer(&mcp.Implementation{
			Name:    cfg.Product + "-mcp",
			Version: "1.0.0",
		}, nil)
		register.Product(server, api, cfg.Product, opts.Routes, opts.OpenAPIPath)
		return server
	}, nil)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if bearerToken(r) == "" {
			writeUnauthorized(w, r, configuredBaseURL)
			return
		}
		inner.ServeHTTP(w, r)
	})
}

func writeUnauthorized(w http.ResponseWriter, r *http.Request, configured string) {
	if meta := protectedResourceURL(resolveBaseURL(configured, r)); meta != "" {
		w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+meta+`"`)
	}
	http.Error(w, "authorization required", http.StatusUnauthorized)
}

func protectedResourceURL(base string) string {
	if base == "" {
		return ""
	}
	return base + OAuthProtectedResourcePath
}

func serveProtectedResource(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	base := resolveBaseURL("", r)
	if base == "" {
		http.Error(w, "resource URL unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"resource":                 base + "/mcp",
		"bearer_methods_supported": []string{"header"},
	})
}

func bearerToken(r *http.Request) string {
	ah := r.Header.Get("Authorization")
	if !strings.HasPrefix(ah, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(ah, "Bearer "))
}

func resolveBaseURL(configured string, r *http.Request) string {
	if base := strings.TrimRight(strings.TrimSpace(configured), "/"); base != "" {
		return base
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if h := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); h != "" {
		host = h
	}
	if host == "" {
		return ""
	}
	return scheme + "://" + host
}
