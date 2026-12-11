// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package schedule runs in-process jobs until ctx is cancelled.
// One process only: a second replica runs the same job again.
// Fixed intervals, local wall-clock times, and cron expressions are different jobs.
package schedule

import (
	"context"
	"log"
	"time"
)

// Every runs fn once immediately, then after each interval, until ctx is done.
// It returns immediately. The loop runs in its own goroutine.
// interval <= 0, a nil fn, or a nil ctx does nothing.
// A panic in fn is logged and the loop continues.
func Every(ctx context.Context, interval time.Duration, fn func(context.Context)) {
	if ctx == nil || fn == nil || interval <= 0 {
		return
	}
	go Loop(ctx, interval, fn)
}

// Loop is Every on the caller's goroutine. It returns when ctx is done.
func Loop(ctx context.Context, interval time.Duration, fn func(context.Context)) {
	if ctx == nil || fn == nil || interval <= 0 {
		return
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		call(ctx, fn)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Daily runs fn at hour:minute in loc, once per local day, until ctx is done.
// It waits for the next clock; it does not run at startup.
// loc nil means UTC. hour must be 0–23 and minute 0–59, otherwise it does nothing.
// A missing local time (DST spring-forward) is normalized by time.Date.
// An ambiguous local time (DST fall-back) uses the earlier offset.
// If fn runs past the next day's slot, that slot is skipped.
func Daily(ctx context.Context, loc *time.Location, hour, minute int, fn func(context.Context)) {
	if ctx == nil || fn == nil || hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return
	}
	if loc == nil {
		loc = time.UTC
	}
	go func() {
		for {
			wait := time.Until(nextLocal(time.Now(), loc, hour, minute))
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
				call(ctx, fn)
			}
		}
	}()
}

func nextLocal(now time.Time, loc *time.Location, hour, minute int) time.Time {
	local := now.In(loc)
	y, m, d := local.Date()
	cand := time.Date(y, m, d, hour, minute, 0, 0, loc)
	if !cand.After(now) {
		cand = time.Date(y, m, d+1, hour, minute, 0, 0, loc)
	}
	return cand
}

func call(ctx context.Context, fn func(context.Context)) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("schedule: job panic: %v", r)
		}
	}()
	if ctx.Err() != nil {
		return
	}
	fn(ctx)
}
