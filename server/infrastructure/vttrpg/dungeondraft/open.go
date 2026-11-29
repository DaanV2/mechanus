package dungeondraft

import (
	"errors"
	"fmt"
)

// Extension is the file extension of a Dungeondraft map, including the dot.
const Extension = ".dungeondraft_map"

// ErrNotSupported is returned for every Dungeondraft map, as they can't be read yet.
var ErrNotSupported = errors.New(
	"dungeondraft maps can't be imported yet, export the map as Universal VTT (.dd2vtt) in Dungeondraft instead")

// Open will read a Dungeondraft map. Until the format is specified it only reports [ErrNotSupported].
func Open(filename string) error {
	return fmt.Errorf("%s: %w", filename, ErrNotSupported)
}
