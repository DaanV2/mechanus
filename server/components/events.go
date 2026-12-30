package components

import (
	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/updates"
)

// ConnectEvents lets the services listen to the event bus. Output drivers that listen are registered in
// `createDispatcher`.
//
//	Campaigns    AfterMembersChange ──┐
//	             AfterDelete        ──┤
//	Journals     AfterChange        ──┼──► updates.Service ──► pages WebSocket: what to read again
//	             AfterNotesChange   ──┤
//	Scenes       AfterLiveChange    ──┘
//
//	Scenes       AfterLiveChange    ─────► Autosaver ──► database: the state of the active scene
//
//	Campaigns    AfterUpdate        ──┐
//	             AfterDelete        ──┤
//	Journals     AfterChange        ──┼──► SceneService ──► Dispatcher ──► devices: screens, lights, ...
//	Characters   AfterTokenChange   ──┘
//
//	Scenes       AfterSceneChange   ─────► MQTT driver ──► broker: the scene event
//
//	Sessions     AfterSwitch        ─────► nobody: a switch raises AfterLiveChange as well
//
// The result must not depend on the order of registration. The pages come before the devices, so they don't wait for
// those.
//
// The screens don't get their state over the bus. Their WebSocket is an output device, which needs its instructions in
// order and returns errors.
//
//documentit:markdown docs/architecture/server.md "#### Who listens to which event"
func ConnectEvents(bus *appevents.EventBus, updateService *updates.Service, sceneService *appscenes.SceneService, autosaver *appscenes.Autosaver) {
	// The open pages follow the scene and the journals, over their WebSocket. Before the devices below: a change waits
	// for those, and the pages shouldn't
	bus.Scenes.AfterLiveChange.Register(updateService.SceneChanged)
	bus.Journals.AfterChange.Register(updateService.JournalChanged)
	bus.Journals.AfterNotesChange.Register(updateService.JournalChanged)
	bus.Campaigns.AfterMembersChange.Register(updateService.JournalReadersChanged)
	bus.Campaigns.AfterDelete.Register(updateService.JournalReadersChanged)

	// Only schedules the save, so it holds up nothing
	bus.Scenes.AfterLiveChange.Register(autosaver.SceneChanged)

	// The devices follow what the scene shows of the campaign
	bus.Campaigns.AfterDelete.Register(sceneService.CampaignDeleted)
	bus.Campaigns.AfterUpdate.Register(sceneService.Refresh)
	bus.Journals.AfterChange.Register(sceneService.Refresh)
	bus.Characters.AfterTokenChange.Register(sceneService.CharacterTokenChanged)
}
