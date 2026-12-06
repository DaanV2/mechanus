package dungeondraft

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const (
	// MaxFileSize is the size of the largest map file that is read, in bytes.
	MaxFileSize = 256 << 20
	// FormatVersion is the version of the file format (world.format) that is read.
	FormatVersion = 3
	// maxCells is the largest map, in cells, that is converted.
	maxCells = 10_000
)

// ErrInvalidMap is returned for files that aren't a Dungeondraft map that can be converted.
var ErrInvalidMap = errors.New("invalid dungeondraft map")

// file is the part of a .dungeondraft_map that is converted. The file is JSON, with Godot values stored as strings.
// Fields that aren't listed are ignored: the format isn't documented, and a newer Dungeondraft adds to it.
type file struct {
	Header struct {
		UsesDefaultAssets bool  `json:"uses_default_assets"`
		AssetManifest     []any `json:"asset_manifest"`
	} `json:"header"`
	World world `json:"world"`
}

type world struct {
	Format       int    `json:"format"`
	Width        int    `json:"width"`  // In cells
	Height       int    `json:"height"` // In cells
	BuildingWear string `json:"building_wear"`
	WallShadow   bool   `json:"wall_shadow"`
	ObjectShadow bool   `json:"object_shadow"`
	Grid         struct {
		Color string `json:"color"` // aarrggbb
	} `json:"grid"`
	Levels map[string]level `json:"levels"`
}

type level struct {
	Label    string            `json:"label"`
	Patterns []pattern         `json:"patterns"`
	Walls    []wall            `json:"walls"`
	Portals  []portal          `json:"portals"`
	Objects  []object          `json:"objects"`
	Paths    []json.RawMessage `json:"paths"`
	Lights   []json.RawMessage `json:"lights"`
	Texts    []json.RawMessage `json:"texts"`
	Roofs    struct {
		Roofs []roof `json:"roofs"`
	} `json:"roofs"`
	Terrain terrain `json:"terrain"`
	Cave    struct {
		Bitmap gdArray `json:"bitmap"`
	} `json:"cave"`
	Tiles struct {
		Cells gdArray `json:"cells"`
	} `json:"tiles"`
}

// pattern is a floor: a polygon filled with a texture.
type pattern struct {
	Position      gdVector `json:"position"`
	Scale         gdVector `json:"scale"`
	Points        gdArray  `json:"points"` // Relative to the position
	Layer         int      `json:"layer"`
	Color         string   `json:"color"`
	Outline       bool     `json:"outline"`
	Texture       string   `json:"texture"`
	Rotation      float64  `json:"rotation"`
	ShapeRotation float64  `json:"shape_rotation"`
	NodeID        string   `json:"node_id"`
}

// roof is a ridge line with the width of the roof on both sides of it.
type roof struct {
	Scale   gdVector `json:"scale"`
	Points  gdArray  `json:"points"` // The ridge, in world pixels
	Texture string   `json:"texture"`
	Width   float64  `json:"width"` // From the ridge to the eaves, in world pixels
	NodeID  string   `json:"node_id"`
}

// wall is a line of wall, with the doors and windows in it.
type wall struct {
	Points  gdArray  `json:"points"` // In world pixels
	Texture string   `json:"texture"`
	Color   string   `json:"color"`
	Loop    bool     `json:"loop"`
	NodeID  string   `json:"node_id"`
	Portals []portal `json:"portals"`
}

// portal is a door or window.
type portal struct {
	Position gdVector `json:"position"`
	Rotation float64  `json:"rotation"` // Radians
	Scale    gdVector `json:"scale"`
	Texture  string   `json:"texture"`
}

// object is a prop: one texture at a position.
type object struct {
	Position    gdVector `json:"position"` // Center, in world pixels
	Rotation    float64  `json:"rotation"` // Radians
	Scale       gdVector `json:"scale"`
	Mirror      bool     `json:"mirror"`
	Texture     string   `json:"texture"`
	Layer       int      `json:"layer"`
	CustomColor string   `json:"custom_color"` // aarrggbb
}

type terrain struct {
	Enabled  bool    `json:"enabled"`
	Texture1 string  `json:"texture_1"`
	Texture2 string  `json:"texture_2"`
	Texture3 string  `json:"texture_3"`
	Texture4 string  `json:"texture_4"`
	Splat    gdArray `json:"splat"` // 4 weights per splat pixel, one for each texture
}

// TextureLookup tells whether a texture is ported, and how large it is in pixels.
type TextureLookup func(resource string) (width, height int, ok bool)

// Open reads a Dungeondraft map. textures says which of its textures are available; the others are drawn as a flat
// colour and listed by [Map.MissingAssets]. Files over maxSize bytes are refused.
func Open(filename string, maxSize int64, textures TextureLookup) (*Map, error) {
	info, err := os.Stat(filename)
	if err != nil {
		return nil, fmt.Errorf("reading dungeondraft map: %w", err)
	}
	if info.Size() > maxSize {
		return nil, fmt.Errorf("%s: %w: the file is %d bytes, the limit is %d", filename, ErrInvalidMap, info.Size(), maxSize)
	}
	f, err := os.Open(filename) // #nosec G304 -- the file the user points to
	if err != nil {
		return nil, fmt.Errorf("reading dungeondraft map: %w", err)
	}
	defer func() { _ = f.Close() }()

	var data file
	if err := json.NewDecoder(f).Decode(&data); err != nil {
		return nil, fmt.Errorf("%s: %w: %w", filename, ErrInvalidMap, err)
	}

	return newMap(&data, textures)
}

func newMap(data *file, textures TextureLookup) (*Map, error) {
	w := &data.World
	if w.Format != FormatVersion {
		return nil, fmt.Errorf("%w: file format %d is not supported, only %d is", ErrInvalidMap, w.Format, FormatVersion)
	}
	if w.Width <= 0 || w.Height <= 0 || w.Width > maxCells || w.Height > maxCells {
		return nil, fmt.Errorf("%w: the map must be 1 to %d cells wide and high, got %d x %d", ErrInvalidMap, maxCells, w.Width, w.Height)
	}
	if _, ok := w.Levels["0"]; !ok {
		return nil, fmt.Errorf("%w: it has no ground level", ErrInvalidMap)
	}

	return &Map{data: data, textures: textures}, nil
}
