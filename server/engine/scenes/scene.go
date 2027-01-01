package scenes

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
)

var (
	// ErrStateMismatch is returned when a state does not belong to the given configuration.
	ErrStateMismatch = errors.New("state does not belong to scene")
)

// Scene is a loaded scene: its read-only [Config] together with its runtime [State].
type Scene struct {
	Config *Config
	State  *State
}

// Load combines a configuration with its saved state. A nil state creates a fresh one from the
// configuration. Entities added to the configuration since the state was saved are picked up; a
// saved variant that no longer exists falls back to the default variant.
func Load(cfg *Config, state *State) (*Scene, error) {
	if state == nil {
		s, err := NewState(cfg)
		if err != nil {
			return nil, err
		}

		return &Scene{Config: cfg, State: s}, nil
	}
	if state.SceneID != cfg.ID {
		return nil, fmt.Errorf("state %q, scene %q: %w", state.SceneID, cfg.ID, ErrStateMismatch)
	}

	state.sync(cfg)
	if _, err := cfg.ResolveVariantID(state.VariantID); err != nil {
		id, err := cfg.ResolveVariantID("")
		if err != nil {
			return nil, err
		}
		state.VariantID = id
	}

	return &Scene{Config: cfg, State: state}, nil
}

// ID returns the scene ID.
func (s *Scene) ID() string {
	return s.Config.ID
}

// Ref returns the scene and active variant.
func (s *Scene) Ref() Ref {
	return Ref{SceneID: s.Config.ID, VariantID: s.State.VariantID}
}

// Instructions returns the effective instructions of the scene. It layers three sources, later ones
// replacing earlier ones per target:
//
//  1. The config's base instructions.
//  2. The active variant's instructions (`State.VariantID`; empty means base only).
//  3. The state's live overrides (`State.Overrides`), set by `Scene.Adjust` — e.g. the GM turning the
//     music down mid-scene.
//
// Replacement is per target and kind, not per field: an override for `lights.ambient` replaces the whole
// light instruction for that target. Targets not mentioned keep the instruction from the layer below.
//
// `Config.Resolve(variantID)` gives layers 1–2 only. Empty `variantID` → `Config.DefaultVariant`; unknown
// variant → `ErrVariantNotFound`.
//
// Switching variant (`Scene.SetVariant`) **clears the live overrides**: a variant is a deliberate change of
// the whole scene's look. Choosing the variant that is already active keeps them.
//
// During play a GM doesn't send whole instructions but an `Adjustment` (`Scene.Apply`): a light's on / off,
// brightness or colour, music's play / pause or volume, or a preset of a custom target. Only the changed
// fields are sent; they are laid over the target's effective instruction, and the result becomes the
// override. A light or music target must already be instructed. `Scene.ClearAdjustment` drops one target's
// override. An override is a copy of the whole instruction, so later edits of the other fields in the scene
// file only show once it is dropped. A preset stays the target's instruction like any adjustment, so an
// MQTT device gets it again when it reconnects.
//
//documentit:markdown docs/architecture/scenes.md "### Effective instructions"
func (s *Scene) Instructions() (Instructions, error) {
	ins, err := s.Config.Resolve(s.State.VariantID)
	if err != nil {
		return Instructions{}, err
	}

	ins = ins.Merge(s.State.Overrides)
	for target := range ins.Screens {
		screen := ins.Screens[target]
		screen.TouchLocked = s.State.TouchLocked
		ins.Screens[target] = screen
		if screen.View == ViewInfoBoard && s.State.Handout != nil {
			screen.Handout = *s.State.Handout
			ins.Screens[target] = screen
		}
		if !screen.ShowsEntities() {
			continue
		}
		screen.Entities = s.VisibleEntities()
		for i := range screen.Entities {
			if ref := screen.Entities[i].Token; ref != "" {
				screen.Entities[i].Art = s.Config.TokenArt(ref)
			}
		}
		// Only battle maps place them: a move must not send the other views again
		if screen.View != ViewBattleMap {
			ins.Screens[target] = screen

			continue
		}
		for i := range screen.Entities {
			id := screen.Entities[i].ID
			if pos, ok := s.Position(id); ok {
				if screen.Positions == nil {
					screen.Positions = map[string]vectors.Vector2D{}
				}
				screen.Positions[id] = pos
			}
		}
		if len(s.State.LayerGroups) > 0 {
			screen.LayerGroups = maps.Clone(s.State.LayerGroups)
		}
		screen.Fog = s.State.Fog.Clone()
		if camera, ok := s.State.Cameras[target]; ok {
			screen.Camera = &camera
		}
		ins.Screens[target] = screen
	}

	return ins, nil
}

// BattleMapTargets returns the screen targets that show a battle map, sorted.
func (s *Scene) BattleMapTargets() ([]string, error) {
	ins, err := s.Instructions()
	if err != nil {
		return nil, err
	}

	var result []string
	for _, target := range slices.Sorted(maps.Keys(ins.Screens)) {
		if ins.Screens[target].View == ViewBattleMap {
			result = append(result, target)
		}
	}

	return result, nil
}

// Position returns where an entity was moved to during play. False when it was never moved, so it
// stands where the battle map places it.
func (s *Scene) Position(entityID string) (vectors.Vector2D, bool) {
	es, ok := s.State.Entities[entityID]
	if !ok || es.Position == nil {
		return vectors.Vector2D{}, false
	}

	return *es.Position, true
}

// SetVariant switches the active variant (empty for the default). Live overrides are cleared, as
// switching variants is a deliberate change of the whole scene's look. Choosing the variant that is
// already active is no switch and keeps them.
func (s *Scene) SetVariant(variantID string) error {
	id, err := s.Config.ResolveVariantID(variantID)
	if err != nil {
		return err
	}
	if id == s.State.VariantID {
		return nil
	}
	s.State.VariantID = id
	s.State.Overrides = Instructions{}
	s.State.Handout = nil

	return nil
}

// Adjust applies live overrides on top of the current instructions, e.g. the GM turning down the
// music or changing a light colour mid-scene.
func (s *Scene) Adjust(overrides Instructions) {
	s.State.Overrides = s.State.Overrides.Merge(overrides)
}

// Entities returns the entities currently present: configured and spawned entities that have not
// been removed, with their runtime hidden status.
func (s *Scene) Entities() []Entity {
	var result []Entity
	add := func(e Entity) { //nolint:gocritic // a copy, it is changed
		es, ok := s.State.Entities[e.ID]
		if !ok || es.Removed {
			return
		}
		e.Hidden = es.Hidden
		e.CharacterID = es.CharacterID
		e.ControlledBy = slices.Clone(es.ControlledBy)
		result = append(result, e)
	}

	for i := range s.Config.Entities {
		add(s.Config.Entities[i])
	}
	for i := range s.State.Spawned {
		add(s.State.Spawned[i])
	}

	return result
}

// HasCharacter reports whether a present entity looks like the character or is linked to it.
func (s *Scene) HasCharacter(characterID string) bool {
	entities := s.Entities()

	return slices.ContainsFunc(entities, func(e Entity) bool { //nolint:gocritic // the signature of ContainsFunc
		return e.CharacterID == characterID || e.CharacterToken == characterID
	})
}

// VisibleEntities returns the present entities that are not hidden from players.
func (s *Scene) VisibleEntities() []Entity {
	var result []Entity
	entities := s.Entities()
	for i := range entities {
		if !entities[i].Hidden {
			result = append(result, entities[i])
		}
	}

	return result
}
