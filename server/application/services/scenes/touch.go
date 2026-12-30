package scenes

import (
	"context"
	"errors"
	"fmt"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
)

// The play actions of a paired device on its touch screen. A device follows the touch setting of the room: it may
// point at the map and move the camera unless it is [devices.TouchNone], and move tokens only with
// [devices.TouchControl], as the configured user or role. The GM can lock the touch screens of all devices. All of it
// is checked under the lock of the action itself, with the room read for it.

var (
	// ErrNotAllowed is returned when whoever makes a play action may not make it.
	ErrNotAllowed = errors.New("not allowed")
	// ErrTouchLocked is returned for a touch screen while the GM locked them.
	ErrTouchLocked = fmt.Errorf("%w: touch is locked", ErrNotAllowed)
)

// MoveEntityByTouch is [SceneService.MoveEntityOn] made on the touch screen of a device, with the rights of the user
// or role the room gives it, which is also returned.
func (s *SceneService) MoveEntityByTouch(ctx context.Context, screenID, deviceID, entityID string, position vectors.Vector2D) (Change, string, error) {
	ctx, span := startSpan(ctx, "scenes.MoveEntity", semconv.DeviceID.String(screenID), semconv.EntityID.String(entityID))
	defer span.End()

	var actor string
	change, err := s.tell(ctx, func() (*pending, error) {
		room, device, err := s.touching(ctx, deviceID)
		if err != nil {
			return nil, err
		}
		if device.TouchMode() != devices.TouchControl {
			return nil, fmt.Errorf("moving tokens: %w, this device's touch setting is %q", ErrNotAllowed, device.TouchMode())
		}
		room, _, err = s.battleMapTargetsOf(ctx, room, screenID)
		if err != nil {
			return nil, err
		}
		// The rights stay inside this move: the connection itself stays a device, which sees no more than before
		actor = device.TouchRole.String()
		if device.TouchRole != roles.GM {
			actor = device.TouchUser
			if err := s.active.State.CheckControl(actor, entityID); err != nil {
				return nil, err
			}
		}

		return s.moveEntity(ctx, room, entityID, position)
	})

	return change, actor, err
}

// SetCameraByTouch is [SceneService.SetCamera] made on the touch screen of a device.
func (s *SceneService) SetCameraByTouch(ctx context.Context, screenID, deviceID string, camera scenes.Camera) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetCamera", semconv.DeviceID.String(screenID))
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		room, _, err := s.touching(ctx, deviceID)
		if err != nil {
			return nil, err
		}
		if err := camera.Validate(); err != nil {
			return nil, err
		}

		return s.setCamera(ctx, room, screenID, camera)
	})
}

// PingByTouch is [SceneService.Ping] made on the touch screen of a device, shown under the name of the device.
func (s *SceneService) PingByTouch(ctx context.Context, screenID, deviceID string, ping scenes.Ping) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.Ping", semconv.DeviceID.String(screenID))
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		room, device, err := s.touching(ctx, deviceID)
		if err != nil {
			return nil, err
		}
		ping.Name = device.Name
		if err := scenes.ValidatePosition(ping.Position); err != nil {
			return nil, err
		}

		return s.pointAt(ctx, room, screenID, showPing(ping))
	})
}

// MeasureByTouch is [SceneService.Measure] made on the touch screen of a device, shown under the name of the device.
func (s *SceneService) MeasureByTouch(ctx context.Context, screenID, deviceID string, m scenes.Measurement) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.Measure", semconv.DeviceID.String(screenID))
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		room, device, err := s.touching(ctx, deviceID)
		if err != nil {
			return nil, err
		}
		m.Name = device.Name
		if err := validateMeasurement(m); err != nil {
			return nil, err
		}

		return s.pointAt(ctx, room, screenID, showMeasurement(m))
	})
}

// touching returns the room and the settings of a paired device that wants to use its touch screen, and refuses while
// the GM locked them or the room ignores its touch screen. A device the room doesn't know has the defaults. The caller
// holds the lock.
func (s *SceneService) touching(ctx context.Context, deviceID string) (*devices.Room, *devices.Device, error) {
	room, err := s.room(ctx)
	if err != nil {
		return nil, nil, err
	}
	device, ok := room.Devices[deviceID]
	if !ok {
		device = &devices.Device{ID: deviceID}
	}
	if s.active != nil && s.active.State.TouchLocked {
		return nil, nil, ErrTouchLocked
	}
	if device.TouchMode() == devices.TouchNone {
		return nil, nil, fmt.Errorf("%w: touch is off for this device", ErrNotAllowed)
	}

	return room, device, nil
}
