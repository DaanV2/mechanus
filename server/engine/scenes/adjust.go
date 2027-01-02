package scenes

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/devices"
)

var (
	// ErrTargetNotFound is returned when adjusting a target the scene does not instruct.
	ErrTargetNotFound = errors.New("target not found")
	// ErrPresetNotFound is returned when a scene does not have the requested preset.
	ErrPresetNotFound = errors.New("preset not found")
	// ErrInvalidAdjustment is returned for an adjustment without changes, or with a value out of range.
	ErrInvalidAdjustment = errors.New("invalid adjustment")
	// ErrInvalidPreset is returned for a configured preset that cannot be used.
	ErrInvalidPreset = errors.New("invalid preset")
)

// Preset is a named payload for a custom target, prepared by the GM to use during play.
type Preset struct {
	ID      string          `json:"id"`             // Unique within the scene
	Name    string          `json:"name,omitempty"` // Display name, the ID when empty
	Payload json.RawMessage `json:"payload"`        // Opaque payload, see [CustomInstruction]
}

// Adjustment is a live change of one target, see [Scene.Apply]. It only carries what changes, so
// the rest of the target's instruction is kept.
type Adjustment interface {
	// overrides returns the override that makes the change on top of the scene's current instructions.
	overrides(s *Scene, current Instructions) (Instructions, error)
}

// LightAdjustment changes a light target. Nil fields are left as they are.
type LightAdjustment struct {
	Target     string
	On         *bool
	Brightness *float64 // Between 0.0 and 1.0
	Color      *string  // Hex color code, e.g. "#ff8800"
}

// MusicAdjustment changes a music target. Nil fields are left as they are.
type MusicAdjustment struct {
	Target string
	Action *MusicAction // [MusicPlay] or [MusicPause]
	Volume *float64     // Between 0.0 and 1.0
}

// PresetAdjustment gives the preset's custom target its payload.
type PresetAdjustment struct {
	PresetID string
}

func (a LightAdjustment) overrides(_ *Scene, current Instructions) (Instructions, error) {
	if a.On == nil && a.Brightness == nil && a.Color == nil {
		return Instructions{}, fmt.Errorf("%w: nothing to change", ErrInvalidAdjustment)
	}
	light, ok := current.Lights[a.Target]
	if !ok {
		return Instructions{}, fmt.Errorf("light %q: %w", a.Target, ErrTargetNotFound)
	}
	if a.On != nil {
		light.On = *a.On
	}
	if a.Brightness != nil {
		if !isFraction(*a.Brightness) {
			return Instructions{}, fmt.Errorf("%w: brightness %v is not between 0 and 1", ErrInvalidAdjustment, *a.Brightness)
		}
		light.Brightness = *a.Brightness
	}
	if a.Color != nil {
		if !hexColor.MatchString(*a.Color) {
			return Instructions{}, fmt.Errorf("%w: color is not a #rrggbb hex code", ErrInvalidAdjustment)
		}
		light.Color = *a.Color
	}

	return Instructions{Lights: map[string]*LightInstruction{a.Target: light}}, nil
}

func (a MusicAdjustment) overrides(_ *Scene, current Instructions) (Instructions, error) {
	if a.Action == nil && a.Volume == nil {
		return Instructions{}, fmt.Errorf("%w: nothing to change", ErrInvalidAdjustment)
	}
	music, ok := current.Music[a.Target]
	if !ok {
		return Instructions{}, fmt.Errorf("music %q: %w", a.Target, ErrTargetNotFound)
	}
	if a.Action != nil {
		if *a.Action != MusicPlay && *a.Action != MusicPause {
			return Instructions{}, fmt.Errorf("%w: action %q is not play or pause", ErrInvalidAdjustment, *a.Action)
		}
		music.Action = *a.Action
	}
	if a.Volume != nil {
		if !isFraction(*a.Volume) {
			return Instructions{}, fmt.Errorf("%w: volume %v is not between 0 and 1", ErrInvalidAdjustment, *a.Volume)
		}
		music.Volume = *a.Volume
	}

	return Instructions{Music: map[string]*MusicInstruction{a.Target: music}}, nil
}

func (a PresetAdjustment) overrides(s *Scene, _ Instructions) (Instructions, error) {
	for target, presets := range s.Config.Presets {
		for _, p := range presets {
			if p.ID == a.PresetID {
				return Instructions{Custom: map[string]*CustomInstruction{target: {Payload: p.Payload}}}, nil
			}
		}
	}

	return Instructions{}, fmt.Errorf("%q: %w", a.PresetID, ErrPresetNotFound)
}

// isFraction reports whether v is between 0 and 1. NaN is not.
func isFraction(v float64) bool {
	return v >= 0 && v <= 1
}

// Apply makes a live change on top of the current instructions. Nothing changes when it is refused.
func (s *Scene) Apply(a Adjustment) error {
	current, err := s.Instructions()
	if err != nil {
		return err
	}
	overrides, err := a.overrides(s, current)
	if err != nil {
		return err
	}
	s.Adjust(overrides)

	return nil
}

// ClearAdjustment drops the live override of one light, music or custom target, so it follows the
// active variant again. Dropping a target that was not adjusted does nothing.
func (s *Scene) ClearAdjustment(kind devices.Kind, target string) error {
	switch kind {
	case devices.KindLight:
		delete(s.State.Overrides.Lights, target)

		return nil
	case devices.KindMusic:
		delete(s.State.Overrides.Music, target)

		return nil
	case devices.KindCustom:
		delete(s.State.Overrides.Custom, target)

		return nil
	case devices.KindScreen: // There is no live change of screens to drop
	}

	return fmt.Errorf("%w: %q targets cannot be adjusted", ErrInvalidAdjustment, kind)
}

// LightTarget is a light target of a loaded scene with what it is instructed to do.
type LightTarget struct {
	Target      string
	Instruction *LightInstruction
	Adjusted    bool // Changed live, see [Scene.ClearAdjustment]
}

// MusicTarget is a music target of a loaded scene with what it is instructed to do.
type MusicTarget struct {
	Target      string
	Instruction *MusicInstruction
	Adjusted    bool // Changed live, see [Scene.ClearAdjustment]
}

// CustomTarget is a custom target of a loaded scene that has presets.
type CustomTarget struct {
	Target   string
	Presets  []TargetPreset
	Adjusted bool // Changed live, see [Scene.ClearAdjustment]
}

// TargetPreset is a preset of a custom target.
type TargetPreset struct {
	Preset
	Active bool // The target is instructed with this preset's payload
}

// Targets are the targets of a loaded scene that can be adjusted during play, each sorted by name.
type Targets struct {
	Lights []LightTarget
	Music  []MusicTarget
	Custom []CustomTarget
}

// Targets returns what can be adjusted in the scene, with the effective instructions.
func (s *Scene) Targets() (Targets, error) {
	ins, err := s.Instructions()
	if err != nil {
		return Targets{}, err
	}

	var result Targets
	for _, target := range slices.Sorted(maps.Keys(ins.Lights)) {
		_, adjusted := s.State.Overrides.Lights[target]
		result.Lights = append(result.Lights, LightTarget{Target: target, Instruction: ins.Lights[target], Adjusted: adjusted})
	}
	for _, target := range slices.Sorted(maps.Keys(ins.Music)) {
		_, adjusted := s.State.Overrides.Music[target]
		result.Music = append(result.Music, MusicTarget{Target: target, Instruction: ins.Music[target], Adjusted: adjusted})
	}
	for _, target := range slices.Sorted(maps.Keys(s.Config.Presets)) {
		_, adjusted := s.State.Overrides.Custom[target]
		current, instructed := ins.Custom[target]
		presets := make([]TargetPreset, 0, len(s.Config.Presets[target]))
		for _, p := range s.Config.Presets[target] {
			presets = append(presets, TargetPreset{Preset: p, Active: instructed && samePayload(current.Payload, p.Payload)})
		}
		result.Custom = append(result.Custom, CustomTarget{Target: target, Presets: presets, Adjusted: adjusted})
	}

	return result, nil
}

// samePayload compares two JSON payloads by value.
func samePayload(a, b json.RawMessage) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}

	return reflect.DeepEqual(x, y)
}

// ValidatePresets checks every preset has a unique ID and a payload, and belongs to a custom target
// the base instructions or a variant instruct.
func (c *Config) ValidatePresets() error {
	seen := map[string]bool{}
	for _, target := range slices.Sorted(maps.Keys(c.Presets)) {
		if !c.hasCustomTarget(target) {
			return fmt.Errorf("%w: %q has presets but no custom instruction in the scene", ErrInvalidPreset, target)
		}
		for _, p := range c.Presets[target] {
			switch {
			case strings.TrimSpace(p.ID) == "":
				return fmt.Errorf("%w: %q: empty id", ErrInvalidPreset, target)
			case seen[p.ID]:
				return fmt.Errorf("%w: %q: id used twice", ErrInvalidPreset, p.ID)
			case len(p.Payload) == 0:
				return fmt.Errorf("%w: %q: no payload", ErrInvalidPreset, p.ID)
			}
			seen[p.ID] = true
		}
	}

	return nil
}

func (c *Config) hasCustomTarget(target string) bool {
	if _, ok := c.Instructions.Custom[target]; ok {
		return true
	}

	return slices.ContainsFunc(c.Variants, func(v Variant) bool {
		_, ok := v.Instructions.Custom[target]

		return ok
	})
}
