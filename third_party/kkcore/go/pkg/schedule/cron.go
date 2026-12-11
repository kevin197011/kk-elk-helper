// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package schedule

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// Expr runs fn on one cron spec until ctx is done.
// A 6-field spec (seconds first) uses the seconds parser. Otherwise the spec is five fields.
// loc nil means UTC. An empty spec or a spec cron cannot parse returns an error and starts nothing.
func Expr(ctx context.Context, loc *time.Location, spec string, fn func(context.Context)) error {
	spec = strings.TrimSpace(spec)
	if ctx == nil || fn == nil || spec == "" {
		return errors.New("schedule: missing cron spec")
	}
	g := Open(loc, len(strings.Fields(spec)) >= 6)
	if _, err := g.Add(spec, fn); err != nil {
		return err
	}
	g.Start()
	go func() {
		<-ctx.Done()
		g.Stop()
	}()
	return nil
}

// Group is a cron that can add and remove jobs while it runs.
// One process only. Stop waits for the in-flight job.
type Group struct {
	c *cron.Cron
}

// Open builds a group. withSeconds selects the 6-field parser. loc nil means UTC.
// Jobs do not run until Start.
func Open(loc *time.Location, withSeconds bool) *Group {
	if loc == nil {
		loc = time.UTC
	}
	opts := []cron.Option{cron.WithLocation(loc)}
	if withSeconds {
		opts = append(opts, cron.WithSeconds())
	}
	return &Group{c: cron.New(opts...)}
}

// Add registers spec. The id is passed to Remove. fn is called with context.Background.
// A panic in fn is logged and the group keeps running.
func (g *Group) Add(spec string, fn func(context.Context)) (int, error) {
	if g == nil || g.c == nil || fn == nil {
		return 0, errors.New("schedule: missing cron job")
	}
	id, err := g.c.AddFunc(spec, func() { call(context.Background(), fn) })
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

// Remove drops a job id returned by Add. An unknown id does nothing.
func (g *Group) Remove(id int) {
	if g == nil || g.c == nil {
		return
	}
	g.c.Remove(cron.EntryID(id))
}

// Start begins the jobs.
func (g *Group) Start() {
	if g == nil || g.c == nil {
		return
	}
	g.c.Start()
}

// Stop stops new jobs and waits for the one that is running.
func (g *Group) Stop() {
	if g == nil || g.c == nil {
		return
	}
	<-g.c.Stop().Done()
}

// Next returns the first time spec fires after from.
// withSeconds selects the 6-field parser.
func Next(spec string, withSeconds bool, from time.Time) (time.Time, error) {
	fields := cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow
	if withSeconds {
		fields = cron.Second | fields
	}
	sch, err := cron.NewParser(fields).Parse(strings.TrimSpace(spec))
	if err != nil {
		return time.Time{}, err
	}
	return sch.Next(from), nil
}
