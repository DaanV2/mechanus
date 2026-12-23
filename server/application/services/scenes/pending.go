package scenes

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// pending is a change that was made, and that the devices are being told about. It is made while holding the lock,
// and has to be handed to [SceneService.await] after releasing it.
type pending struct {
	delivery   *Delivery
	transition *scenes.Transition // Nil for a live change
	event      *sceneEvent        // Nil when the scene and variant stayed the same
}

// update mutates the active scene and waits for the devices that have to follow.
func (s *SceneService) update(ctx context.Context, mutate func(*scenes.Scene) error) (*scenes.Transition, error) {
	return s.tell(func() (*pending, error) { return s.change(ctx, mutate) })
}

// tell makes a change while holding the lock, and then waits for the devices without it. An error with a transition
// means the change was made but some devices could not be instructed.
func (s *SceneService) tell(change func() (*pending, error)) (*scenes.Transition, error) {
	p, err := s.locked(change)
	if p == nil || err != nil {
		return nil, err
	}

	return p.transition, s.await(p)
}

// tellLive is [SceneService.tell] for live battle map changes: an error wrapping [ErrDeviceUpdate] means the change
// was made but some devices could not be told.
func (s *SceneService) tellLive(change func() (*pending, error)) error {
	p, err := s.locked(change)
	if p == nil || err != nil {
		return err
	}

	return deviceUpdateError(s.await(p))
}

func (s *SceneService) locked(change func() (*pending, error)) (*pending, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	return change()
}

// await waits for the devices of a change, and returns the errors of those that failed. The caller doesn't hold the
// lock.
func (s *SceneService) await(p *pending) error {
	err := p.delivery.Wait()
	if p.event != nil {
		s.events.ready(p.event)
	}

	return err
}
