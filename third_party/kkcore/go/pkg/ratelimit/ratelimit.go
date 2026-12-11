// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package ratelimit is an in-process sliding window (single instance only).
package ratelimit

import (
	"strings"
	"sync"
	"time"
)

const (
	DefaultLoginLimit  = 8
	DefaultLoginWindow = 15 * time.Minute
	// Message is the 429 body for local login.
	Message = "too many login attempts"
)

// Limiter is an in-process sliding window (ponytail: single instance only).
type Limiter struct {
	mu      sync.Mutex
	attempt map[string][]time.Time
	limit   int
	window  time.Duration
}

func New(limit int, window time.Duration) *Limiter {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &Limiter{attempt: map[string][]time.Time{}, limit: limit, window: window}
}

// NewLogin is 8 attempts / 15 minutes (platform local-login default).
func NewLogin() *Limiter {
	return New(DefaultLoginLimit, DefaultLoginWindow)
}

// LoginKey is username-only so X-Forwarded-For cannot rotate the bucket.
func LoginKey(username string) string {
	return "u:" + strings.TrimSpace(username)
}

func (l *Limiter) Allow(key string) bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	cut := now.Add(-l.window)
	var kept []time.Time
	for _, t := range l.attempt[key] {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.limit {
		l.attempt[key] = kept
		return false
	}
	l.attempt[key] = append(kept, now)
	if len(l.attempt) > 4096 {
		l.dropStale(cut)
	}
	return true
}

func (l *Limiter) dropStale(cut time.Time) {
	for k, ts := range l.attempt {
		alive := false
		for _, t := range ts {
			if t.After(cut) {
				alive = true
				break
			}
		}
		if !alive {
			delete(l.attempt, k)
		}
	}
}

func (l *Limiter) Reset(key string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	delete(l.attempt, key)
	l.mu.Unlock()
}
