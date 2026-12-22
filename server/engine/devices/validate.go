package devices

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ErrInvalidRoom is returned for a room configuration that can't be saved.
var ErrInvalidRoom = errors.New("invalid room")

// Validate checks the devices and bindings of a room, and returns everything that is wrong with it. It is stricter
// than loading a file, and used before one is written.
func (r *Room) Validate() error {
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%w: "+format, append([]any{ErrInvalidRoom}, args...)...))
	}

	for _, id := range slices.Sorted(maps.Keys(r.Devices)) {
		d := r.Devices[id]
		if d == nil || strings.TrimSpace(id) == "" || strings.TrimSpace(id) != id || d.ID != id {
			fail("device %q: the id is empty or does not match", id)

			continue
		}
		switch d.Kind {
		case KindScreen, KindLight, KindMusic, KindCustom:
		default:
			fail("device %q: unknown kind %q", id, d.Kind)
		}
		if strings.TrimSpace(d.Integration) == "" {
			fail("device %q: no integration", id)
		}
		if err := d.ValidateTouch(); err != nil {
			fail("device %q: %w", id, err)
		}
	}

	for _, target := range slices.Sorted(maps.Keys(r.Bindings)) {
		if strings.TrimSpace(target) == "" {
			fail("binding without a target name")
		}
		seen := map[string]bool{}
		for _, id := range r.Bindings[target] {
			switch {
			case r.Devices[id] == nil:
				fail("target %q: unknown device %q", target, id)
			case seen[id]:
				fail("target %q: device %q bound twice", target, id)
			}
			seen[id] = true
		}
	}

	return errors.Join(errs...)
}
