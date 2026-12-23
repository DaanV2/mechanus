// Package events holds the event bus: the hooks of events that don't belong to a single service. Whoever makes something
// happen and whoever reacts to it get the same bus, and don't need to know each other.
package events

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
)

var _ lifecycle.ShutdownCleanup = &EventBus{}

// EventBus groups the events by what they are about. Register while wiring the application, before it serves requests.
type EventBus struct {
	Sessions *SessionEvents
}

// NewEventBus creates an event bus nobody listens to yet.
func NewEventBus() *EventBus {
	return &EventBus{
		Sessions: new(SessionEvents),
	}
}

// Dispose forgets everyone that listens. Only call it once events can no longer happen.
func (e *EventBus) Dispose() {
	e.Sessions.Dispose()
}

// ShutdownCleanup implements [lifecycle.ShutdownCleanup].
func (e *EventBus) ShutdownCleanup(_ context.Context) error {
	e.Dispose()

	return nil
}
