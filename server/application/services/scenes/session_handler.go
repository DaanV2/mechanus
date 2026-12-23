package scenes

import (
	"context"
	"fmt"
	"sync"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel/trace"
)

// SessionHandler keeps which campaign is being played and where each campaign is, and tells the
// [appevents.SessionEvents] about it. It knows nothing of the scene being played.
//
// The [SceneService] changes it while holding its own lock, as the campaign has to change together with the scene. Use
// [SceneService.SwitchCampaign] to play another campaign.
type SessionHandler struct {
	store  SessionStore
	events *appevents.SessionEvents

	lock       sync.RWMutex
	campaignID string // The campaign being played, empty until one is selected
}

// NewSessionHandler creates a new SessionHandler, no campaign is being played yet.
func NewSessionHandler(store SessionStore, events *appevents.SessionEvents) *SessionHandler {
	return &SessionHandler{store: store, events: events}
}

// CurrentCampaign returns the campaign being played, empty when none is selected.
func (s *SessionHandler) CurrentCampaign() string {
	s.lock.RLock()
	defer s.lock.RUnlock()

	return s.campaignID
}

// restore makes the campaign that was being played the current one again, and returns it.
func (s *SessionHandler) restore(ctx context.Context) (string, error) {
	campaignID, err := s.store.CurrentCampaign(ctx)
	if err != nil {
		return "", fmt.Errorf("reading the campaign being played: %w", err)
	}
	s.setCurrent(campaignID)

	return campaignID, nil
}

// switchTo saves that the campaign is being played, and makes it the current one. When it fails the campaign stays the
// same. It is not told yet, see [SessionHandler.switched].
func (s *SessionHandler) switchTo(ctx context.Context, campaignID string) error {
	if err := s.store.SetCurrentCampaign(ctx, campaignID); err != nil {
		err = fmt.Errorf("saving the current campaign: %w", err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)

		return err
	}
	s.setCurrent(campaignID)

	return nil
}

func (s *SessionHandler) setCurrent(campaignID string) {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.campaignID = campaignID
}

// sceneOf returns the scene a campaign is playing, empty when it never activated one.
func (s *SessionHandler) sceneOf(ctx context.Context, campaignID string) (string, error) {
	session, err := s.store.LoadSession(ctx, campaignID)
	if err != nil {
		err = fmt.Errorf("loading session of campaign %q: %w", campaignID, err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)

		return "", err
	}

	return session.SceneID, nil
}

// saveScene remembers the scene the current campaign is playing.
func (s *SessionHandler) saveScene(ctx context.Context, sceneID string) error {
	campaignID := s.CurrentCampaign()
	err := s.store.SaveSession(ctx, scenes.Session{CampaignID: campaignID, SceneID: sceneID})
	if err != nil {
		err = fmt.Errorf("saving session of campaign %q: %w", campaignID, err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)
	}

	return err
}

// switched tells that another campaign is being played. Call it without holding a lock.
func (s *SessionHandler) switched(ctx context.Context, e appevents.IDSwitch) {
	s.events.AfterSwitch.Call(ctx, e)
}

// deleted tells that a campaign was deleted. Call it without holding a lock.
func (s *SessionHandler) deleted(ctx context.Context, campaignID string) {
	s.events.AfterDelete.Call(ctx, campaignID)
}
