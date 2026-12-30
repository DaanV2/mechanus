package scenes

import (
	"errors"
	"fmt"
	"slices"

	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
)

const (
	// MinPolygonPoints is the smallest number of points that encloses an area.
	MinPolygonPoints = 3
	// MaxFogPoints is the largest number of points of one fog shape.
	MaxFogPoints = 200
	// MaxFogShapes is the largest number of fog shapes of a scene, so a screen can't grow the state without bound.
	MaxFogShapes = 500
)

// ErrInvalidFog is returned for a fog shape with too few or too many points, one outside the map's coordinates, or one
// more shape than a scene can hold.
var ErrInvalidFog = errors.New("invalid fog")

// Fog is the fog of war of a scene, shared by all its variants and battle maps. While it is on everything is fogged,
// except what the shapes reveal.
type Fog struct {
	Enabled bool       `json:"enabled"`
	Shapes  []FogShape `json:"shapes,omitempty"` // Applied in order: the last one covering a point decides
}

// FogShape reveals, or fogs again, the area inside a polygon.
type FogShape struct {
	Reveal bool               `json:"reveal"`
	Points []vectors.Vector2D `json:"points"` // Corners, in grid units from the map's origin
}

// Validate checks the shape encloses an area within the coordinates of a map.
func (s FogShape) Validate() error {
	if len(s.Points) < MinPolygonPoints || len(s.Points) > MaxFogPoints {
		return fmt.Errorf("%w: a shape has %d to %d points, got %d", ErrInvalidFog, MinPolygonPoints, MaxFogPoints, len(s.Points))
	}
	for _, p := range s.Points {
		if err := ValidatePosition(p); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidFog, err)
		}
	}

	return nil
}

// Hides reports whether fog covers a point, in grid units.
func (f *Fog) Hides(p vectors.Vector2D) bool {
	if f == nil || !f.Enabled {
		return false
	}
	for _, shape := range slices.Backward(f.Shapes) {
		if p.InPolygon(shape.Points) {
			return !shape.Reveal
		}
	}

	return true
}

// HidesToken reports whether the fog hides a token from everyone but the GM: its center is fogged, and it is not
// above the fog, as the tokens players control are. Position and size are in grid units.
func (f *Fog) HidesToken(position, size vectors.Vector2D, aboveFog bool) bool {
	return !aboveFog && f.Hides(vectors.Vector2D{X: position.X + size.X/2, Y: position.Y + size.Y/2})
}

// Clone returns a copy that doesn't change with the original, nil for nil. The points of a shape are never changed, so
// they are shared.
func (f *Fog) Clone() *Fog {
	if f == nil {
		return nil
	}

	return &Fog{Enabled: f.Enabled, Shapes: slices.Clone(f.Shapes)}
}

// SetFogEnabled switches the fog of war on or off. The revealed areas are kept.
func (s *State) SetFogEnabled(enabled bool) {
	s.fog().Enabled = enabled
}

// AddFogShape reveals or fogs an area. An earlier shape with the same corners is dropped, as the new one covers it.
func (s *State) AddFogShape(shape FogShape) error {
	if err := shape.Validate(); err != nil {
		return err
	}
	shapes := slices.DeleteFunc(slices.Clone(s.fog().Shapes), func(old FogShape) bool {
		return slices.Equal(old.Points, shape.Points)
	})
	if len(shapes) >= MaxFogShapes {
		return fmt.Errorf("%w: a scene holds at most %d shapes, reset the fog first", ErrInvalidFog, MaxFogShapes)
	}
	shapes = append(shapes, FogShape{Reveal: shape.Reveal, Points: slices.Clone(shape.Points)})
	s.Fog.Shapes = shapes

	return nil
}

// ResetFog drops every shape, so the whole map is fogged again while fog is on.
func (s *State) ResetFog() {
	s.fog().Shapes = nil
}

func (s *State) fog() *Fog {
	if s.Fog == nil {
		s.Fog = &Fog{}
	}

	return s.Fog
}
