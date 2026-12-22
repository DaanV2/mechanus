package devices

import "github.com/DaanV2/mechanus/server/engine/authentication/roles"

const maxIDLength = 128

// ValidID reports whether a client supplied device ID or target name is usable: it ends up in URLs and file names,
// so only short IDs of letters, digits, `-` and `_` are accepted.
func ValidID(id string) bool {
	if id == "" || len(id) > maxIDLength {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}

	return true
}

// Device is a physical (or virtual) output in the room: a TV, a light, a speaker, an MQTT topic.
type Device struct {
	ID          string            `json:"id"`               // Unique identifier for the device
	Name        string            `json:"name"`             // Human readable name, e.g. "Table TV"
	Kind        Kind              `json:"kind"`             // What kind of instructions the device accepts
	Integration string            `json:"integration"`      // Driver used to reach the device, e.g. [IntegrationHue]
	Config      map[string]string `json:"config,omitempty"` // Integration specific settings (address, entity id, topic, ...)
	// PlayerAccess lets users without the gm role open the screen of this device
	PlayerAccess bool `json:"player_access,omitempty"`
	// Touch is what the touch screen of a paired screen device may do, empty for [TouchView]
	Touch TouchMode `json:"touch,omitempty"`
	// TouchUser is the account whose tokens can be moved by touch in [TouchControl]
	TouchUser string `json:"touch_user,omitempty"`
	// TouchRole is "gm" to move every token by touch in [TouchControl], instead of a TouchUser
	TouchRole roles.Role `json:"touch_role,omitempty"`
}
