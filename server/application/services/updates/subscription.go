package updates

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"sync"
	"time"
)

// Subscription is what one subscriber follows. Only one goroutine reads it.
type Subscription struct {
	service *Service
	topics  []Topic
	last    time.Time     // When Next returned topics
	ended   chan struct{} // Closed when the service ended it

	lock    sync.Mutex
	pending map[Topic]struct{} // Changed since Next returned them
	wake    chan struct{}      // Holds one item while pending isn't empty
}

func newSubscription(service *Service, topics []Topic) *Subscription {
	return &Subscription{
		service: service,
		topics:  topics,
		ended:   make(chan struct{}),
		pending: map[Topic]struct{}{},
		wake:    make(chan struct{}, 1),
	}
}

// Close stops following the topics.
func (s *Subscription) Close() {
	s.service.unsubscribe(s)
}

// Next waits for a change, and returns the topics that changed since the last call. The first change is returned at
// once, later ones are bundled into at most one per interval. The error is [ErrEnded], or that of ctx: calling it again
// with another context misses nothing.
func (s *Subscription) Next(ctx context.Context) ([]Topic, error) {
	select {
	case <-s.wake:
	case <-ctx.Done():
	case <-s.ended:
	}
	if err := s.over(ctx); err != nil {
		s.rewake()

		return nil, err
	}

	timer := time.NewTimer(s.service.interval - time.Since(s.last))
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	case <-s.ended:
	}
	if err := s.over(ctx); err != nil {
		s.rewake()

		return nil, err
	}
	s.last = time.Now()

	return s.take(), nil
}

// over returns why there is nothing to wait for anymore. Asked again after waiting, as a change can come together
// with the end.
func (s *Subscription) over(ctx context.Context) error {
	select {
	case <-s.ended:
		return ErrEnded
	default:
		return ctx.Err()
	}
}

func (s *Subscription) follows(topic Topic) bool {
	return slices.Contains(s.topics, topic)
}

func (s *Subscription) add(topic Topic) {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.pending[topic] = struct{}{}
	s.signal()
}

func (s *Subscription) take() []Topic {
	s.lock.Lock()
	defer s.lock.Unlock()

	topics := slices.SortedFunc(maps.Keys(s.pending), func(a, b Topic) int { return cmp.Compare(a.String(), b.String()) })
	clear(s.pending)
	select { // Woken again by what was just taken
	case <-s.wake:
	default:
	}

	return topics
}

// rewake makes sure that topics that weren't taken are returned by the next call.
func (s *Subscription) rewake() {
	s.lock.Lock()
	defer s.lock.Unlock()

	if len(s.pending) > 0 {
		s.signal()
	}
}

// signal wakes Next, now or when it is called. The caller holds the lock.
func (s *Subscription) signal() {
	select {
	case s.wake <- struct{}{}:
	default: // Awake already
	}
}
