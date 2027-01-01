package scenes

import (
	"context"
	"maps"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
)

// Snapshot is what is being played, all of it at the same moment.
type Snapshot struct {
	CampaignID string       // Empty when no campaign is selected
	Scene      *ActiveScene // Nil when no scene is active
}

// ActiveScene is the scene being played.
type ActiveScene struct {
	Config         *scenes.Config // Shared, must not be modified
	Ref            scenes.Ref
	Entities       []ActiveEntity     // The entities present, hidden ones included
	Targets        scenes.Targets     // What can be adjusted
	LayerGroups    []ActiveLayerGroup // Of the battle map, nil without a map file that can be read
	InfoBoard      *ActiveInfoBoard   // Nil when the scene has none
	MovementLocked bool               // The GM froze token movement by players
	TouchLocked    bool               // The GM locked the touch screens
}

// ActiveEntity is an entity present in the active scene.
type ActiveEntity struct {
	scenes.Entity

	Position *vectors.Vector2D // Where it was moved to during play, nil when it stands where the battle map places it
	// Values are the bars and conditions the scene keeps, empty for an entity linked to a character
	Values scenes.EntityValues
}

// ActiveLayerGroup is a group of layers of the battle map of the active scene, with whether it is drawn now.
type ActiveLayerGroup struct {
	Name    string
	Visible bool
}

// layerChoices is what is needed to tell which layer groups are drawn, next to the map file.
type layerChoices struct {
	files  []string        // The battle map files the scene shows
	chosen map[string]bool // What the GM chose per group
}

// Snapshot returns what is being played now.
func (s *SceneService) Snapshot(ctx context.Context) Snapshot {
	snapshot, layers := s.snapshot(ctx)
	if snapshot.Scene != nil {
		// Without the lock, as it reads the map file
		snapshot.Scene.LayerGroups = s.layerGroups(ctx, snapshot.Scene.Ref.SceneID, layers)
	}

	return snapshot
}

func (s *SceneService) snapshot(ctx context.Context) (Snapshot, layerChoices) {
	s.lock.Lock()
	defer s.lock.Unlock()

	result := Snapshot{CampaignID: s.sessions.CurrentCampaign()}
	if s.active == nil {
		return result, layerChoices{}
	}
	result.Scene = &ActiveScene{
		Config:         s.active.Config,
		Ref:            s.active.Ref(),
		Entities:       s.entities(),
		InfoBoard:      s.infoBoard(),
		MovementLocked: s.active.State.MovementLocked,
		TouchLocked:    s.active.State.TouchLocked,
	}
	logger := SceneLogger.From(ctx, "sceneId", s.active.ID())
	targets, err := s.active.Targets()
	if err != nil {
		logger.Error("could not read the targets of the active scene", "error", err)
	}
	result.Scene.Targets = targets

	ins, err := s.active.Instructions()
	if err != nil {
		logger.Error("could not read the instructions of the active scene", "error", err)

		return result, layerChoices{}
	}
	layers := layerChoices{chosen: maps.Clone(s.active.State.LayerGroups)}
	for _, target := range slices.Sorted(maps.Keys(ins.Screens)) {
		screen := ins.Screens[target]
		if screen.View == scenes.ViewBattleMap && scenes.IsBattleMapFile(screen.Asset) {
			layers.files = append(layers.files, screen.Asset)
		}
	}

	return result, layers
}

// entities returns the entities present in the active scene. The caller holds the lock.
func (s *SceneService) entities() []ActiveEntity {
	entities := s.active.Entities()
	result := make([]ActiveEntity, 0, len(entities))
	for i := range entities {
		ae := ActiveEntity{Entity: entities[i]}
		if ae.CharacterID == "" {
			ae.Values = s.active.State.Values[ae.ID].Clone()
		}
		if pos, ok := s.active.Position(ae.ID); ok {
			ae.Position = &pos
		}
		result = append(result, ae)
	}

	return result
}

// layerGroups returns the layer groups of the first map file that can be read, and whether each is drawn: what the GM
// chose, or else what the map starts with.
func (s *SceneService) layerGroups(ctx context.Context, sceneID string, layers layerChoices) []ActiveLayerGroup {
	if s.maps == nil {
		return nil
	}
	for _, file := range layers.files {
		battleMap, err := s.maps.LoadBattleMap(sceneID, file)
		if err != nil {
			SceneLogger.From(ctx, "sceneId", sceneID).Warn("could not read the layer groups of the battle map", "asset", file, "error", err)

			continue
		}
		groups := battleMap.Groups()
		result := make([]ActiveLayerGroup, 0, len(groups))
		for _, g := range groups {
			visible, chosen := layers.chosen[g.Name]
			result = append(result, ActiveLayerGroup{Name: g.Name, Visible: visible || (!chosen && !g.Hidden)})
		}

		return result
	}

	return nil
}
