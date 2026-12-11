// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteStripsUnsafeStamp(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "app", "version.json")
	now := time.Date(2026, 11, 8, 3, 54, 0, 0, time.UTC)
	env := map[string]string{
		"PRODUCT":     "kknotify",
		"GIT_VERSION": "dev",
		"GIT_COMMIT":  "abc;rm",
		"BUILT_AT":    "",
	}
	if err := write(dest, func(k string) string { return env[k] }, now); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"product":"kknotify","version":"dev","commit":"unknown","built_at":"2026-11-08T03:54:00Z"}` + "\n"
	if string(got) != want {
		t.Fatalf("got %s", got)
	}
}

func TestWriteKeepsBuiltAt(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "version.json")
	env := map[string]string{
		"PRODUCT":     "kkdeploy",
		"GIT_VERSION": "1.2.3",
		"GIT_COMMIT":  "abc123",
		"BUILT_AT":    "2026-01-02T03:04:05Z",
	}
	if err := write(dest, func(k string) string { return env[k] }, time.Time{}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"product":"kkdeploy","version":"1.2.3","commit":"abc123","built_at":"2026-01-02T03:04:05Z"}` + "\n"
	if string(got) != want {
		t.Fatalf("got %s", got)
	}
}
