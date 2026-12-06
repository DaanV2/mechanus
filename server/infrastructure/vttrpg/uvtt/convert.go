package uvtt

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
)

const (
	// MaxMapSquares is the largest width or height of a map that is converted, in squares.
	MaxMapSquares = 10_000
	// MaxPixelsPerGrid is the largest size of a square that is converted, in pixels.
	MaxPixelsPerGrid = 4096
	// ImageLayerID is the ID of the layer holding the image of a converted map.
	ImageLayerID = "map"

	// sizeTolerance keeps a size that is a rounding error over a whole number of squares from adding a square.
	sizeTolerance = 1e-6
)

// ErrInvalidMap is returned for files that don't hold a map that can be converted.
var ErrInvalidMap = errors.New("invalid universal vtt map")

// imageExtensions are the image types a map can hold, by the MIME type their content is recognised as.
var imageExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// ImageData returns the content of the map's image.
func (d *MapData) ImageData() []byte {
	return d.Image
}

// ImageExtension returns the file extension for the image of the map, including the dot. The type is taken from
// the content of the image, as the file doesn't name it.
func (d *MapData) ImageExtension() (string, error) {
	if len(d.Image) == 0 {
		return "", fmt.Errorf("%w: it has no image", ErrInvalidMap)
	}
	ext, ok := imageExtensions[http.DetectContentType(d.Image)]
	if !ok {
		return "", fmt.Errorf("%w: the image is not a png, jpeg or webp", ErrInvalidMap)
	}

	return ext, nil
}

// BattleMap converts the map to a battle map with the given display name: the grid, and one image layer showing
// the asset imageRef refers to. The caller stores [MapData.Image] at that reference. A battle map can't hold
// everything a Universal VTT file can, see [MapData.Dropped].
func (d *MapData) BattleMap(name, imageRef string) (*scenes.BattleMap, error) {
	ppg := d.Resolution.PixelsPerGrid
	if ppg < 1 || ppg > MaxPixelsPerGrid {
		return nil, fmt.Errorf("%w: pixels_per_grid must be between 1 and %d, got %v", ErrInvalidMap, MaxPixelsPerGrid, ppg)
	}

	size := d.Resolution.MapSize
	if !validLength(size.X) || !validLength(size.Y) {
		return nil, fmt.Errorf("%w: map_size must be more than 0 and at most %d squares, got %v x %v",
			ErrInvalidMap, MaxMapSquares, size.X, size.Y)
	}

	m := &scenes.BattleMap{
		Version: scenes.BattleMapVersion,
		Name:    name,
		Grid: scenes.MapGrid{
			CellSize: ppg,
			Columns:  squares(size.X),
			Rows:     squares(size.Y),
		},
		Layers: []scenes.MapLayer{{
			ID:    ImageLayerID,
			Kind:  scenes.MapLayerImage,
			Asset: imageRef,
			// The image covers the map, also when it was exported at another resolution than the grid names
			Size: &vectors.Vector2D{X: size.X, Y: size.Y},
		}},
	}
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidMap, err)
	}

	return m, nil
}

// MissingAssets lists the shared assets the map needs that are not there, none for a Universal VTT map as it holds
// its image.
func (d *MapData) MissingAssets() []string { return nil }

// Dropped describes the parts of the map that a battle map can't hold, empty when nothing is lost.
func (d *MapData) Dropped() []string {
	var result []string
	count := func(n int, what string) {
		if n > 0 {
			result = append(result, fmt.Sprintf("%s: %d", what, n))
		}
	}
	count(len(d.LineOfSight), "walls (line_of_sight)")
	count(len(d.ObjectsLineOfSight), "object walls (objects_line_of_sight)")
	count(len(d.Portals), "doors and windows (portals)")
	count(len(d.Lights), "lights")

	if d.Environment.AmbientLight != "" {
		result = append(result, "ambient light: "+strconv.Quote(d.Environment.AmbientLight))
	}
	if d.Environment.BakedLighting {
		result = append(result, "the note that lighting is baked into the image (baked_lighting)")
	}
	if origin := d.Resolution.MapOrigin; origin != (Vector2{}) {
		result = append(result, fmt.Sprintf("map origin: %v, %v", origin.X, origin.Y))
	}

	return result
}

func validLength(v float64) bool {
	return v > sizeTolerance && v <= MaxMapSquares
}

// squares is the number of grid squares needed to cover a length.
func squares(v float64) int {
	return int(math.Ceil(v - sizeTolerance))
}
