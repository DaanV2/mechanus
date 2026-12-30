package lights

import (
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// ErrInvalidColor is returned for a colour that is not a #rrggbb hex code.
var ErrInvalidColor = errors.New("color is not a #rrggbb hex code")

// RGB is a colour in the sRGB colour space.
type RGB struct {
	R, G, B uint8
}

// ParseColor reads a #rrggbb hex code.
func ParseColor(code string) (RGB, error) {
	if len(code) != 7 || code[0] != '#' {
		return RGB{}, fmt.Errorf("%w: %q", ErrInvalidColor, code)
	}
	channels, err := hex.DecodeString(code[1:])
	if err != nil {
		return RGB{}, fmt.Errorf("%w: %q", ErrInvalidColor, code)
	}

	return RGB{R: channels[0], G: channels[1], B: channels[2]}, nil
}

// Action is the state a light is told to take. A nil field is left as the light has it.
type Action struct {
	On         bool
	Brightness *float64 // Above 0.0, up to 1.0
	Color      *RGB
	// Temperature is a white in kelvin, between [MinTemperature] and [MaxTemperature]. Never set together with Color.
	Temperature *int
	// Effect is one of [Light.Effects]. Empty means no effect: a running one has to be stopped.
	Effect string
	Fade   time.Duration // Time to take to get there, 0 for at once
}

// Fit returns the action that carries out an instruction on a light, as far as the light can, and the capabilities it
// lacks to do the rest. An instruction that is off, or has no brightness, turns the light off.
func Fit(ins *scenes.LightInstruction, light *Light) (action Action, missing []Capability, err error) {
	need := func(c Capability) bool {
		if light.Has(c) {
			return true
		}
		missing = append(missing, c)

		return false
	}

	if ins.Fade > 0 && need(CapabilityFade) {
		action.Fade = ins.Fade
	}
	// Written this way so that NaN turns the light off as well
	if !ins.On || !(ins.Brightness > 0) {
		return action, missing, nil
	}
	action.On = true

	brightness := min(ins.Brightness, 1)
	if light.Has(CapabilityBrightness) {
		action.Brightness = &brightness
	} else if brightness < 1 {
		missing = append(missing, CapabilityBrightness)
	}

	if ins.Color != "" {
		color, err := ParseColor(ins.Color)
		if err != nil {
			return Action{}, nil, err
		}
		switch {
		case light.Has(CapabilityColor):
			action.Color = &color
		case light.Has(CapabilityColorTemperature):
			if kelvin, ok := color.Temperature(); ok {
				action.Temperature = &kelvin
			}
		default:
			missing = append(missing, CapabilityColor)
		}
	}

	if ins.Effect != "" {
		if light.Has(CapabilityEffects) && slices.Contains(light.Effects, ins.Effect) {
			action.Effect = ins.Effect
		} else {
			missing = append(missing, CapabilityEffects)
		}
	}

	return action, missing, nil
}
