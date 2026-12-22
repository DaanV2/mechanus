package scenes

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/application")

// Span attribute keys, see docs/architecture/observability.md.
// TODO, move to custom semanatics package
const (
	attrSceneID           = attribute.Key("scene.id")
	attrCampaignID        = attribute.Key("campaign.id")
	attrVariantID         = attribute.Key("scene.variant.id")
	attrSceneTarget       = attribute.Key("scene.target")
	attrEntityID          = attribute.Key("entity.id")
	attrDeviceID          = attribute.Key("device.id")
	attrDeviceKind        = attribute.Key("device.kind")
	attrDeviceIntegration = attribute.Key("device.integration")
	attrDeviceCount       = attribute.Key("device.count")
)

// startSpan starts a span of this package.
func startSpan(ctx context.Context, name string, attributes ...attribute.KeyValue) (context.Context, trace.Span) {
	return tracer.Start(ctx, name, trace.WithAttributes(attributes...))
}
