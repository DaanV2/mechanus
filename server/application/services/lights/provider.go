// Package lights drives light devices: a [Provider] per integration knows its lights, and the [Driver] on top of it
// brings a scene's instructions to them.
package lights

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/lights"
)

// Provider is the lights of one integration (a Hue bridge, Home Assistant, a Matter fabric). Implementations live in
// infrastructure. Connecting is theirs: they take their settings from the config set integrations.<integration> and can
// implement the lifecycle hooks.
type Provider interface {
	// Integration returns the integration identifier, see devices.Integration*.
	Integration() string
	// Lights returns every light as it is known now, with whether it can be reached. It is called for every
	// instruction and status read, so answer from memory and refresh that in the background. An error means the
	// integration itself cannot be reached. Must be safe for concurrent use and return when ctx is done.
	Lights(ctx context.Context) ([]lights.Light, error)
	// Set carries out an action on a light. The action only holds what the light has the capabilities for; a
	// temperature still has to be clamped to the range of the light itself. Must be safe
	// for concurrent use and return when ctx is done. Rate limits of the integration are the provider's to keep.
	Set(ctx context.Context, lightID string, action lights.Action) error
}
