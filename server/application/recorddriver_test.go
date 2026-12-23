package application_test

import (
	"context"
	"sync"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
)

type recordingDriver struct {
	integration string
	lock        sync.Mutex
	applied     []applied
}

type applied struct {
	device      string
	target      string
	instruction scenes.Instruction
}

func (d *recordingDriver) Integration() string { return d.integration }

func (d *recordingDriver) Apply(_ context.Context, _ scenes.Ref, target string, device *devices.Device, ins scenes.Instruction) error {
	d.lock.Lock()
	defer d.lock.Unlock()

	d.applied = append(d.applied, applied{device.ID, target, ins})

	return nil
}
