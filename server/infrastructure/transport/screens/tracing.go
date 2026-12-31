package screens

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/devices"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/infrastructure/transport/screens")

// traceMessage starts the span of a client message, the caller ends it. A connection lasts for hours, so every
// message is a trace of its own, linked to the trace of the connection. Pings and unknown messages aren't
// traced, they get a span that records nothing.
func traceMessage(ctx context.Context, screenID string, listener *ScreenConn, msg *screensv1.ClientMessage) (context.Context, trace.Span) {
	name := messageSpanName(msg)
	if name == "" {
		return ctx, noop.Span{} // Not the span on ctx: ending that one would end the trace of the connection
	}

	attributes := []attribute.KeyValue{attribute.String("screen.id", screenID)}
	if info := listener.info; info != nil {
		switch info.Type {
		case devices.DeviceTypeUser:
			attributes = append(attributes, attribute.String("user.id", info.ID))
		case devices.DeviceTypeDevice:
			attributes = append(attributes, attribute.String("device.id", info.DeviceID))
		case devices.DeviceTypeUnknown:
		}
	}

	return tracer.Start(ctx, name,
		trace.WithNewRoot(),
		trace.WithLinks(trace.LinkFromContext(ctx)),
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(attributes...),
	)
}

// messageSpanName returns the span name of a client message, empty for messages that aren't traced.
func messageSpanName(msg *screensv1.ClientMessage) string {
	switch msg.GetAction().(type) {
	case *screensv1.ClientMessage_InitialSetupRequest:
		return "screen.InitialSetup"
	case *screensv1.ClientMessage_MoveEntity:
		return "screen.MoveEntity"
	case *screensv1.ClientMessage_SetCamera:
		return "screen.SetCamera"
	case *screensv1.ClientMessage_ChangeFog:
		return "screen.ChangeFog"
	default:
		return ""
	}
}
