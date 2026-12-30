// Package lights is what every light integration has in common: a [Light] with the capabilities it has, the [Action] it
// can be told to carry out, and [Fit], which turns a scene's instruction into an action that light can carry out.
//
// See docs/architecture/scene-service.md, Light providers.
package lights

import "slices"

// Capability is something a light can do besides turning on and off, which every light can.
type Capability string

// Capability constants.
const (
	CapabilityBrightness       Capability = "brightness"        // CapabilityBrightness means the light can be dimmed.
	CapabilityColor            Capability = "color"             // CapabilityColor means the light can show any colour.
	CapabilityColorTemperature Capability = "color_temperature" // CapabilityColorTemperature means the light can go from warm to cool white.
	CapabilityFade             Capability = "fade"              // CapabilityFade means the light can change over time.
	CapabilityEffects          Capability = "effects"           // CapabilityEffects means the light has the effects in [Light.Effects].
)

// Light is a light, or a group of lights, as its integration knows it now.
type Light struct {
	ID           string // Unique within the integration, what a room device names
	Name         string // Human readable name, can be empty
	Reachable    bool   // Whether the integration can reach the light
	Capabilities []Capability
	Effects      []string // Names of the effects, only used with [CapabilityEffects]
}

// Has reports whether the light has a capability.
func (l *Light) Has(capability Capability) bool {
	return slices.Contains(l.Capabilities, capability)
}
