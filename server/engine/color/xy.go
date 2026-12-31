package color

// XY is the chromaticity of a colour in the CIE 1931 colour space: its hue and saturation, without its brightness.
type XY struct {
	X, Y float64
}

// XY returns the chromaticity of the colour, false for black which has none.
func (c RGB) XY() (XY, bool) {
	x, y, z := c.xyz()
	sum := x + y + z
	if sum == 0 {
		return XY{}, false
	}

	return XY{X: x / sum, Y: y / sum}, true
}
