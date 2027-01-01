package eventapi

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
)

// queueSize is how many events a client can be behind before it is disconnected.
const queueSize = 256

var (
	// ErrShuttingDown is why a subscription ends when the server stops.
	ErrShuttingDown = errors.New("the server is shutting down")
	// ErrTooSlow is why a subscription ends when its client doesn't keep up.
	ErrTooSlow = errors.New("the client reads too slowly")
	// ErrRevoked is why a subscription ends when its token was revoked.
	ErrRevoked = errors.New("the api token was revoked")
)

var _ lifecycle.BeforeShutdown = &Hub{}

// Event is what a client receives.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// The data of the events that carry IDs only.
type (
	campaignData struct {
		Campaign string `json:"campaign"`
	}
	characterData struct {
		Character string `json:"character"`
	}
	liveData struct {
		Campaign      string `json:"campaign"`
		BattleMapOnly bool   `json:"battleMapOnly"`
	}
	sessionData struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	// MessageData is the data of a `messages.received` event.
	MessageData struct {
		Sender string    `json:"sender"`
		Text   string    `json:"text"`
		SentAt time.Time `json:"sentAt"`
	}
)

// Hub hands the events of the event bus to the clients that may receive them. It never waits for a client.
type Hub struct {
	lock   sync.Mutex
	subs   map[*Subscription]struct{}
	closed bool
}

// Subscription is the events of one connection.
type Subscription struct {
	hub     *Hub
	tokenID string
	scopes  Scopes
	events  chan []byte
	ended   chan struct{}
	err     error // Why it ended, set before ended is closed
}

// NewHub creates a new Hub.
func NewHub() *Hub {
	return &Hub{subs: map[*Subscription]struct{}{}}
}

// Subscribe receives the events the token may receive, until the subscription is closed or ended.
func (h *Hub) Subscribe(token *Token) (*Subscription, error) {
	h.lock.Lock()
	defer h.lock.Unlock()

	if h.closed {
		return nil, ErrShuttingDown
	}
	sub := &Subscription{hub: h, tokenID: token.ID, scopes: token.Scopes, events: make(chan []byte, queueSize), ended: make(chan struct{})}
	h.subs[sub] = struct{}{}

	return sub, nil
}

// Events holds the events as JSON, in the order they were published.
func (s *Subscription) Events() <-chan []byte { return s.events }

// Ended is closed when the hub ended the subscription, [Subscription.Err] tells why.
func (s *Subscription) Ended() <-chan struct{} { return s.ended }

// Err is why the hub ended the subscription.
func (s *Subscription) Err() error { return s.err }

// Close stops receiving.
func (s *Subscription) Close() {
	s.hub.lock.Lock()
	defer s.hub.lock.Unlock()

	delete(s.hub.subs, s)
}

// Disconnect ends every subscription of the token.
func (h *Hub) Disconnect(tokenID string) {
	h.lock.Lock()
	defer h.lock.Unlock()

	for sub := range h.subs {
		if sub.tokenID == tokenID {
			h.end(sub, ErrRevoked)
		}
	}
}

// BeforeShutdown implements lifecycle.BeforeShutdown.
func (h *Hub) BeforeShutdown(context.Context) error {
	h.lock.Lock()
	defer h.lock.Unlock()

	h.closed = true
	for sub := range h.subs {
		h.end(sub, ErrShuttingDown)
	}

	return nil
}

// SceneChanged sends `scenes.changed`, with the data of the MQTT scene event.
func (h *Hub) SceneChanged(ctx context.Context, t *scenes.Transition) {
	h.publish(ctx, ResourceScenes, "scenes.changed", scenes.NewChangeEvent(t))
}

// SceneLiveChanged sends `scenes.live`.
func (h *Hub) SceneLiveChanged(ctx context.Context, c appevents.LiveChange) {
	h.publish(ctx, ResourceScenes, "scenes.live", liveData{Campaign: c.CampaignID, BattleMapOnly: c.BattleMapOnly})
}

// CampaignUpdated sends `campaigns.updated`.
func (h *Hub) CampaignUpdated(ctx context.Context, id string) {
	h.publish(ctx, ResourceCampaigns, "campaigns.updated", campaignData{Campaign: id})
}

// CampaignDeleted sends `campaigns.deleted`.
func (h *Hub) CampaignDeleted(ctx context.Context, id string) {
	h.publish(ctx, ResourceCampaigns, "campaigns.deleted", campaignData{Campaign: id})
}

// CampaignMembersChanged sends `campaigns.members-changed`.
func (h *Hub) CampaignMembersChanged(ctx context.Context, id string) {
	h.publish(ctx, ResourceCampaigns, "campaigns.members-changed", campaignData{Campaign: id})
}

// CharacterTokenChanged sends `characters.token-changed`.
func (h *Hub) CharacterTokenChanged(ctx context.Context, id string) {
	h.publish(ctx, ResourceCharacters, "characters.token-changed", characterData{Character: id})
}

// JournalChanged sends `journals.changed`.
func (h *Hub) JournalChanged(ctx context.Context, campaignID string) {
	h.publish(ctx, ResourceJournals, "journals.changed", campaignData{Campaign: campaignID})
}

// JournalNotesChanged sends `journals.notes-changed`.
func (h *Hub) JournalNotesChanged(ctx context.Context, campaignID string) {
	h.publish(ctx, ResourceJournals, "journals.notes-changed", campaignData{Campaign: campaignID})
}

// SessionSwitched sends `sessions.switched`.
func (h *Hub) SessionSwitched(ctx context.Context, s appevents.IDSwitch) {
	h.publish(ctx, ResourceSessions, "sessions.switched", sessionData{From: s.OldID, To: s.NewID})
}

// MessageReceived sends `messages.received`.
func (h *Hub) MessageReceived(ctx context.Context, m appevents.ExternalMessage) { //nolint:gocritic // Hooks are called with the value
	h.publish(ctx, ResourceMessages, "messages.received", MessageData{Sender: m.Sender, Text: m.Text, SentAt: m.SentAt})
}

func (h *Hub) publish(ctx context.Context, resource Resource, kind string, data any) {
	h.lock.Lock()
	defer h.lock.Unlock()

	var body []byte
	for sub := range h.subs {
		if !sub.scopes.Receives(resource) {
			continue
		}
		if body == nil {
			var err error
			if body, err = json.Marshal(Event{Type: kind, Data: data}); err != nil {
				Logger.From(ctx).Error("could not encode an event", "type", kind, "error", err)

				return
			}
		}
		select {
		case sub.events <- body:
		default:
			Logger.From(ctx).Warn("disconnecting a client that reads too slowly", "tokenId", sub.tokenID)
			h.end(sub, ErrTooSlow)
		}
	}
}

// end ends a subscription. The caller holds the lock.
func (h *Hub) end(sub *Subscription, why error) {
	sub.err = why
	close(sub.ended)
	delete(h.subs, sub)
}
