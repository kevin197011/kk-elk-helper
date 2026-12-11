// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package ratelimit

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	l := New(2, time.Minute)
	if !l.Allow("a") || !l.Allow("a") {
		t.Fatal("first two must pass")
	}
	if l.Allow("a") {
		t.Fatal("third must block")
	}
	if !l.Allow("b") {
		t.Fatal("other key independent")
	}
	l.Reset("a")
	if !l.Allow("a") {
		t.Fatal("reset must allow")
	}
	if !(*Limiter)(nil).Allow("x") {
		t.Fatal("nil Allow must be true")
	}
}

func TestLoginKey(t *testing.T) {
	if LoginKey("  admin ") != "u:admin" {
		t.Fatalf("got %q", LoginKey("  admin "))
	}
	if NewLogin().limit != DefaultLoginLimit || NewLogin().window != DefaultLoginWindow {
		t.Fatal("NewLogin defaults")
	}
}
