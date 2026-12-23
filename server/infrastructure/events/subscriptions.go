package events

import (
	"context"
)

type subscription[T any] struct {
	id       uint64
	callback Hookfn[T]
}

func (s *subscription[T]) ID() uint64 {
	return s.id
}

func (s *subscription[T]) Call(ctx context.Context, e T) {
	if s == nil {
		return
	}
	cb := s.callback
	if cb != nil {
		cb(ctx, e)
	}
}

func (s *subscription[T]) Deactivate() {
	if s == nil {
		return
	}
	s.callback = nil
}

// Subscription is a registered function, that is no longer called once deactivated.
type Subscription interface {
	ID() uint64
	Deactivate()
}

// Subscriptions collects subscriptions, to deactivate them together.
type Subscriptions struct {
	subs []Subscription
}

// Add adds subscriptions to the collection.
func (s *Subscriptions) Add(subs ...Subscription) {
	s.subs = append(s.subs, subs...)
}

// Dispose deactivates and forgets every subscription in the collection.
func (s *Subscriptions) Dispose() {
	for _, s := range s.subs {
		s.Deactivate()
	}

	s.subs = nil
}
