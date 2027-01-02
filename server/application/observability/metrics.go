package observability

import (
	"context"
	"time"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"github.com/DaanV2/mechanus/server/pkg/must"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Operations on a device, the values of the "operation" metric attribute.
const (
	OperationApply  = "apply"  // A scene instruction
	OperationUpdate = "update" // A live battle map change: a moved token or camera
)

var (
	bucketBoundries []float64 = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

	// The instruments record nothing until a meter provider is set. Creating them only fails for an invalid
	// name, which the tests would catch.
	instructionDuration metric.Float64Histogram
	instructionFailures metric.Int64Counter
)

func init() {
	meter := otel.Meter("github.com/DaanV2/mechanus/server/application/observability")

	instructionDuration = must.Do(meter.Float64Histogram("mechanus.device.instruction.duration",
		metric.WithDescription("Time it took to instruct a device"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(bucketBoundries...),
	))

	instructionFailures = must.Do(meter.Int64Counter("mechanus.device.instruction.failures",
		metric.WithDescription("Instructions that did not reach their device"),
		metric.WithUnit("{instruction}"),
	))
}

// RecordInstruction measures one instruction sent to a device, err is what it failed with.
func RecordInstruction(ctx context.Context, operation string, kind devices.Kind, integration string, started time.Time, err error) {
	instructionDuration.Record(ctx, time.Since(started).Seconds(), deviceAttributes(operation, kind, integration))
	if err != nil {
		RecordUnsent(ctx, operation, kind, integration)
	}
}

// RecordUnsent counts an instruction that failed, without a duration: for one that was never sent.
func RecordUnsent(ctx context.Context, operation string, kind devices.Kind, integration string) {
	instructionFailures.Add(ctx, 1, deviceAttributes(operation, kind, integration))
}

// deviceAttributes are the attributes of the device metrics. All of them are bounded: no device or scene ids.
func deviceAttributes(operation string, kind devices.Kind, integration string) metric.MeasurementOption {
	return metric.WithAttributes(
		attribute.String("operation", operation),
		semconv.DeviceKind.String(string(kind)),
		semconv.DeviceIntegration.String(integration),
	)
}
