// Package connections holds the connections of the integrations that can be set up while the server runs.
package connections

import (
	"context"
	"sync"

	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
)

var (
	_ appscenes.OutputDriver = &driver{}
	_ appdevices.Checker     = &driver{}
)

// link is one connection of an integration: it is started once and shut down once.
type link interface {
	appscenes.OutputDriver
	appdevices.Checker
	lifecycle.AfterInitialize
	lifecycle.AfterShutDown
}

// driver stays registered for an integration and forwards to the connection of the current settings. Without one its
// devices are not configured, the same as without a driver.
type driver struct {
	integration string

	lock    sync.RWMutex // Never held while the connection is used
	current link
}

// Integration implements [appscenes.OutputDriver].
func (d *driver) Integration() string {
	return d.integration
}

// Apply implements [appscenes.OutputDriver].
func (d *driver) Apply(ctx context.Context, scene scenes.Ref, target string, device *devices.Device, instruction scenes.Instruction) error {
	current := d.link()
	if current == nil {
		return appscenes.ErrNoDriver
	}

	return current.Apply(ctx, scene, target, device, instruction)
}

// CheckDevice implements [appdevices.Checker].
func (d *driver) CheckDevice(ctx context.Context, device *devices.Device) error {
	current := d.link()
	if current == nil {
		return appscenes.ErrNoDriver
	}

	return current.CheckDevice(ctx, device)
}

func (d *driver) link() link {
	d.lock.RLock()
	defer d.lock.RUnlock()

	return d.current
}

// swap puts another connection in place and returns the one it replaces.
func (d *driver) swap(next link) link {
	d.lock.Lock()
	defer d.lock.Unlock()

	previous := d.current
	d.current = next

	return previous
}

// replace shuts the current connection down and then starts the next one: a new MQTT connection would be pushed off
// by the old one, as they share a client ID. Calls must not overlap.
func (d *driver) replace(ctx context.Context, next link) error {
	if previous := d.swap(nil); previous != nil {
		if err := previous.AfterShutDown(ctx); err != nil {
			logger.From(ctx).Warn("could not close the old connection", "integration", d.integration, "error", err)
		}
	}
	if next == nil {
		return nil
	}
	if err := next.AfterInitialize(ctx); err != nil {
		return err
	}
	d.swap(next)

	return nil
}
