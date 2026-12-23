package scenes

import (
	"context"
	"errors"
	"slices"

	"github.com/DaanV2/mechanus/server/application/observability"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// Ping shows a ping on every screen showing the battle map the device shows.
func (s *SceneService) Ping(ctx context.Context, deviceID string, ping scenes.Ping) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.Ping", observability.AttrDeviceID.String(deviceID))
	defer span.End()

	if err := scenes.ValidatePosition(ping.Position); err != nil {
		return Change{}, err
	}

	return s.showOnMap(ctx, deviceID, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.Ping(ctx, device, ping)
	})
}

// Measure shows a ruler on every screen showing the battle map the device shows.
func (s *SceneService) Measure(ctx context.Context, deviceID string, m scenes.Measurement) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.Measure", observability.AttrDeviceID.String(deviceID))
	defer span.End()

	if m.ID == "" || len(m.ID) > scenes.MaxMeasureIDLength {
		return Change{}, scenes.ErrInvalidRuler
	}
	if err := errors.Join(scenes.ValidatePosition(m.Start), scenes.ValidatePosition(m.End)); err != nil {
		return Change{}, err
	}

	return s.showOnMap(ctx, deviceID, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.Measure(ctx, device, m)
	})
}

// showOnMap runs update for every device showing the same battle map file as the device. A scene can show
// different maps on different targets, where the same spot means something else.
func (s *SceneService) showOnMap(ctx context.Context, deviceID string, update battleMapUpdate) (Change, error) {
	return s.tell(ctx, func() (*pending, error) {
		room, own, err := s.battleMapTargetsOf(ctx, deviceID)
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
	})
}
