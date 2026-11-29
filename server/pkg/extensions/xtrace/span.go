// Package xtrace holds helpers for OpenTelemetry spans.
package xtrace

import (
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Fail records err on the span and marks it as failed, a nil err leaves the span as it is.
func Fail(span trace.Span, err error) {
	if err == nil {
		return
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

// End ends the span, marked as failed when err is set. With a named error result:
//
//	ctx, span := tracer.Start(ctx, "area.Operation")
//	defer func() { xtrace.End(span, err) }()
func End(span trace.Span, err error) {
	Fail(span, err)
	span.End()
}
