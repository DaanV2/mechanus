package lights

import "math"

// The whites a colour is turned into, in kelvin: from candle light to daylight.
const (
	MinTemperature = 2000
	MaxTemperature = 6500

	temperatureStep = 50
)

// Temperature returns the white that looks most like the colour, false for black which has no hue at all.
func (c RGB) Temperature() (int, bool) {
	u, v, ok := c.chromaticity()
	if !ok {
		return 0, false
	}

	best, distance := 0, math.Inf(1)
	for kelvin := MinTemperature; kelvin <= MaxTemperature; kelvin += temperatureStep {
		pu, pv := planckian(float64(kelvin))
		if d := math.Hypot(u-pu, v-pv); d < distance {
			best, distance = kelvin, d
		}
	}

	return best, true
}

// chromaticity returns the CIE 1960 (u, v) coordinates of the colour.
func (c RGB) chromaticity() (u, v float64, ok bool) {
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
	sum := x + 15*y + 3*z
	if sum == 0 {
		return 0, 0, false
	}

	return 4 * x / sum, 6 * y / sum, true
}

// planckian returns the (u, v) coordinates of a black body at a temperature, after Krystek (1985).
func planckian(t float64) (u, v float64) {
	u = (0.860117757 + 1.54118254e-4*t + 1.28641212e-7*t*t) / (1 + 8.42420235e-4*t + 7.08145163e-7*t*t)
	v = (0.317398726 + 4.22806245e-5*t + 4.20481691e-8*t*t) / (1 - 2.89741816e-5*t + 1.61456053e-7*t*t)

	return u, v
}
