// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package otelx is the shared OpenTelemetry setup for KK Go processes.
//
// Export is off unless OTEL_ENABLED is 1, true, yes, or on. The default
// path does not create exporters. A saved console row (Attach) overrides
// those variables before Start. Saving again calls Reload so the running
// process picks up the new switch, endpoint, and service name.
package otelx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

var (
	mu          sync.Mutex
	product     string
	chosen      string
	live        bool
	stopFn      = func(context.Context) error { return nil }
	signalOnce  sync.Once
	runtimeOnce sync.Once
)

// Enabled reports whether this process should export telemetry.
func Enabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("OTEL_ENABLED"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// Active reports whether exporters are installed in this process.
func Active() bool {
	mu.Lock()
	defer mu.Unlock()
	return live
}

// Start installs the global trace and meter providers when enabled.
// The returned function always flushes the providers that are live at
// call time. Calling Start again keeps those providers; call Reload to
// rebuild them after the environment changes.
func Start(ctx context.Context, service string) func(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	if s := strings.TrimSpace(service); s != "" {
		product = s
	}
	signalOnce.Do(func() { go flushOnSignal() })
	if !live && Enabled() {
		chosen = serviceName(product)
		stopFn = boot(ctx, chosen)
		live = true
	}
	ensureEnvLogs()
	return flushLive
}

// Reload shuts down the current providers and, when enabled, boots new
// ones from the current OTEL_* environment. Call it after Apply.
// A failed flush of the previous exporter is logged and ignored so a
// dead collector cannot block turning export off.
func Reload(ctx context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	if err := stopFn(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "otel: shutdown previous: %v\n", err)
	}
	stopFn = func(context.Context) error { return nil }
	live = false
	otel.SetTracerProvider(tracenoop.NewTracerProvider())
	otel.SetMeterProvider(metricnoop.NewMeterProvider())
	if !Enabled() {
		return nil
	}
	chosen = serviceName(product)
	stopFn = boot(ctx, chosen)
	live = true
	return nil
}

// Use adds HTTP server spans on r. The middleware stays registered even
// when export is off; the filter skips probes and skips work while disabled.
func Use(r interface {
	Use(middlewares ...func(http.Handler) http.Handler)
}) {
	Start(context.Background(), "")
	mu.Lock()
	name := chosen
	if name == "" {
		name = serviceName(product)
	}
	mu.Unlock()
	r.Use(otelhttp.NewMiddleware(name, otelhttp.WithFilter(func(req *http.Request) bool {
		if !Enabled() {
			return false
		}
		p := req.URL.Path
		return p != "/version" && !strings.HasSuffix(p, "/health") && !strings.HasSuffix(p, "/ready") && !strings.HasSuffix(p, "/metrics")
	})))
}

// Wrap returns an instrumented transport. A nil base uses
// http.DefaultTransport. When export is off the global provider is a noop.
func Wrap(base http.RoundTripper) http.RoundTripper {
	Start(context.Background(), "")
	if base == nil {
		base = http.DefaultTransport
	}
	return otelhttp.NewTransport(base)
}

func flushLive(ctx context.Context) error {
	flushLogs()
	mu.Lock()
	fn := stopFn
	mu.Unlock()
	return fn(ctx)
}

func boot(ctx context.Context, service string) func(context.Context) error {
	res, err := resource.New(ctx,
		resource.WithAttributes(attribute.String("service.name", service)),
		resource.WithProcess(),
	)
	if err != nil && !errors.Is(err, resource.ErrPartialResource) {
		fmt.Fprintf(os.Stderr, "otel: resource: %v\n", err)
		return func(context.Context) error { return nil }
	}

	var stops []func(context.Context) error

	traceExp, err := otlptracehttp.New(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "otel: trace exporter: %v\n", err)
	} else {
		tp := sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(traceExp),
			sdktrace.WithResource(res),
		)
		otel.SetTracerProvider(tp)
		otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		))
		stops = append(stops, tp.Shutdown)
	}

	metricExp, err := otlpmetrichttp.New(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "otel: metric exporter: %v\n", err)
	} else {
		mp := sdkmetric.NewMeterProvider(
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExp)),
			sdkmetric.WithResource(res),
		)
		otel.SetMeterProvider(mp)
		runtimeOnce.Do(func() {
			if err := runtime.Start(); err != nil {
				fmt.Fprintf(os.Stderr, "otel: runtime metrics: %v\n", err)
			}
		})
		stops = append(stops, mp.Shutdown)
	}

	return func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		var joined error
		for _, stop := range stops {
			joined = errors.Join(joined, stop(ctx))
		}
		return joined
	}
}

func flushOnSignal() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = flushLive(ctx)
}

func serviceName(service string) string {
	if s := strings.TrimSpace(os.Getenv("OTEL_SERVICE_NAME")); s != "" {
		return s
	}
	if s := strings.TrimSpace(service); s != "" {
		return s
	}
	base := filepath.Base(os.Args[0])
	return strings.TrimSuffix(base, ".exe")
}
