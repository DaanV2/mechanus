package hue

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/DaanV2/mechanus/server/infrastructure/config"
)

var (
	// ConfigSet is the configuration set for the Philips Hue integration.
	ConfigSet  = config.New("integrations.hue")
	BridgeFlag = ConfigSet.String("integrations.hue.bridge", "", "IP address or host name of the Philips Hue bridge, e.g. 192.168.1.20. Empty disables the Philips Hue integration")
	AppKeyFlag = ConfigSet.String("integrations.hue.app-key", "", "Application key of the Philips Hue bridge, see the integrations documentation on how to get one. Empty disables the Philips Hue integration")
)

// ErrInvalidBridge is returned when the bridge address cannot be used.
var ErrInvalidBridge = errors.New("invalid hue bridge address, expected an IP address or host name such as 192.168.1.20")

// Config holds the settings of the Philips Hue integration.
type Config struct {
	Bridge string // Address of the bridge, without scheme
	AppKey string
}

// GetConfig retrieves the settings of the Philips Hue integration.
func GetConfig() Config {
	return Config{
		Bridge: BridgeFlag.Value(),
		AppKey: AppKeyFlag.Value(),
	}
}

// Enabled returns true when both a bridge and an application key are configured.
func (c *Config) Enabled() bool {
	return c.Bridge != "" && c.AppKey != ""
}

// Validate checks if the bridge address can be used. The address itself is left out of the error, in case a key was
// put there by mistake.
func (c *Config) Validate() error {
	u, err := url.Parse("https://" + c.Bridge)
	if err != nil || u.Host == "" || u.Host != c.Bridge {
		return fmt.Errorf("%w, without scheme or path", ErrInvalidBridge)
	}

	return nil
}
