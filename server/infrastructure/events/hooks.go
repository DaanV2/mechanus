// Package events lets a service tell others that something happened, without knowing who listens.
package events

import (
	"context"
	"sync/atomic"
)

// Hookfn is called with the event that happened. It handles its own errors.
type Hookfn[T any] func(ctx context.Context, e T)

// Hooks are the functions to call when an event happens. The zero value is ready to use.
//
// Only Call is safe for concurrent use: register while wiring the application, and don't deactivate or dispose while
// events can still happen.
type Hooks[T any] struct {
	id        atomic.Uint64
	callbacks []*subscription[T]
}

// Register adds a function to call, after the ones already registered.
func (h *Hooks[T]) Register(callback Hookfn[T]) Subscription {
	s := &subscription[T]{
		id:       h.id.Add(1),
		callback: callback,
	}
	h.callbacks = append(h.callbacks, s)

	return s
}

// Call calls the registered functions one by one, in the order they were registered, and returns when all are done.
func (h *Hooks[T]) Call(ctx context.Context, e T) {
	for _, callback := range h.callbacks {
		callback.Call(ctx, e)
	}
}

// Dispose deactivates and forgets every registered function.
func (h *Hooks[T]) Dispose() {
	for _, callback := range h.callbacks {
		callback.Deactivate()
	}

	h.callbacks = nil
}
