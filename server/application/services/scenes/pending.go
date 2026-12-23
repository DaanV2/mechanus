package scenes

import (
	"context"
	"errors"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/events"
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
	battleMapOnly bool                // See [LiveChange.BattleMapOnly]
	delivery      *Delivery           // Nil when no device has to be told
	switched      *appevents.IDSwitch // Nil when the campaign stayed the same
	event         *sceneEvent         // Nil when the scene and variant stayed the same
}

// LiveChange tells that something about the scene being played changed.
type LiveChange struct {
	// CampaignID is the campaign being played after the change, empty when none is anymore.
	CampaignID string
	// BattleMapOnly is whether only something on the battle maps moved: a token, a camera or fog.
	BattleMapOnly bool
}

// OnLiveChange registers a function called after something about the scene being played changed, also when no device
// had to be told: it says whatever [Change.SceneChanged] says, except on shutdown. It is called before the devices
// are done and holds up the change, so it can't take long. Changes made at the same time can come in any order, read
// the scene for how it is now. Register while wiring the application, before it serves requests.
func (s *SceneService) OnLiveChange(f events.Hookfn[LiveChange]) events.Subscription {
	return s.onLiveChange.Register(f)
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

// await tells that the scene changed, waits for the devices of the change, and returns it with the errors of those
// that failed. The caller doesn't hold the lock.
func (s *SceneService) await(ctx context.Context, p *pending) Change {
	// The change happened, also when whoever made it went away
	hookCtx := context.WithoutCancel(ctx)
	if p.switched != nil {
		s.sessions.switched(hookCtx, *p.switched)
	}
	if p.change.SceneChanged {
		s.onLiveChange.Call(hookCtx, LiveChange{CampaignID: p.campaignID, BattleMapOnly: p.battleMapOnly})
	}
	if p.delivery != nil {
		p.change.DeviceErrors = p.delivery.Wait()
	}
	if p.event != nil {
		s.events.ready(p.event)
	}

	return p.change
}
