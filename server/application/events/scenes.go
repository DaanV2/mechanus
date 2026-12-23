package events

import (
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/events"
)

// LiveChange tells that something about the scene being played changed.
type LiveChange struct {
	// CampaignID is the campaign being played after the change, empty when none is anymore.
	CampaignID string
	// BattleMapOnly is whether only something on the battle maps moved: a token, a camera or fog.
	BattleMapOnly bool
}

// SceneEvents are the events about the scene being played.
type SceneEvents struct {
	// AfterLiveChange is called when something about the scene being played changed, also when no device had to be told,
	// except on shutdown. It is called before the devices are done and holds up the change, so it can't take long.
	// Changes made at the same time can come in any order, read the scene for how it is now.
	AfterLiveChange events.Hooks[LiveChange]
	// AfterSceneChange is called with the transition when the active scene or variant changed and the devices were
	// instructed, in the order of the changes. Whoever listens must not change the scene.
	AfterSceneChange events.Hooks[*scenes.Transition]
}

// Dispose forgets everyone that listens.
func (e *SceneEvents) Dispose() {
	e.AfterLiveChange.Dispose()
	e.AfterSceneChange.Dispose()
}
