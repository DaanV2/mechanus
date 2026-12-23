// Package events holds the event bus: everything services tell others about. Whoever makes something happen gets the
// group of events it raises, and doesn't know who listens.
package events

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
)

var _ lifecycle.ShutdownCleanup = &EventBus{}

// EventBus groups the events by what they are about. Every event is raised by one service, after the change was made.
// Register while wiring the application, before it serves requests.
type EventBus struct {
	Campaigns  *CampaignEvents
	Characters *CharacterEvents
	Journals   *JournalEvents
	Scenes     *SceneEvents
	Sessions   *SessionEvents
}

// NewEventBus creates an event bus nobody listens to yet.
func NewEventBus() *EventBus {
	return &EventBus{
		Campaigns:  new(CampaignEvents),
		Characters: new(CharacterEvents),
		Journals:   new(JournalEvents),
		Scenes:     new(SceneEvents),
		Sessions:   new(SessionEvents),
	}
}

// Dispose forgets everyone that listens. Only call it once events can no longer happen.
func (e *EventBus) Dispose() {
	e.Campaigns.Dispose()
	e.Characters.Dispose()
	e.Journals.Dispose()
	e.Scenes.Dispose()
	e.Sessions.Dispose()
}

// ShutdownCleanup implements [lifecycle.ShutdownCleanup].
func (e *EventBus) ShutdownCleanup(_ context.Context) error {
	e.Dispose()

	return nil
}
