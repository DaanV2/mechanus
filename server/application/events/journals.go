package events

import "github.com/DaanV2/mechanus/server/infrastructure/events"

// JournalEvents are the events about the journals of campaigns, called with the campaign ID.
type JournalEvents struct {
	// AfterChange is called when an entry was created, changed, hidden or deleted.
	AfterChange events.Hooks[string]
	// AfterNotesChange is called when a note was written, changed or deleted, also a private one. Notes are not shown
	// on devices, so they are not part of AfterChange.
	AfterNotesChange events.Hooks[string]
}

// Dispose forgets everyone that listens.
func (e *JournalEvents) Dispose() {
	e.AfterChange.Dispose()
	e.AfterNotesChange.Dispose()
}
