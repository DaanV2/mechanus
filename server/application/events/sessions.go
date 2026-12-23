package events

import "github.com/DaanV2/mechanus/server/infrastructure/events"

// IDSwitch tells that something went from one ID to another. An empty ID is none.
type IDSwitch struct {
	OldID string
	NewID string
}

// SessionEvents are the events about which campaign is being played. They happen after the change was made, without
// waiting for the devices. Changes made at the same time can come in any order.
type SessionEvents struct {
	// AfterDelete is called with the ID of a campaign that was deleted, also when it wasn't being played.
	AfterDelete events.Hooks[string]
	// AfterSwitch is called when another campaign is being played, or none anymore because it was deleted. Not when the
	// server starts and resumes the campaign it was playing.
	AfterSwitch events.Hooks[IDSwitch]
}

// Dispose forgets everyone that listens.
func (e *SessionEvents) Dispose() {
	e.AfterDelete.Dispose()
	e.AfterSwitch.Dispose()
}
