package events

import "github.com/DaanV2/mechanus/server/infrastructure/events"

// CharacterEvents are the events about characters, called with the character ID.
type CharacterEvents struct {
	// AfterTokenChange is called when the token of a character changed, or the character was deleted.
	AfterTokenChange events.Hooks[string]
	// AfterValuesChange is called when the bars or conditions of a character were changed.
	AfterValuesChange events.Hooks[string]
}

// Dispose forgets everyone that listens.
func (e *CharacterEvents) Dispose() {
	e.AfterTokenChange.Dispose()
	e.AfterValuesChange.Dispose()
}
