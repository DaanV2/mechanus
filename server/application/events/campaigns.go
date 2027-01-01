package events

import "github.com/DaanV2/mechanus/server/infrastructure/events"

// CampaignEvents are the events about the campaigns themselves, called with the campaign ID unless stated otherwise.
type CampaignEvents struct {
	// AfterEdit is called when a campaign was created, changed or deleted, or its members changed.
	AfterEdit events.Hooks[Edit]
	// AfterUpdate is called when the name, description or distance settings of a campaign were saved.
	AfterUpdate events.Hooks[string]
	// AfterDelete is called when a campaign was deleted, also when it isn't being played.
	AfterDelete events.Hooks[string]
	// AfterMembersChange is called when a user was added to or removed from a campaign.
	AfterMembersChange events.Hooks[string]
}

// Dispose forgets everyone that listens.
func (e *CampaignEvents) Dispose() {
	e.AfterEdit.Dispose()
	e.AfterUpdate.Dispose()
	e.AfterDelete.Dispose()
	e.AfterMembersChange.Dispose()
}
