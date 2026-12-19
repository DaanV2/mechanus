package dungeondraft

import (
	"fmt"
	"math"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
)

const (
	// Extension is the file extension of a Dungeondraft map, including the dot.
	Extension = ".dungeondraft_map"

	// PixelsPerCell is the size of a grid cell in a Dungeondraft map and its textures, in pixels.
	PixelsPerCell = 256
	// splatPerCell is how many pixels of the terrain splat map are in a cell, both ways.
	splatPerCell = 4
	// splatChannels is the number of weights in a splat pixel, one for each terrain texture.
	splatChannels = 4

	// The order layers are drawn in. Dungeondraft's own layers are numbers (user layers are 100 to 400, 700 is above
	// the walls), the rest of what is drawn goes in between.
	zTerrain = -1000
	zWalls   = 500
	zPortals = 550
	zRoofs   = 800

	// RoofGroup is the layer group the roofs of a map are in, so the GM can show or hide them.
	RoofGroup = "roofs"

	// flatWidth is the width of a wall in cells when its texture is missing.
	flatWidth = 0.25
)

// Draw order within one layer: floors first, then props
const (
	rankTerrain = iota
	rankPattern
	rankWall
	rankPortal
	rankObjects
	rankRoof
)

// flatTerrain are the colours of the terrain textures that are drawn without their texture.
var flatTerrain = map[string]string{
	"terrain_grass":  "#5c7a3a",
	"terrain_dirt":   "#7a5c3a",
	"terrain_gravel": "#8a8a82",
	"terrain_snow":   "#e8eef2",
}

// Map is a Dungeondraft map that can be converted to a battle map.
type Map struct {
	data     *file
	textures TextureLookup

	missing map[string]bool
	dropped []string
}

// ImageData is empty: the map draws with shared textures.
func (m *Map) ImageData() []byte { return nil }

// ImageExtension is empty: the map has no image.
func (m *Map) ImageExtension() (string, error) { return "", nil }

// MissingAssets lists the textures of the map that are not ported, as asset references. Run [BattleMap] first.
func (m *Map) MissingAssets() []string {
	missing := make([]string, 0, len(m.missing))
	for resource := range m.missing {
		ref, _ := SharedRef(resource)
		missing = append(missing, ref)
	}
	slices.Sort(missing)

	return missing
}

// Dropped lists what of the map is left out of the battle map. Run [BattleMap] first.
func (m *Map) Dropped() []string { return m.dropped }

// drawn is what the converter makes of one part of the map, with where in the draw order it goes.
type drawn struct {
	z, rank int
	layers  []scenes.MapLayer
}

// BattleMap converts the map to a battle map: its grid and layers over the shared textures. The imageRef is not
// used, the map has no image.
func (m *Map) BattleMap(name, _ string) (*scenes.BattleMap, error) {
	m.missing = map[string]bool{}
	m.dropped = nil
	w := &m.data.World
	lv := w.Levels["0"]

	parts := m.terrain(&lv, w.Width, w.Height)
	for i := range lv.Patterns {
		parts = append(parts, m.pattern(&lv.Patterns[i]))
	}
	for i := range lv.Walls {
		parts = append(parts, m.wall(&lv.Walls[i]))
	}
	parts = append(parts, m.objects(&lv)...)
	parts = append(parts, m.roofs(&lv)...)
	m.noteDropped(&lv)

	// Stable, so what Dungeondraft draws in one layer keeps its order
	sort.SliceStable(parts, func(i, j int) bool {
		if parts[i].z != parts[j].z {
			return parts[i].z < parts[j].z
		}

		return parts[i].rank < parts[j].rank
	})

	result := &scenes.BattleMap{
		Version: scenes.BattleMapVersion,
		Name:    name,
		Grid: scenes.MapGrid{
			CellSize:  PixelsPerCell,
			Columns:   w.Width,
			Rows:      w.Height,
			LineColor: hex(w.Grid.Color),
		},
	}
	for _, p := range parts {
		result.Layers = append(result.Layers, p.layers...)
	}
	if err := result.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidMap, err)
	}

	return result, nil
}

// texture finds a texture of the map. When it isn't ported the map still converts, and it is noted as missing.
func (m *Map) texture(resource string) (ref string, width, height int, ok bool) {
	if resource == "" {
		return "", 0, 0, false
	}
	ref, valid := SharedRef(resource)
	if valid && m.textures != nil {
		if width, height, ok = m.textures(resource); ok {
			return ref, width, height, true
		}
	}
	m.missing[resource] = true

	return "", 0, 0, false
}

// terrain draws the ground: one polygon for each area of each terrain texture.
func (m *Map) terrain(lv *level, columns, rows int) []drawn {
	t := &lv.Terrain
	if !t.Enabled {
		return nil
	}
	w, h := columns*splatPerCell, rows*splatPerCell
	if len(t.Splat) != w*h*splatChannels {
		m.dropped = append(m.dropped, fmt.Sprintf("terrain: the splat map has %d values, expected %d", len(t.Splat), w*h*splatChannels))

		return nil
	}

	masks := make([][]bool, splatChannels)
	for i := range masks {
		masks[i] = make([]bool, w*h)
	}
	for px := range w * h {
		best := 0
		for c := 1; c < splatChannels; c++ {
			if t.Splat[px*splatChannels+c] > t.Splat[px*splatChannels+best] {
				best = c
			}
		}
		masks[best][px] = true
	}

	var result []drawn
	for c, resource := range []string{t.Texture1, t.Texture2, t.Texture3, t.Texture4} {
		for i, r := range maskRegions(masks[c], w, h) {
			layer := m.shape(scenes.MapLayerPolygon, fmt.Sprintf("terrain-%d-%d", c+1, i), resource, "", flatTerrain[strings.TrimSuffix(path.Base(resource), path.Ext(resource))], 1, PixelsPerCell)
			layer.Points = splatPoints(r.outline)
			for _, hole := range r.holes {
				layer.Holes = append(layer.Holes, splatPoints(hole))
			}
			result = append(result, drawn{z: zTerrain, rank: rankTerrain, layers: []scenes.MapLayer{layer}})
		}
	}

	return result
}

func splatPoints(points []corner) []vectors.Vector2D {
	result := make([]vectors.Vector2D, 0, len(points))
	for _, p := range points {
		result = append(result, vectors.Vector2D{X: float64(p.x) / splatPerCell, Y: float64(p.y) / splatPerCell})
	}

	return result
}

// shape makes a polygon or path layer showing a texture tinted with color, or the color alone when the texture is
// missing; without a color either, the fallback is used.
func (m *Map) shape(kind scenes.MapLayerKind, id, resource, color, fallback string, opacity, texelsPerCell float64) scenes.MapLayer {
	layer := scenes.MapLayer{ID: id, Kind: kind}
	if ref, _, _, ok := m.texture(resource); ok {
		layer.Asset = ref
		layer.Color = hex(color)
		layer.TexelsPerCell = texelsPerCell
	} else {
		layer.Color = hex(color)
		if layer.Color == "" {
			layer.Color = fallback
		}
		if layer.Color == "" {
			layer.Color = "#808080"
		}
	}
	if opacity < 1 {
		layer.Opacity = &opacity
	}

	return layer
}

// pattern draws a floor.
func (m *Map) pattern(p *pattern) drawn {
	scale := p.Scale
	if scale.X <= 0 || scale.Y <= 0 {
		scale = gdVector{X: 1, Y: 1}
	}
	if p.Rotation != 0 || p.ShapeRotation != 0 {
		m.dropped = append(m.dropped, "rotation of the floor "+p.NodeID)
	}
	if p.Outline {
		m.dropped = append(m.dropped, "outline of the floor "+p.NodeID)
	}

	layer := m.shape(scenes.MapLayerPolygon, "floor-"+p.NodeID, p.Texture, p.Color, "", alpha(p.Color), PixelsPerCell/scale.X)
	for _, pt := range p.Points.points() {
		layer.Points = append(layer.Points, vectors.Vector2D{
			X: (p.Position.X + pt.X*scale.X) / PixelsPerCell,
			Y: (p.Position.Y + pt.Y*scale.Y) / PixelsPerCell,
		})
	}
	if len(layer.Points) < 3 {
		return drawn{}
	}

	return drawn{z: p.Layer, rank: rankPattern, layers: []scenes.MapLayer{layer}}
}

// wall draws a wall as a path, as thick as its texture is high, and its doors and windows as props on it.
func (m *Map) wall(wl *wall) drawn {
	layer := m.shape(scenes.MapLayerPath, "wall-"+wl.NodeID, wl.Texture, wl.Color, "#303030", 1, 0)
	layer.Loop = wl.Loop
	layer.Width = flatWidth
	if _, _, height, ok := m.texture(wl.Texture); ok {
		layer.Width = float64(height) / PixelsPerCell
	}
	for _, pt := range wl.Points.points() {
		layer.Points = append(layer.Points, vectors.Vector2D{X: pt.X / PixelsPerCell, Y: pt.Y / PixelsPerCell})
	}
	if len(layer.Points) < 2 {
		return drawn{}
	}

	result := drawn{z: zWalls, rank: rankWall, layers: []scenes.MapLayer{layer}}
	var props []prop
	for _, portal := range wl.Portals {
		props = append(props, prop{texture: portal.Texture, position: portal.Position, rotation: portal.Rotation, scale: portal.Scale})
	}
	if doors := m.props("door-"+wl.NodeID, props); len(doors) > 0 {
		result.layers = append(result.layers, doors...)
	}

	return result
}

// prop is one texture placed on the map.
type prop struct {
	texture  string
	position gdVector
	rotation float64 // Radians
	scale    gdVector
	mirror   bool
	color    string
}

// props draws props that are all at the same level, as an entities layer with a group for each texture.
func (m *Map) props(id string, props []prop) []scenes.MapLayer {
	byTexture := map[string]*scenes.InstanceGroup{}
	var order []string
	for _, p := range props {
		ref, width, height, ok := m.texture(p.texture)
		if !ok {
			continue
		}
		group := byTexture[ref]
		if group == nil {
			group = &scenes.InstanceGroup{
				ID:    fmt.Sprintf("%s-%d", strings.TrimSuffix(path.Base(ref), path.Ext(ref)), len(order)),
				Asset: ref,
				Size:  &vectors.Vector2D{X: float64(width) / PixelsPerCell, Y: float64(height) / PixelsPerCell},
			}
			byTexture[ref] = group
			order = append(order, ref)
		}

		instance := scenes.Instance{
			// The position is the center, a group places the top left corner and scales around the center
			X:        p.position.X/PixelsPerCell - group.Size.X/2,
			Y:        p.position.Y/PixelsPerCell - group.Size.Y/2,
			Rotation: math.Round(p.rotation*180/math.Pi*1000) / 1000,
			Mirror:   p.mirror,
			Color:    hex(p.color),
		}
		if p.scale.X > 0 && p.scale.Y > 0 && (p.scale.X != 1 || p.scale.Y != 1) {
			instance.Scale = &vectors.Vector2D{X: p.scale.X, Y: p.scale.Y}
		}
		group.Instances = append(group.Instances, instance)
	}
	if len(order) == 0 {
		return nil
	}

	layer := scenes.MapLayer{ID: id, Kind: scenes.MapLayerEntities}
	for _, ref := range order {
		layer.InstanceGroups = append(layer.InstanceGroups, *byTexture[ref])
	}

	return []scenes.MapLayer{layer}
}

// objects draws the props, a layer for each of Dungeondraft's layers.
func (m *Map) objects(lv *level) []drawn {
	byLayer := map[int][]prop{}
	for _, o := range lv.Objects {
		byLayer[o.Layer] = append(byLayer[o.Layer], prop{
			texture: o.Texture, position: o.Position, rotation: o.Rotation, scale: o.Scale, mirror: o.Mirror, color: o.CustomColor,
		})
	}

	var result []drawn
	for _, z := range sortedKeys(byLayer) {
		layers := m.props(fmt.Sprintf("objects-%d", z), byLayer[z])
		if len(layers) > 0 {
			result = append(result, drawn{z: z, rank: rankObjects, layers: layers})
		}
	}
	// Free standing doors and windows go with the doors of walls
	portals := make([]prop, 0, len(lv.Portals))
	for _, p := range lv.Portals {
		portals = append(portals, prop{texture: p.Texture, position: p.Position, rotation: p.Rotation, scale: p.Scale})
	}
	if layers := m.props("portals", portals); len(layers) > 0 {
		result = append(result, drawn{z: zPortals, rank: rankPortal, layers: layers})
	}

	return result
}

// roofs draws the roofs above everything, each stretch of a ridge as a rectangle of the roof's width on both sides. They
// are in a layer group that starts hidden: a roof covers what is under it, and the GM shows it when the party is outside.
func (m *Map) roofs(lv *level) []drawn {
	var layers []scenes.MapLayer
	for i := range lv.Roofs.Roofs {
		r := &lv.Roofs.Roofs[i]
		scale := r.Scale
		if scale.X <= 0 {
			scale.X = 1
		}
		ridge := r.Points.points()
		for j := 1; j < len(ridge); j++ {
			a, b := ridge[j-1], ridge[j]
			length := math.Hypot(b.X-a.X, b.Y-a.Y)
			if length == 0 || r.Width <= 0 {
				continue
			}
			// The ridge's normal, as long as the roof is wide
			nx, ny := -(b.Y-a.Y)/length*r.Width, (b.X-a.X)/length*r.Width

			layer := m.shape(scenes.MapLayerPolygon, fmt.Sprintf("roof-%s-%d", r.NodeID, j), r.Texture, "", "#6b4a3a", 1, PixelsPerCell/scale.X)
			for _, c := range []vectors.Vector2D{
				{X: a.X + nx, Y: a.Y + ny}, {X: b.X + nx, Y: b.Y + ny}, {X: b.X - nx, Y: b.Y - ny}, {X: a.X - nx, Y: a.Y - ny},
			} {
				layer.Points = append(layer.Points, vectors.Vector2D{X: c.X / PixelsPerCell, Y: c.Y / PixelsPerCell})
			}
			layer.Group, layer.Hidden = RoofGroup, true
			layers = append(layers, layer)
		}
	}
	if len(layers) == 0 {
		return nil
	}

	return []drawn{{z: zRoofs, rank: rankRoof, layers: layers}}
}

func sortedKeys[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	return keys
}

// noteDropped lists what of the map isn't converted, from what the map holds.
func (m *Map) noteDropped(lv *level) {
	w := &m.data.World
	count := func(n int, what string) {
		if n > 0 {
			m.dropped = append(m.dropped, fmt.Sprintf("%s: %d", what, n))
		}
	}
	count(len(lv.Lights), "lights")
	count(len(lv.Texts), "texts")
	count(len(lv.Paths), "paths")
	count(nonZero(lv.Cave.Bitmap), "cave cells")
	count(countAbove(lv.Tiles.Cells, -1), "tiles")
	count(len(w.Levels)-1, "other levels")
	if w.WallShadow || w.ObjectShadow {
		m.dropped = append(m.dropped, "shadows of walls and objects")
	}
	if w.BuildingWear != "" {
		m.dropped = append(m.dropped, "building wear")
	}
	if lv.Terrain.Enabled {
		m.dropped = append(m.dropped, "blending between terrain textures")
	}
}

func nonZero(values gdArray) int {
	n := 0
	for _, v := range values {
		if v != 0 {
			n++
		}
	}

	return n
}

func countAbove(values gdArray, limit float64) int {
	n := 0
	for _, v := range values {
		if v > limit {
			n++
		}
	}

	return n
}

// hex converts Dungeondraft's aarrggbb colour to the #rrggbb of a battle map, empty when it isn't one.
func hex(color string) string {
	if len(color) != 8 {
		return ""
	}
	for _, r := range color {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
			return ""
		}
	}

	return "#" + strings.ToLower(color[2:])
}

// alpha is the opacity of an aarrggbb colour, 1 when it isn't one.
func alpha(color string) float64 {
	if hex(color) == "" {
		return 1
	}
	var a int
	if _, err := fmt.Sscanf(color[:2], "%x", &a); err != nil {
		return 1
	}

	return float64(a) / 255
}
