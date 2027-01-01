package events

import (
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/events"
)

// ExternalMessage is a message an external client sent to the GM over the event API.
type ExternalMessage struct {
	ID string
	// Sender is the name of the API token.
	Sender string
	// CampaignID is the campaign that was being played, empty when none was.
	CampaignID string
	Text       string
	SentAt     time.Time
}

// MessageEvents are the events about messages of external clients.
type MessageEvents struct {
	// AfterReceive is called when a message was received and can be read.
	AfterReceive events.Hooks[ExternalMessage]
}

// Dispose forgets everyone that listens.
func (e *MessageEvents) Dispose() {
	e.AfterReceive.Dispose()
}
