package events

import "github.com/DaanV2/mechanus/server/infrastructure/events"

// CharacterEvents are the events about characters, called with the character ID unless stated otherwise.
type CharacterEvents struct {
	// AfterEdit is called when a character was created, renamed or deleted, or its token changed.
	AfterEdit events.Hooks[Edit]
	// AfterTokenChange is called when the token of a character changed, or the character was deleted.
	AfterTokenChange events.Hooks[string]
}

// Dispose forgets everyone that listens.
func (e *CharacterEvents) Dispose() {
	e.AfterEdit.Dispose()
	e.AfterTokenChange.Dispose()
}
