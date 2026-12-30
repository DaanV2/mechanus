package screens

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
)

// FogChange is one change a GM makes to the fog of war: exactly one of the fields is set.
type FogChange struct {
	Enabled *bool
	Shape   *scenes.FogShape
	Reset   bool
}

// SetFog replaces the fog of the battle map the screen shows. GMs get the new fog, others also get the tokens it hides
// or uncovers. Returns false, and sends nothing, when the screen shows no battle map.
func (s *ScreenHandler) SetFog(ctx context.Context, fog scenes.Fog) bool {
	s.stateLock.Lock()
	defer s.stateLock.Unlock()

	if s.state.Fog == nil {
		return false
	}
	before := map[*state.Entity]bool{}
	s.eachEntity(func(_ *state.Layer, e *state.Entity) { before[e] = s.state.Fogged(e) })

	next := &state.Fog{Fog: fog, Rooms: s.state.Fog.Rooms}
	s.state.Fog = next

	s.broadcastByViewer(ctx, func(gm bool) []*screensv1.ServerMessage {
		if gm {
			return []*screensv1.ServerMessage{fogMessage(next.GMProto())}
		}

		msgs := []*screensv1.ServerMessage{fogMessage(next.PlayerProto())}
		s.eachEntity(func(layer *state.Layer, e *state.Entity) {
			switch after := s.state.Fogged(e); {
			case after == before[e]:
			case after:
				msgs = append(msgs, removeMessage(layer.ID, e.ID))
			default:
				msgs = append(msgs, updateMessage(layer.ID, e))
			}
		})

		return msgs
	})

	return true
}

// eachEntity calls visit for every token of the state, the caller holds the state lock.
func (s *ScreenHandler) eachEntity(visit func(*state.Layer, *state.Entity)) {
	for _, layer := range s.state.Layers {
		for _, e := range layer.Entities {
			visit(layer, e)
		}
	}
}

func fogMessage(fog *screensv1.Fog) *screensv1.ServerMessage {
	return &screensv1.ServerMessage{Action: &screensv1.ServerMessage_FogUpdate{FogUpdate: fog}}
}

func updateMessage(layerID string, e *state.Entity) *screensv1.ServerMessage {
	return &screensv1.ServerMessage{Action: &screensv1.ServerMessage_EntityUpdate{
		EntityUpdate: &screensv1.EntityUpdate{LayerId: layerID, Entity: e.ToProto()},
	}}
}

func removeMessage(layerID, entityID string) *screensv1.ServerMessage {
	return &screensv1.ServerMessage{Action: &screensv1.ServerMessage_EntityRemove{
		EntityRemove: &screensv1.EntityRemove{LayerId: layerID, EntityId: entityID},
	}}
}
