package devices

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
)

// TouchMode is what a paired screen device may do with its touch screen.
type TouchMode string

// Touch mode constants.
const (
	TouchNone    TouchMode = "none"    // TouchNone ignores the touch screen.
	TouchView    TouchMode = "view"    // TouchView pans and zooms, the default.
	TouchControl TouchMode = "control" // TouchControl also moves tokens.
)

// ErrInvalidTouch is returned for touch settings that don't make sense.
var ErrInvalidTouch = errors.New("invalid touch setting")

// ErrEmptyDevice is returned for a device entry of a room without any settings.
var ErrEmptyDevice = errors.New("device has no settings")

// TouchMode returns the device's touch setting, [TouchView] when it has none.
func (d *Device) TouchMode() TouchMode {
	if d.Touch == "" {
		return TouchView
	}

	return d.Touch
}

// ValidateTouch checks the touch settings of the device.
func (d *Device) ValidateTouch() error {
	switch d.TouchMode() {
	case TouchControl:
		switch {
		case d.Kind != KindScreen:
			return fmt.Errorf("%w: only screens have touch control", ErrInvalidTouch)
		case (d.TouchUser == "") == (d.TouchRole == ""):
			return fmt.Errorf("%w: touch %q needs either touch_user or touch_role", ErrInvalidTouch, TouchControl)
		case d.TouchRole != "" && d.TouchRole != roles.GM:
			return fmt.Errorf("%w: touch_role can only be %q", ErrInvalidTouch, roles.GM)
		}
	case TouchNone, TouchView:
		if d.TouchUser != "" || d.TouchRole != "" {
			return fmt.Errorf("%w: touch_user and touch_role need touch %q", ErrInvalidTouch, TouchControl)
		}
	default:
		return fmt.Errorf("%w: touch %q, use %q, %q or %q", ErrInvalidTouch, d.Touch, TouchNone, TouchView, TouchControl)
	}

	return nil
}

// CheckLoaded checks what must be right for a room file to be played with: the devices' touch settings.
func (r *Room) CheckLoaded() error {
	for _, id := range slices.Sorted(maps.Keys(r.Devices)) {
		device := r.Devices[id]
		if device == nil {
			return fmt.Errorf("device %q: %w", id, ErrEmptyDevice)
		}
		if err := device.ValidateTouch(); err != nil {
			return fmt.Errorf("device %q: %w", id, err)
		}
	}

	return nil
}
