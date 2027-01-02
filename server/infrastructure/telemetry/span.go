package telemetry

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/charmbracelet/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// tracerName names the tracer of the spans started through this package.
const tracerName = "github.com/DaanV2/mechanus/server/infrastructure/telemetry"

// Span starts a new span with the attributes and returns a context containing the span.
func Span(ctx context.Context, name string, attributes ...attribute.KeyValue) (context.Context, trace.Span) {
	return otel.Tracer(tracerName).Start(ctx, name, trace.WithAttributes(attributes...))
}

// SpanLogger starts a new span and returns a context containing the span and a SpanLogger.
func SpanLogger(ctx context.Context, name string, attributes ...attribute.KeyValue) (context.Context, trace.Span, *log.Logger) {
	ctx, span := Span(ctx, name, attributes...)
	logger := logging.From(ctx)

	if len(attributes) > 0 {
		logger = logger.With(otelToCharmlogAttrs(attributes)...)
	}
	logger = logging.InjectTrace(logger, span)
	ctx = logging.Context(ctx, logger)

	return ctx, span, logger
}

func otelToCharmlogAttrs(attrs []attribute.KeyValue) []any {
	charmlogAttrs := make([]any, 0, len(attrs)*2)
	for _, attr := range attrs {
		charmlogAttrs = append(charmlogAttrs, string(attr.Key), attr.Value.AsInterface())
	}

	return charmlogAttrs
}
