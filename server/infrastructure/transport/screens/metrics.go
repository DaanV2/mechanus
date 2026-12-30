package screens

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var meter = otel.Meter("github.com/DaanV2/mechanus/server/infrastructure/transport/screens")

// connections counts the open screen connections. Creating it only fails for an invalid name, which the tests
// would catch.
var connections, _ = meter.Int64UpDownCounter("mechanus.screen.connections",
	metric.WithDescription("Open screen connections"),
	metric.WithUnit("{connection}"),
)

// countConnection counts the listener as connected, until the returned function is called.
func countConnection(ctx context.Context, listener *ScreenConn) (disconnected func()) {
	connectionType := devices.DeviceTypeUnknown
	if listener.info != nil {
		connectionType = listener.info.Type
	}
	attributes := metric.WithAttributes(attribute.String("connection.type", connectionType.String()))

	ctx = context.WithoutCancel(ctx) // The connection ends after the request that opened it
	connections.Add(ctx, 1, attributes)

	return func() { connections.Add(ctx, -1, attributes) }
}
