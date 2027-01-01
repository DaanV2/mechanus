package updates

import (
	"context"
	"errors"
	"sync"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
)

// DefaultInterval is the least time between two signals to one subscriber.
const DefaultInterval = 500 * time.Millisecond

var (
	// ErrShuttingDown is returned to who subscribes while the server is shutting down.
	ErrShuttingDown = errors.New("the server is shutting down")
	// ErrEnded is returned by a subscription that was ended by the service: subscribe again to go on.
	ErrEnded = errors.New("the subscription was ended")
)

var _ lifecycle.BeforeShutdown = &Service{}

// Service keeps track of what every subscriber follows, and wakes those whose topic changed. Telling it about a change
// never waits for a subscriber.
type Service struct {
	interval time.Duration

	lock        sync.Mutex
	subscribers map[*Subscription]struct{}
	closed      bool
}

// NewService creates a new Service, that signals a subscriber at most once per interval.
func NewService(interval time.Duration) *Service {
	return &Service{interval: interval, subscribers: map[*Subscription]struct{}{}}
}

// Subscribe follows the topics until the subscription is closed or ended. The caller checks who may read them, after
// subscribing: when that changes in between, the subscription is ended.
func (s *Service) Subscribe(topics ...Topic) (*Subscription, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.closed {
		return nil, ErrShuttingDown
	}
	sub := newSubscription(s, topics)
	s.subscribers[sub] = struct{}{}

	return sub, nil
}

// SceneChanged signals who follows the scene being played. They show nothing of what only moves on the battle map.
func (s *Service) SceneChanged(_ context.Context, change appevents.LiveChange) {
	if !change.BattleMapOnly {
		s.changed(Scene())
	}
}

// CharacterValuesChanged signals who follows the scene: it shows the bars and conditions of characters.
func (s *Service) CharacterValuesChanged(context.Context, string) {
	s.changed(Scene())
}

// CampaignUpdated signals who follows the scene: its bars and conditions are defined by the campaign.
func (s *Service) CampaignUpdated(context.Context, string) {
	s.changed(Scene())
}

// JournalChanged signals who follows the journal of the campaign.
func (s *Service) JournalChanged(_ context.Context, campaignID string) {
	s.changed(Journal(campaignID))
}

// MessageReceived signals who follows the messages of external clients.
func (s *Service) MessageReceived(context.Context, appevents.ExternalMessage) {
	s.changed(Messages())
}

// JournalReadersChanged ends the subscriptions to the journal of the campaign: who may still read it finds that out by
// subscribing again.
func (s *Service) JournalReadersChanged(_ context.Context, campaignID string) {
	s.lock.Lock()
	defer s.lock.Unlock()

	for sub := range s.subscribers {
		if sub.follows(Journal(campaignID)) {
			s.end(sub)
		}
	}
}

// BeforeShutdown implements lifecycle.BeforeShutdown: ends every subscription, so the pages hear that the server stops.
func (s *Service) BeforeShutdown(context.Context) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.closed = true
	for sub := range s.subscribers {
		s.end(sub)
	}

	return nil
}

func (s *Service) changed(topic Topic) {
	s.lock.Lock()
	defer s.lock.Unlock()

	for sub := range s.subscribers {
		if sub.follows(topic) {
			sub.add(topic)
		}
	}
}

// end lets the subscriber know it is no longer subscribed. The caller holds the lock.
func (s *Service) end(sub *Subscription) {
	close(sub.ended)
	delete(s.subscribers, sub)
}

func (s *Service) unsubscribe(sub *Subscription) {
	s.lock.Lock()
	defer s.lock.Unlock()

	delete(s.subscribers, sub)
}
