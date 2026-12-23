package semconv

import (
	"go.opentelemetry.io/otel/attribute"
)

// Span attribute keys, see docs/architecture/observability.md.
const (
	//go:fix inline
	AttrSceneID = SceneID
	SceneID     = attribute.Key("scene.id")
	//go:fix inline
	AttrCampaignID = CampaignID
	CampaignID     = attribute.Key("campaign.id")
	//go:fix inline
	AttrVariantID = VariantID
	VariantID     = attribute.Key("scene.variant.id")
	//go:fix inline
	AttrSceneTarget = SceneTarget
	SceneTarget     = attribute.Key("scene.target")
	//go:fix inline
	AttrEntityID = EntityID
	EntityID     = attribute.Key("entity.id")
	//go:fix inline
	AttrDeviceID = DeviceID
	DeviceID     = attribute.Key("device.id")
	//go:fix inline
	AttrDeviceKind = DeviceKind
	DeviceKind     = attribute.Key("device.kind")
	//go:fix inline
	AttrDeviceIntegration = DeviceIntegration
	DeviceIntegration     = attribute.Key("device.integration")
	//go:fix inline
	AttrDeviceCount = DeviceCount
	DeviceCount     = attribute.Key("device.count")
)
