package state

import (
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
)

// Fog is the fog of war of a battle map screen. It is replaced, never changed in place.
type Fog struct {
	scenes.Fog

	Rooms []scenes.MapRoom `json:"rooms,omitempty"` // Rooms of the map, only sent to GMs
}

// Fogged reports whether the fog hides an entity from everyone but the GM: its center is fogged and no player
// controls it.
func (s *ScreenState) Fogged(e *Entity) bool {
	if s.Fog == nil || e.AboveFog {
		return false
	}

	return s.Fog.Hides(vectors.Vector2D{X: e.Position.X + e.Size.X/2, Y: e.Position.Y + e.Size.Y/2})
}

// GMProto converts the fog into the message sent to a GM, who gets the rooms and may change the fog.
func (f *Fog) GMProto() *screensv1.Fog {
	if f == nil {
		return nil
	}

	msg := &screensv1.Fog{Enabled: f.Enabled, Editable: true, Shape: shapesToProto(f.Shapes)}
	for _, r := range f.Rooms {
		msg.Room = append(msg.Room, &screensv1.Room{Id: r.ID, Name: r.Name, Point: vectorsToProto(r.Points)})
	}

	return msg
}

// PlayerProto converts the fog into the message sent to everyone else. While fog is off it says nothing about it.
func (f *Fog) PlayerProto() *screensv1.Fog {
	if f == nil || !f.Enabled {
		return &screensv1.Fog{}
	}

	return &screensv1.Fog{Enabled: true, Shape: shapesToProto(f.Shapes)}
}

func shapesToProto(shapes []scenes.FogShape) []*screensv1.FogShape {
	result := make([]*screensv1.FogShape, 0, len(shapes))
	for _, s := range shapes {
		result = append(result, &screensv1.FogShape{Reveal: s.Reveal, Point: vectorsToProto(s.Points)})
	}

	return result
}
