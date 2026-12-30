package devices

import "github.com/DaanV2/mechanus/server/engine/screens"

// ScreenConnections lists and closes the connections devices and users have open to screens.
type ScreenConnections interface {
	// Connections returns every open connection.
	Connections() []*screens.ConnectionInfo
	// CloseDevice closes the connections a device opened as itself.
	CloseDevice(deviceID, reason string)
}
