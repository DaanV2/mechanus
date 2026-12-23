package scenes

import (
	"context"
	"time"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Operations on a device, the values of the "operation" metric attribute.
const (
	operationApply  = "apply"  // A scene instruction
	operationUpdate = "update" // A live battle map change: a moved token or camera
)

var (
	meter = otel.Meter("github.com/DaanV2/mechanus/server/application/services/scenes")

	// The instruments record nothing until a meter provider is set. Creating them only fails for an invalid
	// name, which the tests would catch.
	instructionDuration, _ = meter.Float64Histogram("mechanus.device.instruction.duration",
		metric.WithDescription("Time it took to instruct a device"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10),
	)
	instructionFailures, _ = meter.Int64Counter("mechanus.device.instruction.failures",
		metric.WithDescription("Instructions that did not reach their device"),
		metric.WithUnit("{instruction}"),
	)
)

// deviceAttributes are the attributes of the device metrics. All of them are bounded: no device or scene ids.
func deviceAttributes(operation string, kind devices.Kind, integration string) metric.MeasurementOption {
	return metric.WithAttributes(
		attribute.String("operation", operation),
		attrDeviceKind.String(string(kind)),
		attrDeviceIntegration.String(integration),
	)
}

// recordInstruction measures one instruction sent to a device, err is what it failed with.
func recordInstruction(ctx context.Context, operation string, kind devices.Kind, integration string, started time.Time, err error) {
	attributes := deviceAttributes(operation, kind, integration)
	instructionDuration.Record(ctx, time.Since(started).Seconds(), attributes)
	if err != nil {
		instructionFailures.Add(ctx, 1, attributes)
	}
}
