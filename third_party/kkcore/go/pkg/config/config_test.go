// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package config_test

import (
	"os"
	"testing"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/config"
)

func TestLoadRequiresToken(t *testing.T) {
	t.Setenv("KKDNS_API_TOKEN", "")
	t.Setenv("KK_MCP_API_TOKEN", "")
	_, err := config.Load("kkdns")
	if err == nil {
		t.Fatal("expected error without token")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("KKDNS_API_TOKEN", "test")
	t.Setenv("KKDNS_API_URL", "")
	cfg, err := config.Load("kkdns")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL != "http://localhost:8082" {
		t.Fatalf("base URL = %q", cfg.BaseURL)
	}
	if cfg.Product != "kkdns" {
		t.Fatalf("product = %q", cfg.Product)
	}
}

func TestLoadGlobalFallback(t *testing.T) {
	t.Setenv("KK_MCP_API_TOKEN", "global")
	t.Setenv("KKCERT_API_TOKEN", "")
	os.Unsetenv("KKCERT_API_TOKEN")
	cfg, err := config.Load("kkcert")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "global" {
		t.Fatalf("token = %q", cfg.Token)
	}
}
