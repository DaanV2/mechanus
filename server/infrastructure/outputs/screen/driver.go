package screen

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"

	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
)

// DriverLogger logs what the screen driver could not draw.
const DriverLogger logging.Prefixed = "screen-control"

var (
	_ appscenes.OutputDriver    = &Driver{}
	_ appscenes.BattleMapDriver = &Driver{}
	_ appdevices.Checker        = &Driver{}
)

// ErrNotConnected is the reason a screen device is offline: it has no connection to its screen.
var ErrNotConnected = errors.New("screen not connected")

// AssetResolver turns asset references from a scene config into URLs screens can load, and reads the battle maps, which
// are for the server itself.
type AssetResolver interface {
	Resolve(sceneID, ref string) (*assets.Resolved, error)
	LoadBattleMap(sceneID, ref string) (*scenes.BattleMap, error)
}

// Driver delivers screen instructions to screen devices. Each screen device has its own screen,
// keyed by device ID.
type Driver struct {
	screens *screens.ScreenManager
	assets  AssetResolver
}

// NewDriver creates a screen driver pushing state to the given screens.
func NewDriver(screenManager *screens.ScreenManager, resolver AssetResolver) *Driver {
	return &Driver{screens: screenManager, assets: resolver}
}

// Integration implements appscenes.OutputDriver.
func (d *Driver) Integration() string {
	return devices.IntegrationScreen
}

// Apply implements appscenes.OutputDriver. Instructions of other kinds are ignored.
func (d *Driver) Apply(ctx context.Context, scene scenes.Ref, _ string, device *devices.Device, instruction scenes.Instruction) error {
	ins, ok := instruction.(scenes.ScreenInstruction)
	if !ok {
		return nil
	}

	st, err := d.State(scene, &ins)
	if err != nil {
		return err
	}
	if board := st.View.InfoBoard; board != nil && board.Handout != nil && board.Handout.Image == nil && ins.InfoBoard.Handout.Image != "" {
		DriverLogger.From(ctx, "sceneId", scene.SceneID, "deviceId", device.ID, "entryId", board.Handout.ID).
			Warn("handout shown without its image, the asset is not available")
	}
	// Per device, where the instruction is per target
	st.Touch = device.TouchMode()
	if ins.TouchLocked {
		st.Touch = devices.TouchNone
	}
	warnMissingArt(ctx, scene.SceneID, device.ID, st, ins.Entities)
	d.screens.GetOrCreate(device.ID).SetState(ctx, st)

	return nil
}

// warnMissingArt logs the tokens drawn as a placeholder while they have art.
func warnMissingArt(ctx context.Context, sceneID, deviceID string, st *state.ScreenState, entities []scenes.Entity) {
	for i := range entities {
		e := &entities[i]
		if e.Art == nil {
			continue
		}
		for _, layer := range st.Layers {
			if token, ok := layer.Entities[e.ID]; ok && token.Asset == nil {
				DriverLogger.From(ctx, "sceneId", sceneID, "deviceId", deviceID, "entityId", e.ID, "asset", e.Art.Asset).
					Warn("token drawn as a placeholder, its image is not available")
			}
		}
	}
}

// CheckDevice implements appdevices.Checker: a screen device can be reached while it has
// its screen open. Users looking at the device's screen don't count, only the device itself.
func (d *Driver) CheckDevice(_ context.Context, device *devices.Device) error {
	if h, ok := d.screens.Get(device.ID); ok {
		for _, conn := range h.Connections() {
			if conn.DeviceID == device.ID {
				return nil
			}
		}
	}

	return ErrNotConnected
}

// State builds the screen state for a screen instruction of the given scene.
func (d *Driver) State(scene scenes.Ref, ins *scenes.ScreenInstruction) (*state.ScreenState, error) {
	st := state.NewScreenState()
	st.View = &state.View{
		Kind:      ins.View,
		Component: ins.Component,
		Params:    ins.Params,
		Overlays:  ins.Overlays,
	}
	if ins.View == "" {
		st.View.Kind = scenes.ViewBlank
	}

	if ins.View == scenes.ViewBattleMap && ins.Camera != nil {
		st.Camera = &state.Camera{Center: ins.Camera.Center, Zoom: ins.Camera.Zoom}
	}
	if ins.View == scenes.ViewBattleMap {
		st.Ruler = ins.Ruler
		st.MapID = mapID(scene.SceneID, ins.Asset)
		if err := d.applyBattleMap(st, scene.SceneID, ins); err != nil {
			return nil, err
		}

		return st, nil
	}

	// A battle map has the entities on its layers, where fog can hide them
	if ins.ShowsEntities() {
		st.View.Roster = d.roster(ins)
	}

	if ins.View == scenes.ViewInfoBoard && ins.InfoBoard != nil {
		st.View.InfoBoard = d.infoBoard(scene.SceneID, ins.InfoBoard)
	}

	if ins.Asset != "" {
		asset, err := d.asset(scene.SceneID, ins.Asset)
		if err != nil {
			return nil, fmt.Errorf("screen view asset: %w", err)
		}
		st.View.Asset = asset
	}

	return st, nil
}

// roster returns the visible entities with their portraits, for a view without a battle map.
func (d *Driver) roster(ins *scenes.ScreenInstruction) []*state.Entity {
	result := make([]*state.Entity, 0, len(ins.Entities))
	for i := range ins.Entities {
		e := &ins.Entities[i]
		token := &state.Entity{ID: e.ID, Name: e.Name, Kind: e.Kind}
		d.dress(token, e.Art)
		showValues(token, ins.Values[e.ID])
		result = append(result, token)
	}

	return result
}

func showValues(token *state.Entity, values scenes.ShownValues) {
	token.Bars, token.Conditions = values.Bars, values.Conditions
}

// mapID tells battle maps apart, so a screen knows whether it was only drawn again. It is hashed, as the names of
// scenes and files may give away what is to come.
func mapID(sceneID, asset string) string {
	sum := sha256.Sum256([]byte(sceneID + "\x00" + asset))

	return hex.EncodeToString(sum[:8])
}

// infoBoard builds the content of an info board. A handout whose image is gone is shown without it: failing
// would leave the previous board on the screen, which may show what was hidden since.
func (d *Driver) infoBoard(sceneID string, board *scenes.InfoBoard) *state.InfoBoard {
	result := &state.InfoBoard{Entries: board.Entries}
	if h := board.Handout; h != nil {
		result.Handout = &state.Handout{ID: h.ID, Title: h.Title, Text: h.Text}
		if h.Image != "" {
			if image, err := d.asset(sceneID, h.Image); err == nil {
				result.Handout.Image = image
			}
		}
	}

	return result
}

// applyBattleMap adds the battle map the instruction points to: a battle map file, or a plain image
// shown under a default grid. Without an asset the battle map is empty.
func (d *Driver) applyBattleMap(st *state.ScreenState, sceneID string, ins *scenes.ScreenInstruction) error {
	if ins.Asset == "" {
		return nil
	}

	m := scenes.ImageBattleMap(ins.Asset)
	if scenes.IsBattleMapFile(ins.Asset) {
		var err error
		if m, err = d.assets.LoadBattleMap(sceneID, ins.Asset); err != nil {
			return fmt.Errorf("battle map: %w", err)
		}
	} else {
		asset, err := d.asset(sceneID, ins.Asset)
		if err != nil {
			return fmt.Errorf("screen view asset: %w", err)
		}
		st.View.Asset = asset
	}

	if m.BackgroundColor != "" {
		st.Environment.BackgroundColor = m.BackgroundColor
	}
	st.Grid.CellSize = m.Grid.CellSize
	st.Grid.Columns = m.Grid.Columns
	st.Grid.Rows = m.Grid.Rows
	st.Grid.XOffset = m.Grid.XOffset
	st.Grid.YOffset = m.Grid.YOffset
	st.Grid.Show = !m.Grid.Hidden
	st.Fog = &state.Fog{Rooms: m.Rooms}
	if ins.Fog != nil {
		st.Fog.Fog = *ins.Fog
	}
	if m.Grid.LineColor != "" {
		st.Grid.LineColor = m.Grid.LineColor
	}

	present := make(map[string]*scenes.Entity, len(ins.Entities))
	for i := range ins.Entities {
		present[ins.Entities[i].ID] = &ins.Entities[i]
	}

	unplaced := d.unplacedTokens(m, ins)
	for i := range m.Layers {
		if !layerShown(&m.Layers[i], ins.LayerGroups) {
			continue
		}
		layer, err := d.layer(sceneID, &m.Layers[i], present, ins.Positions)
		if err != nil {
			return fmt.Errorf("battle map layer %q: %w", m.Layers[i].ID, err)
		}
		// Entities the map doesn't place, but that were given a position during play (spawned ones), go
		// on the first entity layer
		if layer.Kind == scenes.MapLayerEntities && unplaced != nil {
			maps.Copy(layer.Entities, unplaced)
			unplaced = nil
		}
		st.Layers = append(st.Layers, layer)
	}
	if unplaced != nil {
		st.Layers = append(st.Layers, &state.Layer{ID: PlayLayerID, Kind: scenes.MapLayerEntities, Entities: unplaced})
	}
	for _, layer := range st.Layers {
		for id, token := range layer.Entities {
			showValues(token, ins.Values[id])
		}
	}

	return nil
}

// layerShown reports whether a layer is drawn: a layer in a group follows what the GM chose for the group, or the
// map's own initial choice when the GM chose nothing.
func layerShown(l *scenes.MapLayer, chosen map[string]bool) bool {
	if l.Group == "" {
		return true
	}
	if visible, ok := chosen[l.Group]; ok {
		return visible
	}

	return !l.Hidden // All layers of a group start the same, the map is validated for it
}

// PlayLayerID is the ID of the entity layer added to a battle map without one, to draw the entities
// that were given a position during play.
const PlayLayerID = "play"

// dress gives a token the size and image of its art, without art it is a placeholder of one cell. Art that can't
// be loaded is left out: one token must not keep the whole map from the screen.
func (d *Driver) dress(token *state.Entity, art *scenes.TokenArt) {
	token.Size = vectors.Vector2D{X: 1, Y: 1}
	if art == nil {
		return
	}
	token.Size = cellsOrOne(art.Size)
	if asset, err := d.asset(art.Location, art.Asset); err == nil {
		token.Asset = asset
	}
}

// unplacedTokens returns tokens of the visible entities the map doesn't place but that have
// a position in the state, nil when there are none.
func (d *Driver) unplacedTokens(m *scenes.BattleMap, ins *scenes.ScreenInstruction) map[string]*state.Entity {
	placed := map[string]bool{}
	for i := range m.Layers {
		for _, e := range m.Layers[i].Entities {
			placed[e.Entity] = true
		}
	}

	var result map[string]*state.Entity
	for i := range ins.Entities {
		e := &ins.Entities[i]
		pos, ok := ins.Positions[e.ID]
		if !ok || placed[e.ID] {
			continue
		}
		if result == nil {
			result = map[string]*state.Entity{}
		}
		result[e.ID] = &state.Entity{
			ID:       e.ID,
			Name:     e.Name,
			Kind:     e.Kind,
			Position: pos,
			AboveFog: len(e.ControlledBy) > 0,
		}
		d.dress(result[e.ID], e.Art)
	}

	return result
}

// MoveEntity implements appscenes.BattleMapDriver: the device's screen gets only the moved token.
func (d *Driver) MoveEntity(ctx context.Context, _ scenes.Ref, device *devices.Device, entityID string, position vectors.Vector2D) error {
	if screen, ok := d.screens.Get(device.ID); ok {
		screen.MoveEntity(ctx, entityID, position)
	}

	return nil
}

// SetFog implements appscenes.BattleMapDriver: the device's screen gets only the fog, and the tokens it changes.
func (d *Driver) SetFog(ctx context.Context, _ scenes.Ref, device *devices.Device, fog scenes.Fog) error {
	if screen, ok := d.screens.Get(device.ID); ok {
		screen.SetFog(ctx, fog)
	}

	return nil
}

// Ping implements appscenes.BattleMapDriver.
func (d *Driver) Ping(ctx context.Context, device *devices.Device, ping scenes.Ping) error {
	if screen, ok := d.screens.Get(device.ID); ok {
		screen.Broadcast(ctx, &screensv1.ServerMessage{Action: &screensv1.ServerMessage_Ping{Ping: &screensv1.Ping{
			X: float32(ping.Position.X), Y: float32(ping.Position.Y), InitiatorId: ping.InitiatorID, Name: ping.Name,
		}}})
	}

	return nil
}

// Measure implements appscenes.BattleMapDriver.
func (d *Driver) Measure(ctx context.Context, device *devices.Device, m scenes.Measurement) error {
	if screen, ok := d.screens.Get(device.ID); ok {
		screen.Broadcast(ctx, &screensv1.ServerMessage{Action: &screensv1.ServerMessage_MeasureUpdate{MeasureUpdate: &screensv1.Measure{
			Id: m.ID, StartX: m.Start.X, StartY: m.Start.Y, EndX: m.End.X, EndY: m.End.Y, Done: m.Done, Name: m.Name,
		}}})
	}

	return nil
}

// SetCamera implements appscenes.BattleMapDriver: the device's screen gets only the camera.
func (d *Driver) SetCamera(ctx context.Context, _ scenes.Ref, device *devices.Device, camera scenes.Camera) error {
	d.screens.GetOrCreate(device.ID).SetCamera(ctx, state.Camera{Center: camera.Center, Zoom: camera.Zoom})

	return nil
}

func (d *Driver) layer(sceneID string, l *scenes.MapLayer, present map[string]*scenes.Entity, positions map[string]vectors.Vector2D) (*state.Layer, error) {
	result := &state.Layer{ID: l.ID, Kind: l.Kind}

	if l.Kind == scenes.MapLayerImage || l.Kind == scenes.MapLayerPolygon || l.Kind == scenes.MapLayerPath {
		// Polygons and paths may be a plain colour
		if l.Asset != "" || l.Kind == scenes.MapLayerImage {
			asset, err := d.asset(sceneID, l.Asset)
			if err != nil {
				return nil, err
			}
			result.Asset = asset
		}
		result.Points, result.Holes, result.Color = l.Points, l.Holes, l.Color
		result.TexelsPerCell, result.Width, result.Loop = l.TexelsPerCell, l.Width, l.Loop
		result.Position = l.Position
		result.Size = l.Size
		result.Opacity = 1
		if l.Opacity != nil {
			result.Opacity = *l.Opacity
		}

		return result, nil
	}

	result.Entities = make(map[string]*state.Entity, len(l.Entities))
	for i := range l.Entities {
		placed := &l.Entities[i]
		entity, ok := present[placed.Entity]
		if !ok {
			continue
		}

		token := &state.Entity{
			ID:       entity.ID,
			Name:     entity.Name,
			Kind:     entity.Kind,
			Position: placed.Position,
			AboveFog: len(entity.ControlledBy) > 0,
			Rotation: placed.Rotation,
		}
		if pos, ok := positions[entity.ID]; ok {
			token.Position = pos
		}
		d.dress(token, entity.Art)
		result.Entities[entity.ID] = token
	}

	for i := range l.InstanceGroups {
		g := &l.InstanceGroups[i]
		asset, err := d.asset(sceneID, g.Asset)
		if err != nil {
			return nil, fmt.Errorf("instance group %q: %w", g.ID, err)
		}
		result.InstanceGroups = append(result.InstanceGroups, &state.InstanceGroup{
			ID:        g.ID,
			Asset:     asset,
			Size:      cellsOrOne(g.Size),
			Instances: g.Instances,
		})
	}

	return result, nil
}

func (d *Driver) asset(sceneID, ref string) (*state.Asset, error) {
	asset, err := d.assets.Resolve(sceneID, ref)
	if err != nil {
		return nil, err
	}

	return &state.Asset{ID: ref, Name: ref, Url: asset.URL, MediaType: asset.MediaType}, nil
}

func cellsOrOne(size *vectors.Vector2D) vectors.Vector2D {
	if size == nil {
		return vectors.Vector2D{X: 1, Y: 1}
	}

	return *size
}
