// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package schedule

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestEveryRunsNowThenAgain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var n atomic.Int32
	Every(ctx, 20*time.Millisecond, func(context.Context) { n.Add(1) })
	deadline := time.Now().Add(400 * time.Millisecond)
	for n.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n.Load() < 2 {
		t.Fatalf("runs = %d, want at least 2", n.Load())
	}
	cancel()
	stopped := n.Load()
	time.Sleep(60 * time.Millisecond)
	if n.Load() > stopped+1 {
		t.Fatalf("kept running after cancel: %d -> %d", stopped, n.Load())
	}
}

func TestEveryContinuesAfterPanic(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var n atomic.Int32
	Every(ctx, 15*time.Millisecond, func(context.Context) {
		if n.Add(1) == 1 {
			panic("boom")
		}
	})
	deadline := time.Now().Add(400 * time.Millisecond)
	for n.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n.Load() < 2 {
		t.Fatalf("runs = %d, want at least 2 after panic", n.Load())
	}
}

func TestNextLocalTomorrowWhenClockPassed(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 11, 9, 10, 0, 0, 0, loc)
	got := nextLocal(now, loc, 9, 0)
	want := time.Date(2026, 11, 10, 9, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("got %s want %s", got, want)
	}
	early := time.Date(2026, 11, 9, 8, 0, 0, 0, loc)
	got = nextLocal(early, loc, 9, 0)
	want = time.Date(2026, 11, 9, 9, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestDailyRejectsBadClock(t *testing.T) {
	Daily(context.Background(), time.UTC, 24, 0, func(context.Context) {})
	Daily(nil, time.UTC, 1, 0, func(context.Context) {})
}

func TestExprRejectsBadSpec(t *testing.T) {
	err := Expr(context.Background(), time.UTC, "not a cron", func(context.Context) {})
	if err == nil {
		t.Fatal("expected error")
	}
	if err := Expr(nil, time.UTC, "* * * * *", func(context.Context) {}); err == nil {
		t.Fatal("expected error for nil ctx")
	}
}

func TestNextSixField(t *testing.T) {
	from := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC)
	got, err := Next("0 0 3 * * *", true, from)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("got %s want %s", got, want)
	}
}
