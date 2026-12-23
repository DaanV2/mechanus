package scenes

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// SetFogEnabled switches the fog of war of the active scene on or off.
//
// An error wrapping [ErrDeviceUpdate] means the fog was changed but some devices could not be told, as for the other
// fog changes.
func (s *SceneService) SetFogEnabled(ctx context.Context, enabled bool) error {
	ctx, span := startSpan(ctx, "scenes.SetFogEnabled")
	defer span.End()

	return s.changeFog(ctx, func(state *scenes.State) error {
		state.SetFogEnabled(enabled)

		return nil
	})
}

// AddFogShape reveals or fogs an area of the active scene.
//
// An error wrapping [ErrDeviceUpdate] means the fog was changed but some devices could not be told, as for the other
// fog changes.
func (s *SceneService) AddFogShape(ctx context.Context, shape scenes.FogShape) error {
	ctx, span := startSpan(ctx, "scenes.AddFogShape")
	defer span.End()

	return s.changeFog(ctx, func(state *scenes.State) error { return state.AddFogShape(shape) })
}

// ResetFog fogs the whole battle map of the active scene again.
func (s *SceneService) ResetFog(ctx context.Context) error {
	ctx, span := startSpan(ctx, "scenes.ResetFog")
	defer span.End()

	return s.changeFog(ctx, func(state *scenes.State) error {
		state.ResetFog()

		return nil
	})
}

// changeFog mutates the fog of the active scene and hands it to the screens showing a battle map, without re-sending
// the maps.
func (s *SceneService) changeFog(ctx context.Context, mutate func(*scenes.State) error) error {
	return s.tellLive(func() (*pending, error) {
		if s.active == nil {
			return nil, ErrNoActiveScene
		}
		room, err := s.room(ctx)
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

		return s.updateBattleMaps(ctx, room, targets, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
			return driver.SetFog(ctx, scene, device, fog)
		}), nil
	})
}
