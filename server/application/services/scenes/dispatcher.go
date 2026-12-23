package scenes

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel/trace"
)

// Dispatcher brings instructions and live battle map changes to the devices of the room, through the driver of each
// device's integration. It knows nothing of scenes or campaigns.
type Dispatcher struct {
	rooms      RoomConfigStore
	drivers    map[string]OutputDriver
	battleMaps map[string]BattleMapDriver
	work       deviceWork
}

// NewDispatcher creates a new Dispatcher for the devices in the room. battleMaps are the drivers for live battle map
// changes, drivers the ones for instructions: one of each per integration at most.
func NewDispatcher(rooms RoomConfigStore, battleMaps []BattleMapDriver, drivers ...OutputDriver) *Dispatcher {
	d := &Dispatcher{
		rooms:      rooms,
		drivers:    make(map[string]OutputDriver, len(drivers)),
		battleMaps: make(map[string]BattleMapDriver, len(battleMaps)),
	}
	for _, driver := range drivers {
		d.drivers[driver.Integration()] = driver
	}
	for _, driver := range battleMaps {
		d.battleMaps[driver.Integration()] = driver
	}

	return d
}

// Room reads the room the devices are in.
func (d *Dispatcher) Room(ctx context.Context) (*devices.Room, error) {
	room, err := d.rooms.CurrentRoom(ctx)
	if err != nil {
		err = fmt.Errorf("loading room: %w", err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)

		return nil, err
	}

	return room, nil
}

// LayerGroups returns the layer groups of a battle map file, false when no driver can read them.
func (d *Dispatcher) LayerGroups(ctx context.Context, sceneID, ref string) ([]scenes.LayerGroup, bool) {
	for _, driver := range d.battleMaps {
		grouper, ok := driver.(LayerGrouper)
		if !ok {
			continue
		}
		groups, err := grouper.LayerGroups(sceneID, ref)
		if err != nil {
			SceneLogger.From(ctx, "sceneId", sceneID).Warn("could not read the layer groups of the battle map", "asset", ref, "error", err)

			continue
		}

		return groups, true
	}

	return nil, false
}

// Instruct queues the instructions for the devices bound to their targets. Each device gets its own in order, after
// what was queued for it before, so a slow device only holds up itself. Calls made one after the other reach every
// device in that order.
//
// The work doesn't stop when ctx is cancelled: the instructions count as sent, so a device that missed one would stay
// wrong until its next change.
func (d *Dispatcher) Instruct(ctx context.Context, room *devices.Room, scene scenes.Ref, ins scenes.Instructions) *Delivery {
	queues := deviceQueues(room, ins)
	if len(queues) == 0 {
		return newDelivery(0, nil)
	}

	// Ended by the delivery, so it includes the wait for earlier work of the devices
	ctx, span := startSpan(context.WithoutCancel(ctx), "scenes.Dispatch",
		attrSceneID.String(scene.SceneID), attrVariantID.String(scene.VariantID), attrDeviceCount.Int(len(queues)))
	delivery := newDelivery(len(queues), span)
	for i, queue := range queues {
		d.work.add(queue.device.ID, func() { delivery.report(i, d.applyQueue(ctx, scene, queue)) })
	}

	return delivery
}

// Wait returns when no device has work left, or with the error of ctx when that ends first.
func (d *Dispatcher) Wait(ctx context.Context) error {
	return d.work.wait(ctx)
}

func (d *Dispatcher) applyQueue(ctx context.Context, scene scenes.Ref, queue deviceQueue) error {
	driver, ok := d.drivers[queue.device.Integration]
	if !ok {
		// Instructions of a driver are logged by the DeviceMonitor, without one nobody else does
		SceneLogger.From(ctx, "deviceId", queue.device.ID, "integration", queue.device.Integration, "sceneId", scene.SceneID).
			Warn("could not instruct device", "error", ErrNoDriver)
		// Never sent, so these are failures without a duration
		for _, ti := range queue.instructions {
			instructionFailures.Add(ctx, 1, deviceAttributes(operationApply, ti.Instruction.Kind(), queue.device.Integration))
		}

		return fmt.Errorf("device %q (%s): %w", queue.device.ID, queue.device.Integration, ErrNoDriver)
	}

	var errs []error
	for _, ti := range queue.instructions {
		if err := driver.Apply(ctx, scene, ti.Target, queue.device, ti.Instruction); err != nil {
			errs = append(errs, fmt.Errorf("device %q: %w", queue.device.ID, err))
		}
	}

	return errors.Join(errs...)
}

// deviceQueue holds the instructions for a single device.
type deviceQueue struct {
	device       *devices.Device
	instructions []scenes.TargetedInstruction
}

// deviceQueues groups instructions by the device they are for, keeping the order of [scenes.Instructions.All].
func deviceQueues(room *devices.Room, ins scenes.Instructions) []deviceQueue {
	var queues []deviceQueue
	index := map[string]int{}
	for _, ti := range ins.All() {
		for _, device := range room.DevicesFor(ti.Target, ti.Instruction.Kind()) {
			i, ok := index[device.ID]
			if !ok {
				i = len(queues)
				index[device.ID] = i
				queues = append(queues, deviceQueue{device: device})
			}
			queues[i].instructions = append(queues[i].instructions, ti)
		}
	}

	return queues
}

// Update queues a live change for the battle map driver of every screen device bound to the targets, like
// [Dispatcher.Instruct] does for instructions. They share the queue, so a moved token can't overtake its map.
func (d *Dispatcher) Update(ctx context.Context, room *devices.Room, targets []string, update battleMapUpdate) *Delivery {
	var screens []*devices.Device
	seen := map[string]bool{}
	for _, target := range targets {
		for _, device := range room.DevicesFor(target, devices.KindScreen) {
			if _, ok := d.battleMaps[device.Integration]; ok && !seen[device.ID] {
				seen[device.ID] = true
				screens = append(screens, device)
			}
		}
	}

	ctx = context.WithoutCancel(ctx)
	delivery := newDelivery(len(screens), nil)
	for i, device := range screens {
		d.work.add(device.ID, func() {
			err := updateDevice(ctx, d.battleMaps[device.Integration], device, update)
			if err != nil {
				err = fmt.Errorf("device %q: %w", device.ID, err)
			}
			delivery.report(i, err)
		})
	}

	return delivery
}

// battleMapUpdate is a live change as it is handed to one device.
type battleMapUpdate func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error

// updateDevice hands a live change to one device, in a span of its own: like an instruction, a device that can't
// be told fails its own span, not the one of the change.
func updateDevice(ctx context.Context, driver BattleMapDriver, device *devices.Device, update battleMapUpdate) error {
	ctx, span := startSpan(ctx, "devices.Update",
		attrDeviceID.String(device.ID),
		attrDeviceIntegration.String(device.Integration),
	)
	defer span.End()

	started := time.Now()
	err := update(ctx, driver, device)
	recordInstruction(ctx, operationUpdate, device.Kind, device.Integration, started, err)
	xtrace.Fail(span, err)

	return err
}
