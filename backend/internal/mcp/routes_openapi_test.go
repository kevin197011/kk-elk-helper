// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package mcp

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestRoutesCoveredByOpenAPI(t *testing.T) {
	b, err := os.ReadFile("../api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Servers []struct {
			URL string `json:"url"`
		} `json:"servers"`
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(b, &spec); err != nil {
		t.Fatal(err)
	}
	if len(spec.Servers) == 0 || spec.Servers[0].URL != "/" {
		t.Fatalf("servers = %+v", spec.Servers)
	}
	for _, rt := range Routes() {
		ops, ok := spec.Paths[rt.Path]
		if !ok {
			t.Errorf("openapi missing %s %s", rt.Method, rt.Path)
			continue
		}
		if _, ok := ops[strings.ToLower(rt.Method)]; !ok {
			t.Errorf("openapi missing %s %s", rt.Method, rt.Path)
		}
		if strings.HasSuffix(rt.Path, "/openapi.json") || rt.Path == "/health" || rt.Path == "/ready" {
			t.Errorf("mcp lists excluded %s %s", rt.Method, rt.Path)
		}
	}
}
