package websocket

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

var (
	tracer = otel.Tracer("github.com/DaanV2/mechanus/server/infrastructure/transport/websocket")
	meter  = otel.Meter("github.com/DaanV2/mechanus/server/infrastructure/transport/websocket")
)

// pageConnections counts the open pages. Creating it only fails for an invalid name, which the tests would catch.
var pageConnections, _ = meter.Int64UpDownCounter("mechanus.page.connections",
	metric.WithDescription("Open pages that follow changes"),
	metric.WithUnit("{connection}"),
)

// eventConnections counts the connections of the event API.
var eventConnections, _ = meter.Int64UpDownCounter("mechanus.event_api.connections",
	metric.WithDescription("Connections of the event API"),
	metric.WithUnit("{connection}"),
)

// countEventClient counts a client of the event API as connected, until the returned function is called.
func countEventClient(ctx context.Context) (disconnected func()) {
	ctx = context.WithoutCancel(ctx)
	eventConnections.Add(ctx, 1)

	return func() { eventConnections.Add(ctx, -1) }
}

// countPage counts a page as connected, until the returned function is called.
func countPage(ctx context.Context) (disconnected func()) {
	ctx = context.WithoutCancel(ctx) // The connection ends after the request that opened it
	pageConnections.Add(ctx, 1)

	return func() { pageConnections.Add(ctx, -1) }
}
