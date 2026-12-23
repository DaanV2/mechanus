package scenes

import (
	"context"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
)

// SessionHandler switches which campaign is being played, and tells the [appevents.SessionEvents] about it.
//
// The campaign itself is kept by the [SceneService]: it has to change together with the active scene and what the
// devices were told, under one lock.
type SessionHandler struct {
	scenes *SceneService
	events *appevents.SessionEvents
}

// NewSessionHandler creates a new SessionHandler for the campaigns whose scenes the service plays.
func NewSessionHandler(scenes *SceneService, events *appevents.SessionEvents) *SessionHandler {
	return &SessionHandler{scenes: scenes, events: events}
}

// CurrentCampaign returns the campaign being played, empty when none is selected.
func (s *SessionHandler) CurrentCampaign() string {
	return s.scenes.currentCampaign()
}

// SwitchCampaign makes the campaign the one being played: the active scene is saved and left, and the scene
// the campaign was playing is resumed with its state. There is no transition when the campaign has no
// scene to resume, or was already the current one. The caller has checked that the campaign exists.
func (s *SessionHandler) SwitchCampaign(ctx context.Context, campaignID string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SwitchCampaign", semconv.CampaignID.String(campaignID))
	defer span.End()

	var previous string
	p, err := s.scenes.locked(func() (*pending, error) {
		previous = s.scenes.campaignID

		return s.scenes.switchCampaign(ctx, campaignID)
	})
	if err != nil {
		return Change{}, err
	}
	s.switched(ctx, previous, campaignID)

	return s.scenes.await(ctx, p), nil
}

// switched tells that another campaign is being played, if it is another one. The caller doesn't hold the lock.
func (s *SessionHandler) switched(ctx context.Context, from, to string) {
	if from == to {
		return
	}
	// The switch happened, also when whoever made it went away
	s.events.AfterSwitch.Call(context.WithoutCancel(ctx), appevents.IDSwitch{OldID: from, NewID: to})
}

// CampaignDeleted stops playing the campaign when it is the current one, no campaign is selected afterwards. The info
// boards are emptied first, as nothing instructs them once no scene is active.
func (s *SessionHandler) CampaignDeleted(ctx context.Context, campaignID string) {
	// The campaign is gone, also when whoever deleted it went away
	ctx, span := startSpan(context.WithoutCancel(ctx), "scenes.CampaignDeleted", semconv.CampaignID.String(campaignID))
	defer span.End()

	logger := SceneLogger.From(ctx, "campaignId", campaignID)
	var playing bool
	p, err := s.scenes.locked(func() (*pending, error) {
		playing = s.scenes.campaignID == campaignID
		if !playing {
			return nil, nil //nolint:nilnil // Nothing to stop
		}
		boards, err := s.scenes.emptyInfoBoards(ctx)
		if err != nil {
			logger.Warn("the info boards could not be emptied", "error", err)
		}
		left, err := s.scenes.switchCampaign(ctx, "")
		if err != nil {
			return boards, err
		}
		if boards != nil {
			left.delivery = boards.delivery
		}

		return left, nil
	})
	if playing && err == nil {
		s.switched(ctx, campaignID, "")
	}
	s.events.AfterDelete.Call(ctx, campaignID)
	if p != nil {
		if err := s.scenes.await(ctx, p).DeviceError(); err != nil {
			logger.Warn("not every info board could be emptied", "error", err)
		}
	}
	if err != nil {
		xtrace.Fail(span, err)
		logger.Error("could not stop playing the deleted campaign", "error", err)

		return
	}
	if playing {
		logger.Info("stopped playing the deleted campaign")
	}
}
