// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Command writeversion writes /app/version.json for GET /version.
// Docker builds it in the Go stage and copies the binary into the final image.
//
//	PRODUCT=kknotify GIT_COMMIT=abc GIT_VERSION=dev BUILT_AT= writeversion /app/version.json
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] == "" {
		fmt.Fprintln(os.Stderr, "destination path required")
		os.Exit(1)
	}
	if err := write(os.Args[1], os.Getenv, time.Now().UTC()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func write(dest string, getenv func(string) string, now time.Time) error {
	body, err := json.Marshal(struct {
		Product string `json:"product"`
		Version string `json:"version"`
		Commit  string `json:"commit"`
		BuiltAt string `json:"built_at"`
	}{
		Product: safe(getenv("PRODUCT"), "unknown"),
		Version: safe(getenv("GIT_VERSION"), "dev"),
		Commit:  safe(getenv("GIT_COMMIT"), "unknown"),
		BuiltAt: builtAt(getenv("BUILT_AT"), now),
	})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, append(body, '\n'), 0o644)
}

func safe(value, fallback string) string {
	if value == "" || len(value) > 80 {
		return fallback
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '.' || c == '_' || c == '+' || c == '/' || c == '-':
		default:
			return fallback
		}
	}
	return value
}

func builtAt(value string, now time.Time) string {
	if len(value) == len("2006-01-02T15:04:05Z") && validBuiltAt(value) {
		return value
	}
	return now.UTC().Format("2006-01-02T15:04:05Z")
}

func validBuiltAt(value string) bool {
	_, err := time.Parse("2006-01-02T15:04:05Z", value)
	return err == nil
}
