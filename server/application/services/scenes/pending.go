package scenes

import (
	"context"
	"errors"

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
	change   Change
	delivery *Delivery   // Nil when no device has to be told
	event    *sceneEvent // Nil when the scene and variant stayed the same
}

// update mutates the active scene and waits for the devices that have to follow.
func (s *SceneService) update(ctx context.Context, mutate func(*scenes.Scene) error) (Change, error) {
	return s.tell(func() (*pending, error) { return s.change(ctx, mutate) })
}

// tell makes a change while holding the lock, and then waits for the devices without it. An error means that
// nothing was changed.
func (s *SceneService) tell(change func() (*pending, error)) (Change, error) {
	p, err := s.locked(change)
	if err != nil {
		return Change{}, err
	}

	return s.await(p), nil
}

func (s *SceneService) locked(change func() (*pending, error)) (*pending, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	return change()
}

// await waits for the devices of a change, and returns it with the errors of those that failed. The caller doesn't
// hold the lock.
func (s *SceneService) await(p *pending) Change {
	if p.delivery != nil {
		p.change.DeviceErrors = p.delivery.Wait()
	}
	if p.event != nil {
		s.events.ready(p.event)
	}

	return p.change
}
