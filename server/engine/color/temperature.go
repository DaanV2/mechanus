package color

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

// chromaticity returns the CIE 1960 (u, v) coordinates of the colour, false for black which has none.
func (c RGB) chromaticity() (u, v float64, ok bool) {
	x, y, z := c.xyz()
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
