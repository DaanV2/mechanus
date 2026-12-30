// Package virtual is a light integration without hardware: a few pretend lights that log what they are told, to try
// scenes with and as the example of a light provider.
package virtual

import "github.com/DaanV2/mechanus/server/infrastructure/config"

var (
	// ConfigSet is the configuration set for the virtual integration.
	ConfigSet  = config.New("integrations.virtual")
	LightsFlag = ConfigSet.Bool("integrations.virtual.lights", false, "Adds pretend lights (color, white, dimmable, switch) that log what they are told, to try scenes without hardware")
)

// Config holds the settings of the virtual integration.
type Config struct {
	Lights bool // Whether there are pretend lights
}

// GetConfig retrieves the settings of the virtual integration.
func GetConfig() Config {
	return Config{Lights: LightsFlag.Value()}
}
