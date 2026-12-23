package components

import (
	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/updates"
)

// ConnectEvents lets the services listen to the event bus. Output drivers that listen are connected by createDispatcher.
func ConnectEvents(bus *appevents.EventBus, updateService *updates.Service, sceneService *appscenes.SceneService) {
	// The open pages follow the scene and the journals, over their WebSocket. Before the devices below: a change waits
	// for those, and the pages shouldn't
	bus.Scenes.AfterLiveChange.Register(updateService.SceneChanged)
	bus.Journals.AfterChange.Register(updateService.JournalChanged)
	bus.Journals.AfterNotesChange.Register(updateService.JournalChanged)
	bus.Campaigns.AfterMembersChange.Register(updateService.JournalReadersChanged)
	bus.Campaigns.AfterDelete.Register(updateService.JournalReadersChanged)

	// The devices follow what the scene shows of the campaign
	bus.Campaigns.AfterDelete.Register(sceneService.CampaignDeleted)
	bus.Campaigns.AfterUpdate.Register(sceneService.Refresh)
	bus.Journals.AfterChange.Register(sceneService.Refresh)
	bus.Characters.AfterTokenChange.Register(sceneService.CharacterTokenChanged)
}
