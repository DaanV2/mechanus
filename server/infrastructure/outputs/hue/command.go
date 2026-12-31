package hue

import (
	"math"
	"slices"
	"time"

	"github.com/DaanV2/mechanus/server/engine/lights"
	"github.com/openhue/openhue-go"
)

// The range of whites the bridge accepts, in mirek, for when a light does not give its own.
const (
	defaultMirekMin = 153
	defaultMirekMax = 500

	// transitionStep is the precision of a transition.
	transitionStep = 100 * time.Millisecond
)

// lightCommand is what to send to one light to carry out an action.
func lightCommand(m *member, action *lights.Action) openhue.LightPut {
	body := openhue.LightPut{On: &openhue.On{On: action.On}}
	if ms, ok := duration(action.Fade); ok {
		body.Dynamics = &openhue.LightDynamics{Duration: &ms}
	}
	if !action.On {
		return body
	}

	if action.Brightness != nil && m.light.Has(lights.CapabilityBrightness) {
		body.Dimming = dimming(*action.Brightness)
	}
	color, temperature := white(&m.light, action, m.mirekMin, m.mirekMax)

	// Stopping an effect on a light that runs none can trip up the bridge, so only tell about effects when there is one
	starts := slices.Contains(m.light.Effects, action.Effect)
	if !m.light.Has(lights.CapabilityEffects) || (!starts && !m.effects) {
		body.Color, body.ColorTemperature = color, temperature

		return body
	}

	effect := openhue.NoEffect
	if starts {
		effect = openhue.SupportedEffects(action.Effect)
	}
	if !m.effectsV2 {
		body.Effects = &openhue.Effects{Effect: &effect}
		body.Color, body.ColorTemperature = color, temperature

		return body
	}

	v2 := &openhue.EffectsV2{}
	v2.Action = newEffectAction(effect)
	// A colour next to a running effect is ignored, it has to be a parameter of the effect
	switch {
	case effect == openhue.NoEffect:
		body.Color, body.ColorTemperature = color, temperature
	case color != nil:
		v2.Action.Parameters = &openhue.EffectsV2Parameters{Color: color}
	case temperature != nil:
		params := &openhue.EffectsV2Parameters{}
		setMirek(params, temperature.Mirek)
		v2.Action.Parameters = params
	}
	body.EffectsV2 = v2

	return body
}

// groupCommand is what to send to the grouped light of a room or zone to carry out an action.
func groupCommand(group *lights.Light, action *lights.Action) openhue.GroupedLightPut {
	body := openhue.GroupedLightPut{On: &openhue.On{On: action.On}}
	if ms, ok := duration(action.Fade); ok {
		body.Dynamics = &openhue.Dynamics{Duration: &ms}
	}
	if !action.On {
		return body
	}

	if action.Brightness != nil && group.Has(lights.CapabilityBrightness) {
		body.Dimming = dimming(*action.Brightness)
	}
	body.Color, body.ColorTemperature = white(group, action, defaultMirekMin, defaultMirekMax)

	return body
}

// white returns the colour or the colour temperature to send, depending on what the light can do.
func white(light *lights.Light, action *lights.Action, mirekMin, mirekMax int) (*openhue.Color, *openhue.ColorTemperature) {
	if action.Color != nil && light.Has(lights.CapabilityColor) {
		if xy, ok := toXY(*action.Color); ok {
			return &openhue.Color{Xy: xy}, nil
		}

		return nil, nil
	}
	if !light.Has(lights.CapabilityColorTemperature) {
		return nil, nil
	}

	var kelvin int
	switch {
	case action.Temperature != nil:
		kelvin = *action.Temperature
	case action.Color != nil: // A white light in an entertainment area that also has colour lights
		k, ok := action.Color.Temperature()
		if !ok {
			return nil, nil
		}
		kelvin = k
	default:
		return nil, nil
	}
	mirek := min(max(int(math.Round(1e6/float64(kelvin))), mirekMin), mirekMax)

	return nil, &openhue.ColorTemperature{Mirek: &mirek}
}

// duration is the transition time in milliseconds, false for none.
func duration(fade time.Duration) (int, bool) {
	if fade <= 0 {
		return 0, false
	}

	return int(fade.Round(transitionStep).Milliseconds()), true
}

// dimming converts a brightness of 0.0 to 1.0 to the percentage of the bridge.
func dimming(brightness float64) *openhue.Dimming {
	return &openhue.Dimming{Brightness: openhue.Brightness(brightness * 100)}
}

// toXY converts an sRGB colour to CIE 1931 xy, false for black which has none. The bridge brings it within the gamut
// of the light.
func toXY(c lights.RGB) (openhue.GamutPosition, bool) {
	linear := func(channel uint8) float64 {
		s := float64(channel) / math.MaxUint8
		if s <= 0.04045 {
			return s / 12.92
		}

		return math.Pow((s+0.055)/1.055, 2.4)
	}
	r, g, b := linear(c.R), linear(c.G), linear(c.B)

	x := 0.4124*r + 0.3576*g + 0.1805*b
	y := 0.2126*r + 0.7152*g + 0.0722*b
	z := 0.0193*r + 0.1192*g + 0.9505*b
	sum := x + y + z
	if sum == 0 {
		return openhue.GamutPosition{}, false
	}

	return openhue.GamutPosition{X: float32(x / sum), Y: float32(y / sum)}, true
}

// newEffectAction starts an effect, or stops the running one.
func newEffectAction(effect openhue.SupportedEffects) *struct {
	Effect     *openhue.SupportedEffects    `json:"effect,omitempty"`
	Parameters *openhue.EffectsV2Parameters `json:"parameters,omitempty"`
} {
	return &struct {
		Effect     *openhue.SupportedEffects    `json:"effect,omitempty"`
		Parameters *openhue.EffectsV2Parameters `json:"parameters,omitempty"`
	}{Effect: &effect}
}

// setMirek sets the white of an effect.
func setMirek(params *openhue.EffectsV2Parameters, mirek *openhue.Mirek) {
	params.ColorTemperature = &struct {
		Mirek      *openhue.Mirek `json:"mirek,omitempty"`
		MirekValid *bool          `json:"mirek_valid,omitempty"`
	}{Mirek: mirek}
}

// stopEffectCommand stops the effect running on a light, and changes nothing else.
func stopEffectCommand(m *member) openhue.LightPut {
	effect := openhue.NoEffect
	if m.effectsV2 {
		return openhue.LightPut{EffectsV2: &openhue.EffectsV2{Action: newEffectAction(effect)}}
	}

	return openhue.LightPut{Effects: &openhue.Effects{Effect: &effect}}
}
