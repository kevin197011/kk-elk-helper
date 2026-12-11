// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package catalog_test

import (
	"testing"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/catalog"
)

func TestExpandPath(t *testing.T) {
	got, err := catalog.ExpandPath("/api/v1/projects/{p}/files/{path:*}", map[string]string{
		"p":    "demo",
		"path": "config/app.yaml",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "/api/v1/projects/demo/files/config/app.yaml"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestToolName(t *testing.T) {
	name := catalog.ToolName("kkdns", "POST", "/api/v1/domains/{id}/records")
	if name != "kkdns_post_domains_id_records" {
		t.Fatalf("got %q", name)
	}
}
