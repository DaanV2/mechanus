package scenes

import (
	"context"
	"fmt"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
)

// Remove deletes a scene: remove takes away its configuration, after which what was saved of it is dropped. The scene
// being played is refused with [scenes.ErrSceneActive]. It can't be activated while this runs.
func (s *SceneService) Remove(ctx context.Context, sceneID string, remove func(context.Context) error) error {
	ctx, span := startSpan(ctx, "scenes.Remove", semconv.SceneID.String(sceneID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active != nil && s.active.ID() == sceneID {
		return fmt.Errorf("%q: %w", sceneID, scenes.ErrSceneActive)
	}
	if err := remove(ctx); err != nil {
		return err
	}
	// The file is gone, the rest follows also when whoever asked went away
	if err := s.states.DeleteScene(context.WithoutCancel(ctx), sceneID); err != nil {
		err = fmt.Errorf("deleting the saved state of scene %q: %w", sceneID, err)
		xtrace.Fail(span, err)

		return err
	}

	return nil
}
