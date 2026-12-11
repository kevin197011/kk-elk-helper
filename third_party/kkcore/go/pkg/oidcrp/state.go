// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package oidcrp

import (
	"sync"
	"time"
)

// StateStore tracks oauth state values (CSRF).
type StateStore interface {
	Put(state string)
	Consume(state string) bool
}

// MemoryState is an in-memory store (single-instance; multi-instance → DB StateStore).
type MemoryState struct {
	mu  sync.Mutex
	m   map[string]time.Time
	ttl time.Duration
}

func NewMemoryState(ttl time.Duration) *MemoryState {
	if ttl <= 0 {
		ttl = DefaultStateTTL
	}
	return &MemoryState{m: make(map[string]time.Time), ttl: ttl}
}

func (s *MemoryState) Put(state string) {
	if state == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[state] = time.Now().Add(s.ttl)
}

func (s *MemoryState) Consume(state string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.m[state]
	if !ok || time.Now().After(exp) {
		delete(s.m, state)
		return false
	}
	delete(s.m, state)
	return true
}
