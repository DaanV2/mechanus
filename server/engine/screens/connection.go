package screens

import (
	"slices"
	"time"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
)

// ConnectionInfo contains authentication and identification information for a connection.
type ConnectionInfo struct {
	Token    string
	ID       string
	Name     string // Name of the user, shown with their pings and rulers
	Roles    []string
	Type     devices.DeviceType
	DeviceID string               // Stable device ID reported by the client (X-Device-ID), empty when not given
	Hardware devices.HardwareType // Hardware reported by the client (X-Device-Type), metadata only
	// When the credential of the connection expires, zero if it doesn't.
	ExpiresAt time.Time
}

// IsGM reports whether the connection is a user with at least the gm role.
func (info *ConnectionInfo) IsGM() bool {
	return info.Type == devices.DeviceTypeUser && slices.ContainsFunc(info.Roles, func(r string) bool {
		return roles.Role(r).Inherits(roles.GM)
	})
}

// CanAccess reports whether the connection may open the screen with the given ID. Screens belong to the room:
// GMs and admins may open every screen, other users only the ones openToPlayers, a device only its own screen,
// whose ID is its device ID.
func (info *ConnectionInfo) CanAccess(screenID string, openToPlayers bool) bool {
	switch info.Type {
	case devices.DeviceTypeUser:
		return openToPlayers || info.IsGM()
	case devices.DeviceTypeDevice:
		return info.DeviceID != "" && info.DeviceID == screenID
	case devices.DeviceTypeUnknown:
	}

	return false
}
