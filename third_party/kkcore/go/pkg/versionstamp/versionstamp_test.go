// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package versionstamp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadFallback(t *testing.T) {
	t.Setenv("VERSION_FILE", filepath.Join(t.TempDir(), "missing.json"))
	info := Read()
	if info.Version != "dev" || info.Commit != "unknown" {
		t.Fatalf("fallback = %+v", info)
	}
}

func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "version.json")
	body := `{"product":"kkx","version":"1.2.3","commit":"abc","built_at":"2026-01-01T00:00:00Z"}` + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VERSION_FILE", path)
	info := Read()
	if info.Product != "kkx" || info.Version != "1.2.3" || info.Commit != "abc" {
		t.Fatalf("got %+v", info)
	}
}
