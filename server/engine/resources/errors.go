package resources

import "errors"

var (
	// ErrInvalidID is returned for scene, room or token IDs that can't name a config file, and for files whose id
	// doesn't match their name.
	ErrInvalidID = errors.New("invalid id")
	// ErrDuplicateID is returned when an ID has more than one config file.
	ErrDuplicateID = errors.New("more than one file for the same id")
)
