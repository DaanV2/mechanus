// Package events holds the event bus: everything services tell others about. Whoever makes something happen gets the
// group of events it raises, and doesn't know who listens.
package events

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
)

var _ lifecycle.ShutdownCleanup = &EventBus{}

// EventBus groups the events by what they are about. Every event is raised by one service, after the change was made.
// A service gets only the group it raises, in its constructor, and doesn't know who listens.
//
// | Event | Raised by | Called | Value |
// | --- | --- | --- | --- |
// | `Campaigns.AfterEdit` | `campaigns.Service` | after a campaign was created, changed or deleted, or its members changed | what was done |
// | `Campaigns.AfterUpdate` | `campaigns.Service` | after a campaign was changed | campaign ID |
// | `Campaigns.AfterDelete` | `campaigns.Service` | after a campaign was deleted | campaign ID |
// | `Campaigns.AfterMembersChange` | `campaigns.Service` | after a player was added to or removed from a campaign | campaign ID |
// | `Characters.AfterEdit` | `characters.Service` | after a character was created, renamed or deleted, or its token changed | what was done |
// | `Characters.AfterTokenChange` | `characters.Service` | after a character's token changed or the character was deleted | character ID |
// | `Journals.AfterEdit` | `journals.Service` | after an entry was created, changed, hidden, unhidden or deleted | what was done |
// | `Journals.AfterChange` | `journals.Service` | after an entry was created, changed, hidden or deleted | campaign ID |
// | `Journals.AfterNotesChange` | `journals.Service` | after a note was written, changed or deleted | campaign ID |
// | `Messages.AfterReceive` | `eventapi.Messages` | after an external client sent a message to the GM | the message |
// | `Scenes.AfterLiveChange` | `SceneService` | after anything of the scene being played changed, before waiting for the devices | `LiveChange`: campaign ID, and whether only the battle map changed |
// | `Scenes.AfterSceneChange` | `SceneService` | after the active scene or variant changed and the devices were instructed | the transition |
// | `Sessions.AfterSwitch` | `SessionHandler` | after another campaign is being played, or none anymore because it was deleted. Not when the server resumes one on startup | the old and new campaign ID |
//
// Every event is a list of hooks (`events.Hooks`): there is no queue, and nothing is kept for later. The hooks run one
// by one in the goroutine of the change, so a slow one holds up the caller. They return no error: whoever reacts logs its
// own failures.
//
// Register while wiring the application, before it serves requests. The lifecycle disposes the bus after the server has
// stopped.
//
//documentit:markdown docs/architecture/server.md "#### Event bus"
type EventBus struct {
	Campaigns  *CampaignEvents
	Characters *CharacterEvents
	Journals   *JournalEvents
	Messages   *MessageEvents
	Scenes     *SceneEvents
	Sessions   *SessionEvents
}

// NewEventBus creates an event bus nobody listens to yet.
func NewEventBus() *EventBus {
	return &EventBus{
		Campaigns:  new(CampaignEvents),
		Characters: new(CharacterEvents),
		Journals:   new(JournalEvents),
		Messages:   new(MessageEvents),
		Scenes:     new(SceneEvents),
		Sessions:   new(SessionEvents),
	}
}

// Dispose forgets everyone that listens. Only call it once events can no longer happen.
func (e *EventBus) Dispose() {
	e.Campaigns.Dispose()
	e.Characters.Dispose()
	e.Journals.Dispose()
	e.Messages.Dispose()
	e.Scenes.Dispose()
	e.Sessions.Dispose()
}

// ShutdownCleanup implements [lifecycle.ShutdownCleanup].
func (e *EventBus) ShutdownCleanup(_ context.Context) error {
	e.Dispose()

	return nil
}
