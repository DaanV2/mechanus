package screens

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/engine/screens")

// traceMessage starts the span of a client message and returns the function that ends it. A connection lasts
// for hours, so every message is a trace of its own, linked to the trace of the connection. Pings and unknown
// messages aren't traced.
func (s *ScreenHandler) traceMessage(ctx context.Context, listener *ScreenConn, msg *screensv1.ClientMessage) (_ context.Context, end func(error)) {
	name := messageSpanName(msg)
	if name == "" {
		return ctx, func(error) {}
	}

	attributes := []attribute.KeyValue{attribute.String("screen.id", s.id)}
	if info := listener.info; info != nil {
		switch info.Type {
		case devices.DeviceTypeUser:
			attributes = append(attributes, attribute.String("user.id", info.ID))
		case devices.DeviceTypeDevice:
			attributes = append(attributes, attribute.String("device.id", info.DeviceID))
		case devices.DeviceTypeUnknown:
		}
	}

	ctx, span := tracer.Start(ctx, name,
		trace.WithNewRoot(),
		trace.WithLinks(trace.LinkFromContext(ctx)),
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(attributes...),
	)

	return ctx, func(err error) { xtrace.End(span, err) }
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
	default:
		return ""
	}
}
