package scenes

import (
	"context"

	"github.com/DaanV2/mechanus/server/application/observability"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// SetFogEnabled switches the fog of war of the active scene on or off. Like the other fog changes it is made on a screen
// device, [ErrNoBattleMap] when that shows none.
func (s *SceneService) SetFogEnabled(ctx context.Context, deviceID string, enabled bool) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetFogEnabled", observability.AttrDeviceID.String(deviceID))
	defer span.End()

	return s.changeFog(ctx, deviceID, func(state *scenes.State) error {
		state.SetFogEnabled(enabled)

		return nil
	})
}

// AddFogShape reveals or fogs an area of the active scene.
func (s *SceneService) AddFogShape(ctx context.Context, deviceID string, shape scenes.FogShape) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.AddFogShape", observability.AttrDeviceID.String(deviceID))
	defer span.End()

	return s.changeFog(ctx, deviceID, func(state *scenes.State) error { return state.AddFogShape(shape) })
}

// ResetFog fogs the whole battle map of the active scene again.
func (s *SceneService) ResetFog(ctx context.Context, deviceID string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.ResetFog", observability.AttrDeviceID.String(deviceID))
	defer span.End()

	return s.changeFog(ctx, deviceID, func(state *scenes.State) error {
		state.ResetFog()

		return nil
	})
}

// changeFog mutates the fog of the active scene and hands it to the screens showing a battle map, without re-sending
// the maps.
func (s *SceneService) changeFog(ctx context.Context, deviceID string, mutate func(*scenes.State) error) (Change, error) {
	return s.tell(ctx, func() (*pending, error) {
		room, _, err := s.battleMapTargetsOf(ctx, deviceID)
		if err != nil {
			return nil, err
		}
		if err := mutate(s.active.State); err != nil {
			return nil, err
		}
		targets, err := s.keepLive()
		if err != nil {
			return nil, err
		}
		scene, fog := s.active.Ref(), *s.active.State.Fog.Clone()

		return s.changedMaps(ctx, room, targets, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
			return driver.SetFog(ctx, scene, device, fog)
		}), nil
	})
}
