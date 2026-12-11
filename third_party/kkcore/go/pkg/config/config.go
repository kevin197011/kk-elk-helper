// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Product string
	BaseURL string
	Token   string
}

var defaults = map[string]string{
	"kksso":      "http://localhost:8080",
	"kkcert":     "http://localhost:8081",
	"kkdns":      "http://localhost:8082",
	"kkdeploy":   "http://localhost:8083",
	"kkartifact": "http://localhost:8084",
}

// New builds config from explicit values (SSE HTTP handler per request).
func New(product, baseURL, token string) (Config, error) {
	product = strings.ToLower(strings.TrimSpace(product))
	if product == "" {
		return Config{}, fmt.Errorf("product name required")
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return Config{}, fmt.Errorf("api token required")
	}
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		if d, ok := defaults[product]; ok {
			base = d
		} else {
			return Config{}, fmt.Errorf("unknown product %q", product)
		}
	}
	return Config{Product: product, BaseURL: base, Token: token}, nil
}

// Load reads token and base URL from environment (stdio MCP subcommand).
func Load(product string, defaultURL ...string) (Config, error) {
	product = strings.ToLower(strings.TrimSpace(product))
	if product == "" {
		return Config{}, fmt.Errorf("product name required")
	}
	prefix := strings.ToUpper(product)
	baseDefault := defaults[product]
	if len(defaultURL) > 0 && strings.TrimSpace(defaultURL[0]) != "" {
		baseDefault = strings.TrimSpace(defaultURL[0])
	}
	base := firstNonEmpty(
		os.Getenv(prefix+"_API_URL"),
		os.Getenv("KK_MCP_API_URL"),
		baseDefault,
	)
	if base == "" {
		return Config{}, fmt.Errorf("unknown product %q", product)
	}
	token := firstNonEmpty(os.Getenv(prefix+"_API_TOKEN"), os.Getenv("KK_MCP_API_TOKEN"))
	if token == "" {
		return Config{}, fmt.Errorf("%s_API_TOKEN or KK_MCP_API_TOKEN is required", prefix)
	}
	return Config{Product: product, BaseURL: strings.TrimRight(base, "/"), Token: token}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
