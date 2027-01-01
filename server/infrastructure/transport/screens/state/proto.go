package state

import (
	"maps"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var touchModes = map[devices.TouchMode]screensv1.TouchMode{
	devices.TouchNone:    screensv1.TouchMode_TOUCH_MODE_NONE,
	devices.TouchView:    screensv1.TouchMode_TOUCH_MODE_VIEW,
	devices.TouchControl: screensv1.TouchMode_TOUCH_MODE_CONTROL,
}

var diagonalRules = map[scenes.DiagonalRule]screensv1.DiagonalRule{
	scenes.DiagonalOneSquare:   screensv1.DiagonalRule_DIAGONAL_RULE_ONE_SQUARE,
	scenes.DiagonalAlternating: screensv1.DiagonalRule_DIAGONAL_RULE_ALTERNATING,
	scenes.DiagonalStraight:    screensv1.DiagonalRule_DIAGONAL_RULE_STRAIGHT,
}

// DiagonalRuleProto converts a diagonal rule to its message value.
func DiagonalRuleProto(rule scenes.DiagonalRule) screensv1.DiagonalRule {
	return diagonalRules[rule]
}

// DiagonalRule converts a message value to a diagonal rule, the default when unspecified and empty when unknown.
func DiagonalRule(rule screensv1.DiagonalRule) scenes.DiagonalRule {
	if rule == screensv1.DiagonalRule_DIAGONAL_RULE_UNSPECIFIED {
		return scenes.DiagonalOneSquare
	}
	for r, p := range diagonalRules {
		if p == rule {
			return r
		}
	}

	return ""
}

func rulerProto(r *scenes.Ruler) *screensv1.Ruler {
	if r == nil {
		return nil
	}

	return &screensv1.Ruler{DiagonalRule: DiagonalRuleProto(r.Diagonal), FeetPerSquare: r.FeetPerSquare}
}

var viewKinds = map[scenes.ViewKind]screensv1.ViewKind{
	scenes.ViewBattleMap: screensv1.ViewKind_VIEW_KIND_BATTLEMAP,
	scenes.ViewScenery:   screensv1.ViewKind_VIEW_KIND_SCENERY,
	scenes.ViewInfoBoard: screensv1.ViewKind_VIEW_KIND_INFOBOARD,
	scenes.ViewCustom:    screensv1.ViewKind_VIEW_KIND_CUSTOM,
	scenes.ViewSplash:    screensv1.ViewKind_VIEW_KIND_SPLASH,
	scenes.ViewBlank:     screensv1.ViewKind_VIEW_KIND_BLANK,
}

var overlayKinds = map[scenes.OverlayKind]screensv1.OverlayKind{
	scenes.OverlayInitiative: screensv1.OverlayKind_OVERLAY_KIND_INITIATIVE,
	scenes.OverlayEntities:   screensv1.OverlayKind_OVERLAY_KIND_ENTITIES,
	scenes.OverlayCustom:     screensv1.OverlayKind_OVERLAY_KIND_CUSTOM,
}

var entityKinds = map[scenes.EntityKind]screensv1.EntityKind{
	scenes.EntityPlayer: screensv1.EntityKind_ENTITY_KIND_PLAYER,
	scenes.EntityNPC:    screensv1.EntityKind_ENTITY_KIND_NPC,
	scenes.EntityEnemy:  screensv1.EntityKind_ENTITY_KIND_ENEMY,
	scenes.EntityObject: screensv1.EntityKind_ENTITY_KIND_OBJECT,
}

var layerKinds = map[scenes.MapLayerKind]screensv1.LayerKind{
	scenes.MapLayerImage:    screensv1.LayerKind_LAYER_KIND_IMAGE,
	scenes.MapLayerEntities: screensv1.LayerKind_LAYER_KIND_ENTITIES,
	scenes.MapLayerPolygon:  screensv1.LayerKind_LAYER_KIND_POLYGON,
	scenes.MapLayerPath:     screensv1.LayerKind_LAYER_KIND_PATH,
}

// ToProto converts the screen state into the message sent to screens, without what the fog hides.
func (s *ScreenState) ToProto() *screensv1.ScreenState {
	if s == nil {
		return nil
	}
	msg := s.toProto(func(e *Entity) bool { return !s.Fogged(e) })
	if s.Fog != nil && s.Fog.Enabled {
		msg.Fog = s.Fog.PlayerProto()
	}

	return msg
}

// GMProto converts the screen state into the message sent to a GM, who sees everything.
func (s *ScreenState) GMProto() *screensv1.ScreenState {
	if s == nil {
		return nil
	}
	msg := s.toProto(func(*Entity) bool { return true })
	msg.Fog = s.Fog.GMProto()

	return msg
}

func (s *ScreenState) toProto(shown func(*Entity) bool) *screensv1.ScreenState {
	if s == nil {
		return nil
	}

	layers := make([]*screensv1.Layer, 0, len(s.Layers))
	for _, l := range s.Layers {
		if l != nil {
			layers = append(layers, l.toProto(shown))
		}
	}

	return &screensv1.ScreenState{
		Touch:        touchModes[s.Touch],
		Ruler:        rulerProto(s.Ruler),
		MapId:        s.MapID,
		Environment:  s.Environment.ToProto(),
		Grid:         s.Grid.ToProto(),
		Layer:        layers,
		View:         s.View.ToProto(),
		Camera:       s.Camera.ToProto(),
		SplashScreen: s.SplashScreen.ToProto(),
	}
}

// ToProto converts the environment into its proto message.
func (e *Environment) ToProto() *screensv1.Environment {
	if e == nil {
		return nil
	}

	return &screensv1.Environment{
		CurrentTime:     timestamppb.New(e.CurrentTime),
		BackgroundColor: e.BackgroundColor,
		LightIntensity:  e.LightIntensity,
	}
}

// ToProto converts the grid settings into its proto message.
func (g *GridSettings) ToProto() *screensv1.GridSettings {
	if g == nil {
		return nil
	}

	return &screensv1.GridSettings{
		XOffset:   int32(g.XOffset), //nolint:gosec // G115 pixel offsets fit in an int32
		YOffset:   int32(g.YOffset), //nolint:gosec // G115 pixel offsets fit in an int32
		XRatio:    int32(g.XRatio),  //nolint:gosec // G115 ratios fit in an int32
		YRatio:    int32(g.YRatio),  //nolint:gosec // G115 ratios fit in an int32
		Show:      g.Show,
		CellSize:  g.CellSize,
		LineColor: g.LineColor,
		Columns:   int32(g.Columns), //nolint:gosec // G115 map sizes fit in an int32
		Rows:      int32(g.Rows),    //nolint:gosec // G115 map sizes fit in an int32
	}
}

// ToProto converts the layer into its proto message, entities are sorted by ID.
func (l *Layer) ToProto() *screensv1.Layer {
	return l.toProto(func(*Entity) bool { return true })
}

func (l *Layer) toProto(shown func(*Entity) bool) *screensv1.Layer {
	if l == nil {
		return nil
	}

	entities := make([]*screensv1.Entity, 0, len(l.Entities))
	for _, id := range slices.Sorted(maps.Keys(l.Entities)) {
		if e := l.Entities[id]; e != nil && shown(e) {
			entities = append(entities, e.ToProto())
		}
	}

	groups := make([]*screensv1.InstanceGroup, 0, len(l.InstanceGroups))
	for _, g := range l.InstanceGroups {
		if g != nil {
			groups = append(groups, g.ToProto())
		}
	}

	msg := &screensv1.Layer{
		Id:            l.ID,
		Kind:          layerKinds[l.Kind],
		Entity:        entities,
		Asset:         l.Asset.ToProto(),
		Position:      vectorToProto(l.Position),
		Opacity:       l.Opacity,
		InstanceGroup: groups,
		Point:         vectorsToProto(l.Points),
		Color:         l.Color,
		TexelsPerCell: l.TexelsPerCell,
		Width:         l.Width,
		Loop:          l.Loop,
	}
	for _, hole := range l.Holes {
		msg.Hole = append(msg.Hole, &screensv1.Polygon{Point: vectorsToProto(hole)})
	}
	if l.Size != nil {
		msg.Size = vectorToProto(*l.Size)
	}

	return msg
}

// ToProto converts the instance group into its proto message.
func (g *InstanceGroup) ToProto() *screensv1.InstanceGroup {
	if g == nil {
		return nil
	}

	instances := make([]*screensv1.Instance, 0, len(g.Instances))
	for _, i := range g.Instances {
		msg := &screensv1.Instance{X: i.X, Y: i.Y, Rotation: i.Rotation, Mirror: i.Mirror, Color: i.Color}
		if i.Scale != nil {
			msg.ScaleX, msg.ScaleY = i.Scale.X, i.Scale.Y
		}
		instances = append(instances, msg)
	}

	return &screensv1.InstanceGroup{
		Id:       g.ID,
		Asset:    g.Asset.ToProto(),
		Size:     vectorToProto(g.Size),
		Instance: instances,
	}
}

// ToProto converts the entity into its proto message.
func (e *Entity) ToProto() *screensv1.Entity {
	if e == nil {
		return nil
	}

	return &screensv1.Entity{
		Id:        e.ID,
		Name:      e.Name,
		Kind:      entityKinds[e.Kind],
		Asset:     e.Asset.ToProto(),
		Position:  vectorToProto(e.Position),
		Size:      vectorToProto(e.Size),
		Rotation:  e.Rotation,
		Hidden:    e.Hidden,
		AboveFog:  e.AboveFog,
		Bar:       barsProto(e.Bars),
		Condition: conditionsProto(e.Conditions),
	}
}

func barsProto(bars []scenes.ShownBar) []*screensv1.Bar {
	result := make([]*screensv1.Bar, 0, len(bars))
	for _, b := range bars {
		result = append(result, &screensv1.Bar{
			Name:    b.Name,
			Current: int32(b.Current), //nolint:gosec // G115 values are bounded by scenes.MaxBarValue
			Max:     int32(b.Max),     //nolint:gosec // G115 values are bounded by scenes.MaxBarValue
		})
	}

	return result
}

func conditionsProto(conditions []scenes.ShownCondition) []*screensv1.Condition {
	result := make([]*screensv1.Condition, 0, len(conditions))
	for _, c := range conditions {
		result = append(result, &screensv1.Condition{
			Name:   c.Name,
			Icon:   c.Icon,
			Rounds: int32(c.Rounds), //nolint:gosec // G115 rounds are bounded by scenes.MaxRounds
		})
	}

	return result
}

// ToProto converts the asset into its proto message.
func (a *Asset) ToProto() *screensv1.Asset {
	if a == nil {
		return nil
	}

	return &screensv1.Asset{
		Id:        a.ID,
		Name:      a.Name,
		Url:       a.Url,
		MediaType: a.MediaType,
	}
}

// ToProto converts the view into its proto message.
func (v *View) ToProto() *screensv1.View {
	if v == nil {
		return nil
	}

	overlays := make([]*screensv1.Overlay, 0, len(v.Overlays))
	for _, o := range v.Overlays {
		overlays = append(overlays, &screensv1.Overlay{
			Kind:      overlayKinds[o.Kind],
			Component: optionalString(o.Component),
			Params:    o.Params,
		})
	}

	var roster []*screensv1.Entity
	for _, e := range v.Roster {
		roster = append(roster, e.ToProto())
	}

	return &screensv1.View{
		Roster:    roster,
		Kind:      viewKinds[v.Kind],
		Asset:     v.Asset.ToProto(),
		Component: optionalString(v.Component),
		Params:    v.Params,
		Overlay:   overlays,
		InfoBoard: v.InfoBoard.ToProto(),
	}
}

// ToProto converts the info board into its proto message.
func (b *InfoBoard) ToProto() *screensv1.InfoBoard {
	if b == nil {
		return nil
	}

	msg := &screensv1.InfoBoard{}
	for _, e := range b.Entries {
		msg.Entry = append(msg.Entry, &screensv1.InfoBoardEntry{Id: e.ID, Title: e.Title})
	}
	if h := b.Handout; h != nil {
		msg.Handout = &screensv1.InfoBoardHandout{Id: h.ID, Title: h.Title, Text: h.Text, Image: h.Image.ToProto()}
	}

	return msg
}

// ToProto converts the camera into its proto message.
func (c *Camera) ToProto() *screensv1.Camera {
	if c == nil {
		return nil
	}

	return &screensv1.Camera{
		Center: vectorToProto(c.Center),
		Zoom:   c.Zoom,
	}
}

// ToProto converts the splash screen into its proto message.
func (s *SplashScreen) ToProto() *screensv1.SplashScreen {
	if s == nil {
		return nil
	}

	return &screensv1.SplashScreen{
		Show:          s.Show,
		Title:         new(s.Title),
		Subtitle:      new(s.Subtitle),
		BackgroundHex: new(s.BackgroundColor),
	}
}

func vectorToProto(v vectors.Vector2D) *screensv1.Vector2 {
	return &screensv1.Vector2{X: v.X, Y: v.Y}
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func vectorsToProto(points []vectors.Vector2D) []*screensv1.Vector2 {
	if len(points) == 0 {
		return nil
	}
	result := make([]*screensv1.Vector2, 0, len(points))
	for _, p := range points {
		result = append(result, vectorToProto(p))
	}

	return result
}
