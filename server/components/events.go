package components

import (
	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/audit"
	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/updates"
)

// ConnectEvents lets the services listen to the event bus. Output drivers that listen are registered in
// `createDispatcher`.
//
//	Campaigns    AfterMembersChange ──┐
//	             AfterDelete        ──┤
//	             AfterUpdate        ──┤
//	Characters   AfterValuesChange  ──┤
//	Journals     AfterChange        ──┼──► updates.Service ──► pages WebSocket: what to read again
//	             AfterNotesChange   ──┤
//	Scenes       AfterLiveChange    ──┘
//
//	Scenes       AfterLiveChange    ─────► Autosaver ──► database: the state of the active scene
//
//	Campaigns    AfterUpdate        ──┐
//	             AfterDelete        ──┤
//	Journals     AfterChange        ──┼──► SceneService ──► Dispatcher ──► devices: screens, lights, ...
//	Characters   AfterTokenChange   ──┤
//	             AfterValuesChange  ──┘
//
//	Scenes       AfterSceneChange   ─────► MQTT driver ──► broker: the scene event
//
//	Sessions     AfterSwitch        ─────► no pages or devices: a switch raises AfterLiveChange as well
//
//	Messages     AfterReceive       ─────► updates.Service
//
//	AfterEdit of campaigns,
//	characters, journals        ──┐
//	Scenes       AfterSceneChange ──┼──► audit.Log ──► files: the audit log of the campaign
//	Sessions     AfterSwitch    ──┤
//	Messages     AfterReceive   ──┘
//
//	every event but AfterEdit       ─────► eventapi.Hub ──► clients of the event API
//
// The result must not depend on the order of registration. The pages come before the devices, so they don't wait for
// those.
//
// The screens don't get their state over the bus. Their WebSocket is an output device, which needs its instructions in
// order and returns errors.
//
//documentit:markdown docs/architecture/server.md "#### Who listens to which event"
func ConnectEvents(bus *appevents.EventBus, updateService *updates.Service, sceneService *appscenes.SceneService, autosaver *appscenes.Autosaver, hub *eventapi.Hub, auditLog *audit.Log) {
	// Recorded first: it only writes a line, and the devices below can take a while
	bus.Campaigns.AfterEdit.Register(auditLog.CampaignEdited)
	bus.Characters.AfterEdit.Register(auditLog.CharacterEdited)
	bus.Journals.AfterEdit.Register(auditLog.EntryEdited)
	bus.Scenes.AfterSceneChange.Register(auditLog.SceneChanged)
	bus.Sessions.AfterSwitch.Register(auditLog.CampaignSwitched)
	bus.Messages.AfterReceive.Register(auditLog.MessageReceived)

	// The event API is sent everything but the details of edits. It only queues, so it holds up nothing
	bus.Scenes.AfterSceneChange.Register(hub.SceneChanged)
	bus.Scenes.AfterLiveChange.Register(hub.SceneLiveChanged)
	bus.Campaigns.AfterUpdate.Register(hub.CampaignUpdated)
	bus.Campaigns.AfterDelete.Register(hub.CampaignDeleted)
	bus.Campaigns.AfterMembersChange.Register(hub.CampaignMembersChanged)
	bus.Characters.AfterTokenChange.Register(hub.CharacterTokenChanged)
	bus.Journals.AfterChange.Register(hub.JournalChanged)
	bus.Journals.AfterNotesChange.Register(hub.JournalNotesChanged)
	bus.Sessions.AfterSwitch.Register(hub.SessionSwitched)
	bus.Messages.AfterReceive.Register(hub.MessageReceived)
	bus.Messages.AfterReceive.Register(updateService.MessageReceived)

	// The open pages follow the scene and the journals, over their WebSocket. Before the devices below: a change waits
	// for those, and the pages shouldn't
	bus.Scenes.AfterLiveChange.Register(updateService.SceneChanged)
	bus.Journals.AfterChange.Register(updateService.JournalChanged)
	bus.Journals.AfterNotesChange.Register(updateService.JournalChanged)
	bus.Campaigns.AfterMembersChange.Register(updateService.JournalReadersChanged)
	bus.Campaigns.AfterDelete.Register(updateService.JournalReadersChanged)
	bus.Campaigns.AfterUpdate.Register(updateService.CampaignUpdated)
	bus.Characters.AfterValuesChange.Register(updateService.CharacterValuesChanged)

	// Only schedules the save, so it holds up nothing
	bus.Scenes.AfterLiveChange.Register(autosaver.SceneChanged)

	// The devices follow what the scene shows of the campaign
	bus.Campaigns.AfterDelete.Register(sceneService.CampaignDeleted)
	bus.Campaigns.AfterUpdate.Register(sceneService.Refresh)
	bus.Journals.AfterChange.Register(sceneService.Refresh)
	bus.Characters.AfterTokenChange.Register(sceneService.CharacterTokenChanged)
	bus.Characters.AfterValuesChange.Register(sceneService.CharacterValuesChanged)
}
