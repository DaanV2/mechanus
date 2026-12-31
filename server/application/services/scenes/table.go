package scenes

import (
	"context"
	"errors"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
)

// Ping shows a ping on every screen showing the battle map the device shows.
func (s *SceneService) Ping(ctx context.Context, deviceID string, ping scenes.Ping) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.Ping", semconv.DeviceID.String(deviceID))
	defer span.End()

	if err := scenes.ValidatePosition(ping.Position); err != nil {
		return Change{}, err
	}

	return s.tell(ctx, func() (*pending, error) { return s.pointAt(ctx, nil, deviceID, showPing(ping)) })
}

// Measure shows a ruler on every screen showing the battle map the device shows.
func (s *SceneService) Measure(ctx context.Context, deviceID string, m scenes.Measurement) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.Measure", semconv.DeviceID.String(deviceID))
	defer span.End()

	if err := validateMeasurement(m); err != nil {
		return Change{}, err
	}

	return s.tell(ctx, func() (*pending, error) { return s.pointAt(ctx, nil, deviceID, showMeasurement(m)) })
}

func validateMeasurement(m scenes.Measurement) error {
	if m.ID == "" || len(m.ID) > scenes.MaxMeasureIDLength {
		return scenes.ErrInvalidRuler
	}

	return errors.Join(scenes.ValidatePosition(m.Start), scenes.ValidatePosition(m.End))
}

func showPing(ping scenes.Ping) battleMapUpdate {
	return func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.Ping(ctx, device, ping)
	}
}

func showMeasurement(m scenes.Measurement) battleMapUpdate {
	return func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.Measure(ctx, device, m)
	}
}

// pointAt runs update for every device showing the same battle map file as the device. A scene can show
// different maps on different targets, where the same spot means something else. The caller holds the lock and has done
// the checks. The room is read when it is nil.
func (s *SceneService) pointAt(ctx context.Context, room *devices.Room, deviceID string, update battleMapUpdate) (*pending, error) {
	room, own, err := s.battleMapTargetsOf(ctx, room, deviceID)
	if err != nil {
		return nil, err
	}
	ins, err := s.active.Instructions()
	if err != nil {
		return nil, err
	}
	all, err := s.active.BattleMapTargets()
	if err != nil {
		return nil, err
	}
	assets := make([]string, 0, len(own))
	for _, target := range own {
		assets = append(assets, ins.Screens[target].Asset)
	}
	targets := slices.DeleteFunc(all, func(target string) bool {
		return !slices.Contains(assets, ins.Screens[target].Asset)
	})

	// Shown for a moment, the scene stays the same
	return &pending{delivery: s.dispatcher.Update(ctx, room, targets, update)}, nil
}
