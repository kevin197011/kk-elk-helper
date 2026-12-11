// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package log provides unified slog setup for KK product backends.
//
// Env: LOG_LEVEL (debug|info|warn|error), LOG_FORMAT (text|json).
package log

import (
	"log/slog"
	"os"
	"strings"
)

// Options configures process-wide logging. Empty fields fall back to env vars.
type Options struct {
	Level  string
	Format string
}

// Init configures the default slog logger. Default format is text.
func Init(opts Options) *slog.Logger {
	level := ParseLevel(first(opts.Level, os.Getenv("LOG_LEVEL"), "info"))
	format := ParseFormat(first(opts.Format, os.Getenv("LOG_FORMAT"), "text"))

	handlerOpts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, handlerOpts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, handlerOpts)
	}
	l := slog.New(handler)
	slog.SetDefault(l)
	return l
}

func ParseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func ParseFormat(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "json":
		return "json"
	default:
		return "text"
	}
}

func first(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
