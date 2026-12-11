// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ListenAddr        string
	BaseURL           string
	DatabaseURL       string
	SessionSecret     string
	EncryptionKey     []byte
	BootstrapUsername string
	BootstrapPassword string
	BootstrapEmail    string
	ES                ESConfig
	Worker            WorkerConfig
}

type ESConfig struct {
	URL           string
	Username      string
	Password      string
	UseSSL        bool
	SkipVerify    bool
	CACertificate string
	QueryTimeout  int
}

type WorkerConfig struct {
	Enabled        bool
	CheckInterval  int
	RetryTimes     int
	BatchSize      int
	MaxConcurrency int
	AlertTimeout   int
}

func Load() (*Config, error) {
	dbURL := env("DATABASE_URL", "")
	if dbURL == "" {
		dbURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
			env("DB_USER", "postgres"),
			env("DB_PASSWORD", "postgres"),
			env("DB_HOST", "kkelk-postgres"),
			env("DB_PORT", "5432"),
			env("DB_NAME", "elk_helper"),
			env("DB_SSLMODE", "disable"),
		)
	}
	secret := env("SESSION_SECRET", env("JWT_SECRET", ""))
	if len(secret) < 16 {
		return nil, fmt.Errorf("SESSION_SECRET (or JWT_SECRET) must be at least 16 characters")
	}
	enc, err := parseKey(env("APP_ENCRYPTION_KEY", ""))
	if err != nil {
		return nil, err
	}
	esURL := env("ES_URL", "http://localhost:9200")
	cfg := &Config{
		ListenAddr:        env("LISTEN_ADDR", ":8080"),
		BaseURL:           strings.TrimRight(env("KKELK_BASE_URL", env("BASE_URL", "http://localhost:8096")), "/"),
		DatabaseURL:       dbURL,
		SessionSecret:     secret,
		EncryptionKey:     enc,
		BootstrapUsername: env("ADMIN_USERNAME", "admin"),
		BootstrapPassword: env("ADMIN_PASSWORD", "admin123"),
		BootstrapEmail:    env("ADMIN_EMAIL", "admin@devops.io"),
		ES: ESConfig{
			URL:           esURL,
			Username:      env("ES_USERNAME", ""),
			Password:      env("ES_PASSWORD", ""),
			UseSSL:        envBool("ES_USE_SSL", strings.HasPrefix(esURL, "https://")),
			SkipVerify:    envBool("ES_SKIP_VERIFY", false),
			CACertificate: env("ES_CA_CERTIFICATE", ""),
			QueryTimeout:  envInt("ES_QUERY_TIMEOUT_SECONDS", 30),
		},
		Worker: WorkerConfig{
			Enabled:        env("WORKER_ENABLED", "true") == "true",
			CheckInterval:  envInt("WORKER_CHECK_INTERVAL", 30),
			RetryTimes:     envInt("WORKER_RETRY_TIMES", 3),
			BatchSize:      envInt("WORKER_BATCH_SIZE", 200),
			MaxConcurrency: envInt("WORKER_MAX_CONCURRENCY", 10),
			AlertTimeout:   envInt("ALERT_SEND_TIMEOUT_SECONDS", 20),
		},
	}
	Current = cfg
	return cfg, nil
}

// Current is the process config after Load.
var Current *Config

func EncKey() []byte {
	if Current == nil {
		return nil
	}
	return Current.EncryptionKey
}

func parseKey(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	b, err := base64.RawStdEncoding.DecodeString(raw)
	if err != nil {
		b, err = base64.StdEncoding.DecodeString(raw)
	}
	if err != nil {
		return nil, fmt.Errorf("APP_ENCRYPTION_KEY: %w", err)
	}
	if len(b) != 32 {
		return nil, fmt.Errorf("APP_ENCRYPTION_KEY must decode to 32 bytes (got %d)", len(b))
	}
	return b, nil
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func envBool(k string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(k)))
	if v == "" {
		return def
	}
	switch v {
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		return def
	}
}
