// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package otelx

import (
	"context"
	"errors"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestStartChatRecordsGenAIAttrs(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(prev)
		_ = tp.Shutdown(context.Background())
	})

	ctx, span := StartChat(context.Background(), "openai", "gpt-4o-mini")
	EndChat(span, 12, 34, nil)
	_ = ctx

	spans := sr.Ended()
	if len(spans) != 1 {
		t.Fatalf("spans=%d", len(spans))
	}
	got := map[string]any{}
	for _, a := range spans[0].Attributes() {
		got[string(a.Key)] = a.Value.AsInterface()
	}
	for k, want := range map[string]any{
		"gen_ai.operation.name":      "chat",
		"gen_ai.provider.name":       "openai",
		"gen_ai.request.model":       "gpt-4o-mini",
		"gen_ai.usage.input_tokens":  int64(12),
		"gen_ai.usage.output_tokens": int64(34),
	} {
		if got[k] != want {
			t.Fatalf("%s=%v want %v (attrs=%v)", k, got[k], want, got)
		}
	}
	if spans[0].Name() != "chat gpt-4o-mini" {
		t.Fatalf("name=%q", spans[0].Name())
	}
}

func TestEndChatRecordsError(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(prev)
		_ = tp.Shutdown(context.Background())
	})

	_, span := StartChat(context.Background(), "", "")
	EndChat(span, 0, 0, errors.New("boom"))
	spans := sr.Ended()
	if len(spans) != 1 || spans[0].Status().Code.String() != "Error" {
		t.Fatalf("status=%v", spans)
	}
}

func TestStartChatNoopWhenDisabled(t *testing.T) {
	t.Setenv("OTEL_ENABLED", "")
	_, span := StartChat(context.Background(), "openai", "m")
	EndChat(span, 1, 2, nil) // must not panic
}
