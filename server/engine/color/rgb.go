// Package color holds the colours a light can be told to take, and converts between the ways to write them down.
package color

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math"
)

// ErrInvalid is returned for a colour that is not a #rrggbb hex code.
var ErrInvalid = errors.New("color is not a #rrggbb hex code")

// RGB is a colour in the sRGB colour space.
type RGB struct {
	R, G, B uint8
}

// Parse reads a #rrggbb hex code.
func Parse(code string) (RGB, error) {
	if len(code) != 7 || code[0] != '#' {
		return RGB{}, fmt.Errorf("%w: %q", ErrInvalid, code)
	}
	channels, err := hex.DecodeString(code[1:])
	if err != nil {
		return RGB{}, fmt.Errorf("%w: %q", ErrInvalid, code)
	}

	return RGB{R: channels[0], G: channels[1], B: channels[2]}, nil
}

// xyz returns the CIE 1931 XYZ tristimulus values of the colour.
func (c RGB) xyz() (x, y, z float64) {
	linear := func(channel uint8) float64 {
		s := float64(channel) / math.MaxUint8
		if s <= 0.04045 {
			return s / 12.92
		}

		return math.Pow((s+0.055)/1.055, 2.4)
	}
	r, g, b := linear(c.R), linear(c.G), linear(c.B)

	x = 0.4124*r + 0.3576*g + 0.1805*b
	y = 0.2126*r + 0.7152*g + 0.0722*b
	z = 0.0193*r + 0.1192*g + 0.9505*b

	return x, y, z
}
