package screens

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
)

// MoveEntity moves an entity's token on the screen and sends it to every listener that may see it. A token that moves
// into the fog is removed for everyone but GMs. Returns false, and sends nothing, when the screen doesn't draw the
// entity.
func (s *ScreenHandler) MoveEntity(ctx context.Context, entityID string, position vectors.Vector2D) bool {
	s.stateLock.Lock()
	defer s.stateLock.Unlock()

	for _, layer := range s.state.Layers {
		e, ok := layer.Entities[entityID]
		if !ok {
			continue
		}
		wasFogged := s.state.Fogged(e)
		e.Position = position

		s.broadcastByViewer(ctx, func(gm bool) []*screensv1.ServerMessage {
			switch {
			case gm || !s.state.Fogged(e):
				return []*screensv1.ServerMessage{updateMessage(layer.ID, e)}
			case !wasFogged:
				return []*screensv1.ServerMessage{removeMessage(layer.ID, e.ID)}
			default:
				return nil // It stays in the fog, its position is nobody else's business
			}
		})

		return true
	}

	return false
}

// SetCamera moves the part of the view.
func (s *ScreenHandler) SetCamera(ctx context.Context, camera state.Camera) {
	s.stateLock.Lock()
	defer s.stateLock.Unlock()

	s.state.Camera = &camera
	s.Broadcast(ctx, &screensv1.ServerMessage{
		Action: &screensv1.ServerMessage_CameraUpdate{CameraUpdate: camera.ToProto()},
	})
}
