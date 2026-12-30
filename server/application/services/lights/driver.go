package lights

import (
	"context"
	"errors"
	"fmt"

	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/lights"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
)

// DeviceConfigLight is the [devices.Device.Config] key that names the light of a device.
const DeviceConfigLight = "light"

var (
	// ErrNoLight is returned for a device that does not name a light.
	ErrNoLight = errors.New("the device has no light setting")
	// ErrLightNotFound is returned for a device that names a light its integration does not have.
	ErrLightNotFound = errors.New("light not found")
	// ErrUnreachable is returned for a light its integration cannot reach.
	ErrUnreachable = errors.New("light is unreachable")
)

var (
	_ appscenes.OutputDriver = &Driver{}
	_ appdevices.Checker     = &Driver{}
)

// Driver is the output driver of every light integration. It keeps nothing of its provider's lights.
type Driver struct {
	provider Provider
}

// NewDriver creates the driver for the lights of a provider.
func NewDriver(provider Provider) *Driver {
	return &Driver{provider: provider}
}

// Integration implements appscenes.OutputDriver.
func (d *Driver) Integration() string {
	return d.provider.Integration()
}

// Apply implements appscenes.OutputDriver. Instructions of other kinds are ignored. Failures are logged by the device
// monitor the driver is tracked by.
func (d *Driver) Apply(ctx context.Context, _ scenes.Ref, _ string, device *devices.Device, instruction scenes.Instruction) error {
	ins, ok := instruction.(scenes.LightInstruction)
	if !ok {
		return nil
	}

	light, err := d.light(ctx, device)
	if err != nil {
		return err
	}
	action, missing, err := lights.Fit(&ins, &light)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		logging.From(ctx).Debug("light cannot do all of the instruction",
			"deviceId", device.ID, "integration", device.Integration, "lightId", light.ID, "missing", missing)
	}
	if err := d.provider.Set(ctx, light.ID, action); err != nil {
		return fmt.Errorf("setting light %q: %w", light.ID, err)
	}

	return nil
}

// CheckDevice implements appdevices.Checker.
func (d *Driver) CheckDevice(ctx context.Context, device *devices.Device) error {
	light, err := d.light(ctx, device)
	if err != nil {
		return err
	}
	if !light.Reachable {
		return ErrUnreachable
	}

	return nil
}

// light returns the light the device names.
func (d *Driver) light(ctx context.Context, device *devices.Device) (lights.Light, error) {
	id := device.Config[DeviceConfigLight]
	if id == "" {
		return lights.Light{}, ErrNoLight
	}

	all, err := d.provider.Lights(ctx)
	if err != nil {
		return lights.Light{}, fmt.Errorf("listing lights: %w", err)
	}
	for i := range all {
		if all[i].ID == id {
			return all[i], nil
		}
	}

	return lights.Light{}, fmt.Errorf("%q: %w", id, ErrLightNotFound)
}
