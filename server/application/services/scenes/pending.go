package scenes

import (
	"context"
	"errors"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// Change is what came of a change that was made. When nothing was changed there is an error instead.
type Change struct {
	// Transition is what changed about the instructions of the scene. Nil without a scene to instruct devices for,
	// and for what goes to the battle maps directly: moved tokens, cameras, fog, pings and rulers.
	Transition *scenes.Transition
	// SceneChanged is whether something about the scene being played changed, also when no device had to be told. Setting
	// what was set already counts as a change.
	SceneChanged bool
	// DeviceErrors holds the error of every device that could not be told. The change was made regardless.
	DeviceErrors []error
}

// DeviceError joins the errors of the devices that could not be told, nil when there are none.
func (c Change) DeviceError() error {
	return errors.Join(c.DeviceErrors...)
}

// pending is a change that was made, and that the devices are being told about. It is made while holding the lock,
// and has to be handed to [SceneService.await] after releasing it.
type pending struct {
	change        Change
	campaignID    string              // The campaign being played after the change, filled in by [SceneService.locked]
	battleMapOnly bool                // See [appevents.LiveChange.BattleMapOnly]
	delivery      *Delivery           // Nil when no device has to be told
	switched      *appevents.IDSwitch // Nil when the campaign stayed the same
	event         *sceneEvent         // Nil when the scene and variant stayed the same
}

// update mutates the active scene and waits for the devices that have to follow.
func (s *SceneService) update(ctx context.Context, mutate func(*scenes.Scene) error) (Change, error) {
	return s.tell(ctx, func() (*pending, error) { return s.change(ctx, mutate) })
}

// tell makes a change while holding the lock, and then waits for the devices without it. An error means that
// nothing was changed.
func (s *SceneService) tell(ctx context.Context, change func() (*pending, error)) (Change, error) {
	p, err := s.locked(change)
	if err != nil {
		return Change{}, err
	}

	return s.await(ctx, p), nil
}

func (s *SceneService) locked(change func() (*pending, error)) (*pending, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	p, err := change()
	if p != nil {
		p.campaignID = s.sessions.CurrentCampaign()
	}

	return p, err
}

// await tells that the scene changed, waits for the devices of the change, and returns it with the errors of those that
// failed. The caller doesn't hold the lock.
//
//	GM or player ──► SceneService
//	                   │
//	                   │ with the lock: validate, save, change the scene
//	                   ├──► Dispatcher: queue the work per device ──► devices
//	                   │
//	                   │ without the lock
//	                   ├──► Sessions.AfterSwitch         when another campaign is being played
//	                   ├──► Scenes.AfterLiveChange ────► pages, and the [Autosaver]
//	                   │
//	                   │ wait for the devices of this change
//	                   ├──► Scenes.AfterSceneChange ───► MQTT broker, when the scene or variant changed
//	                   ▼
//	                 Change: the transition and the errors of devices
//
//documentit:markdown docs/architecture/scene-service.md "#### From a change to the devices, pages and brokers"
func (s *SceneService) await(ctx context.Context, p *pending) Change {
	// The change happened, also when whoever made it went away
	hookCtx := context.WithoutCancel(ctx)
	if p.switched != nil {
		s.sessions.switched(hookCtx, *p.switched)
	}
	if p.change.SceneChanged {
		s.events.AfterLiveChange.Call(hookCtx, appevents.LiveChange{CampaignID: p.campaignID, BattleMapOnly: p.battleMapOnly})
	}
	if p.delivery != nil {
		p.change.DeviceErrors = p.delivery.Wait()
	}
	if p.event != nil {
		s.transitions.ready(p.event)
	}

	return p.change
}
