package scenes_test

import (
	"context"
	"sync"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// flakyDriver has no way to check a device, and fails or blocks on command.
type flakyDriver struct {
	recordingDriver

	lock    sync.Mutex
	err     error
	blocked map[string]chan struct{}
}

func (d *flakyDriver) Apply(ctx context.Context, scene scenes.Ref, target string, device *devices.Device, ins scenes.Instruction) error {
	d.lock.Lock()
	err := d.err
	release := d.blocked[device.ID]
	d.lock.Unlock()

	if release != nil {
		select {
		case <-release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err != nil {
		return err
	}

	return d.recordingDriver.Apply(ctx, scene, target, device, ins)
}

func (d *flakyDriver) setErr(err error) {
	d.lock.Lock()
	defer d.lock.Unlock()

	d.err = err
}
