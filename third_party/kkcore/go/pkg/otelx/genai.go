// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package otelx

import (
	"context"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// StartChat opens a GenAI chat span (OTel GenAI semantic conventions).
// Safe when export is off: the global provider is a noop.
func StartChat(ctx context.Context, provider, model string) (context.Context, trace.Span) {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		provider = "openai"
	}
	model = strings.TrimSpace(model)
	if model == "" {
		model = "unknown"
	}
	name := "chat " + model
	return otel.Tracer("kkcore/otelx").Start(ctx, name,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			attribute.String("gen_ai.operation.name", "chat"),
			attribute.String("gen_ai.provider.name", provider),
			attribute.String("gen_ai.request.model", model),
		),
	)
}

// EndChat records usage (when known) and ends the span.
func EndChat(span trace.Span, inputTokens, outputTokens int, err error) {
	if span == nil {
		return
	}
	if inputTokens > 0 {
		span.SetAttributes(attribute.Int("gen_ai.usage.input_tokens", inputTokens))
	}
	if outputTokens > 0 {
		span.SetAttributes(attribute.Int("gen_ai.usage.output_tokens", outputTokens))
	}
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}
