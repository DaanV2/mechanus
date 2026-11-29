// Package xtrace holds helpers for OpenTelemetry spans.
package xtrace

import (
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Fail records err on the span and marks it as failed, a nil err leaves the span as it is. Call it where the
// failure happens, and end the span with a plain `defer span.End()`.
func Fail(span trace.Span, err error) {
	if err == nil {
		return
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}
