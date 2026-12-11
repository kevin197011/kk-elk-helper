// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package versionstamp serves the deploy stamp written at image build.
package versionstamp

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
)

// Info is the deploy stamp shape written into /app/version.json.
type Info struct {
	Product string `json:"product"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
	BuiltAt string `json:"built_at"`
}

// Read returns the on-disk stamp, or a safe dev fallback.
func Read() Info {
	var info Info
	if err := json.Unmarshal(read(), &info); err != nil {
		return Info{Version: "dev", Commit: "unknown"}
	}
	if info.Version == "" {
		info.Version = "dev"
	}
	if info.Commit == "" {
		info.Commit = "unknown"
	}
	return info
}

// Handler is GET /version. It returns /app/version.json.
// A missing or invalid file becomes a dev stamp so the route still answers.
func Handler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(read())
}

func read() []byte {
	for _, path := range paths() {
		body, err := os.ReadFile(path)
		if err != nil || len(body) == 0 || len(body) > 4096 || !document(body) {
			continue
		}
		if body[len(body)-1] != '\n' {
			body = append(body, '\n')
		}
		return body
	}
	return []byte("{\"product\":\"\",\"version\":\"dev\",\"commit\":\"unknown\",\"built_at\":\"\"}\n")
}

func paths() []string {
	out := make([]string, 0, 4)
	if path := os.Getenv("VERSION_FILE"); path != "" {
		out = append(out, path)
	}
	out = append(out, "/app/version.json")
	if exe, err := os.Executable(); err == nil {
		out = append(out, filepath.Join(filepath.Dir(exe), "version.json"))
	}
	out = append(out, "version.json")
	return out
}

func document(body []byte) bool {
	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		return false
	}
	for _, key := range []string{"product", "version", "commit", "built_at"} {
		if _, ok := doc[key].(string); !ok {
			return false
		}
	}
	return true
}
