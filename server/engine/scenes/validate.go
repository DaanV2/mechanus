package scenes

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ErrInvalidConfig is returned for a scene configuration that can't be saved.
var ErrInvalidConfig = errors.New("invalid scene")

// Validate checks a configuration can be played, and returns everything that is wrong with it. It is stricter than
// loading a file, and used before one is written.
func (c *Config) Validate() error {
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%w: "+format, append([]any{ErrInvalidConfig}, args...)...))
	}

	entities := map[string]bool{}
	for i := range c.Entities {
		e := &c.Entities[i]
		if err := e.validate(); err != nil {
			errs = append(errs, fmt.Errorf("%w: %w", ErrInvalidConfig, err))
		} else if entities[e.ID] {
			fail("entity %q: id used twice", e.ID)
		}
		entities[e.ID] = true
	}

	if err := c.ValidateTokens(); err != nil {
		errs = append(errs, fmt.Errorf("%w: %w", ErrInvalidConfig, err))
	}

	c.Instructions.validate("base", fail)
	variants := map[string]bool{}
	for i := range c.Variants {
		v := &c.Variants[i]
		switch {
		case strings.TrimSpace(v.ID) == "":
			fail("variant %d: empty id", i+1)
		case variants[v.ID]:
			fail("variant %q: id used twice", v.ID)
		}
		variants[v.ID] = true
		v.Instructions.validate("variant "+v.ID, fail)
	}
	if c.DefaultVariant != "" && !variants[c.DefaultVariant] {
		fail("default variant %q does not exist", c.DefaultVariant)
	}
	if err := c.ValidatePresets(); err != nil {
		errs = append(errs, fmt.Errorf("%w: %w", ErrInvalidConfig, err))
	}
	eachTarget(c.Presets, func(target string, presets []Preset) {
		for _, p := range presets {
			if len(p.Payload) > 0 && !loadable(p.Payload) {
				fail("preset %q: payload is not valid JSON", p.ID)
			}
		}
	})

	return errors.Join(errs...)
}

func (i Instructions) validate(where string, fail func(string, ...any)) {
	eachTarget(i.Screens, func(target string, s *ScreenInstruction) {
		if strings.TrimSpace(target) == "" {
			fail("%s: screen target without a name", where)
		}
		switch s.View {
		case "", ViewBattleMap, ViewScenery, ViewInfoBoard, ViewCustom, ViewSplash, ViewBlank:
		default:
			fail("%s: screen %q: unknown view %q", where, target, s.View)
		}
		for _, o := range s.Overlays {
			switch o.Kind {
			case OverlayInitiative, OverlayEntities, OverlayCustom:
			default:
				fail("%s: screen %q: unknown overlay %q", where, target, o.Kind)
			}
		}
	})
	eachTarget(i.Lights, func(target string, l *LightInstruction) {
		if strings.TrimSpace(target) == "" {
			fail("%s: light target without a name", where)
		}
		if l.Color != "" && !hexColor.MatchString(l.Color) {
			fail("%s: light %q: color is not a #rrggbb hex code", where, target)
		}
		if !isFraction(l.Brightness) {
			fail("%s: light %q: brightness is not between 0 and 1", where, target)
		}
		if l.Fade < 0 {
			fail("%s: light %q: negative fade", where, target)
		}
	})
	eachTarget(i.Music, func(target string, m *MusicInstruction) {
		if strings.TrimSpace(target) == "" {
			fail("%s: music target without a name", where)
		}
		switch m.Action {
		case MusicPlay, MusicPause, MusicStop:
		default:
			fail("%s: music %q: action is not play, pause or stop", where, target)
		}
		if !isFraction(m.Volume) {
			fail("%s: music %q: volume is not between 0 and 1", where, target)
		}
		if m.CrossFade < 0 {
			fail("%s: music %q: negative cross fade", where, target)
		}
	})
	eachTarget(i.Custom, func(target string, c *CustomInstruction) {
		if strings.TrimSpace(target) == "" {
			fail("%s: custom target without a name", where)
		}
		if !loadable(c.Payload) {
			fail("%s: custom %q: payload is not valid JSON", where, target)
		}
	})
}

// eachTarget calls fn for every target, sorted so the errors are in a stable order.
func eachTarget[T any](m map[string]T, fn func(string, T)) {
	for _, target := range slices.Sorted(maps.Keys(m)) {
		fn(target, m[target])
	}
}

// loadable reports whether a payload is JSON that can be read back: valid, with numbers that fit.
func loadable(payload json.RawMessage) bool {
	var v any

	return json.Unmarshal(payload, &v) == nil
}
