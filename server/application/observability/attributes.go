// Package observability holds the span attributes and metrics that more than one service uses. It doesn't know the
// services. Every package keeps a tracer of its own, see docs/architecture/observability.md.
package observability

import "go.opentelemetry.io/otel/attribute"

// Span attribute keys, see docs/architecture/observability.md.
const (
	AttrSceneID           = attribute.Key("scene.id")
	AttrCampaignID        = attribute.Key("campaign.id")
	AttrVariantID         = attribute.Key("scene.variant.id")
	AttrSceneTarget       = attribute.Key("scene.target")
	AttrEntityID          = attribute.Key("entity.id")
	AttrDeviceID          = attribute.Key("device.id")
	AttrDeviceKind        = attribute.Key("device.kind")
	AttrDeviceIntegration = attribute.Key("device.integration")
	AttrDeviceCount       = attribute.Key("device.count")
)
