package scenes

import (
	"context"
	"sync"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/events"
)

// sceneEvents calls the AfterSceneChange hooks in the order of the transitions, each after its devices are done. The
// devices of a later transition can be done first: its event is then left to whoever finishes the earlier one, so
// a change never waits for the devices of another.
type sceneEvents struct {
	hooks *events.Hooks[*scenes.Transition]

	lock    sync.Mutex
	queue   []*sceneEvent
	calling bool // Someone is calling the hooks, and will do the rest that is ready too
}

type sceneEvent struct {
	ctx        context.Context //nolint:containedctx // May be called by another request, in the trace of its own
	transition *scenes.Transition
	ready      bool
}

// add queues the event of a transition. Call it in the order of the transitions, and then ready.
func (e *sceneEvents) add(ctx context.Context, t *scenes.Transition) *sceneEvent {
	e.lock.Lock()
	defer e.lock.Unlock()

	// The change happened, also when whoever made it went away
	event := &sceneEvent{ctx: context.WithoutCancel(ctx), transition: t}
	e.queue = append(e.queue, event)

	return event
}

// ready marks that the devices of the event's transition are done, and calls the hooks for every event whose turn
// it is.
func (e *sceneEvents) ready(event *sceneEvent) {
	e.lock.Lock()
	defer e.lock.Unlock()

	event.ready = true
	if e.calling {
		return
	}
	e.calling = true
	for len(e.queue) > 0 && e.queue[0].ready {
		next := e.queue[0]
		e.queue = e.queue[1:]

		e.lock.Unlock()
		e.hooks.Call(next.ctx, next.transition)
		e.lock.Lock()
	}
	e.calling = false
}
