package scenes

import (
	"context"
	"errors"
	"fmt"

	"github.com/DaanV2/mechanus/server/application/observability"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel/trace"
)

// CurrentCampaign returns the campaign being played, empty when none is selected.
func (s *SceneService) CurrentCampaign() string {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.campaignID
}

// SwitchCampaign makes the campaign the one being played: the active scene is saved and left, and the scene
// the campaign was playing is resumed with its state. There is no transition when the campaign has no
// scene to resume, or was already the current one. The caller has checked that the campaign exists.
func (s *SceneService) SwitchCampaign(ctx context.Context, campaignID string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SwitchCampaign", observability.AttrCampaignID.String(campaignID))
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		return s.switchCampaign(ctx, campaignID)
	})
}

// CampaignDeleted stops playing the campaign when it is the current one, no campaign is selected afterwards. The info
// boards are emptied first, as nothing instructs them once no scene is active.
func (s *SceneService) CampaignDeleted(ctx context.Context, campaignID string) {
	// The campaign is gone, also when whoever deleted it went away
	ctx, span := startSpan(context.WithoutCancel(ctx), "scenes.CampaignDeleted", observability.AttrCampaignID.String(campaignID))
	defer span.End()

	logger := SceneLogger.From(ctx, "campaignId", campaignID)
	var playing bool
	p, err := s.locked(func() (*pending, error) {
		playing = s.campaignID == campaignID
		if !playing {
			return nil, nil //nolint:nilnil // Nothing to stop
		}
		boards, err := s.emptyInfoBoards(ctx)
		if err != nil {
			logger.Warn("the info boards could not be emptied", "error", err)
		}
		left, err := s.switchCampaign(ctx, "")
		if err != nil {
			return boards, err
		}
		if boards != nil {
			left.delivery = boards.delivery
		}

		return left, nil
	})
	if p != nil {
		if err := s.await(ctx, p).DeviceError(); err != nil {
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

// AfterInitialize implements [lifecycle.AfterInitialize]: resumes the campaign that was being played, and
// instructs the devices of its scene again. Nothing here stops the server from starting, failures are logged.
func (s *SceneService) AfterInitialize(ctx context.Context) error {
	ctx, span := startSpan(ctx, "scenes.Restore")
	defer span.End()

	p, err := s.locked(func() (*pending, error) { return s.restore(ctx) })
	logger := SceneLogger.From(ctx, "campaignId", s.CurrentCampaign())
	if err != nil {
		xtrace.Fail(span, err)
		logger.Error("could not restore the active scene", "error", err)

		return nil
	}
	if p.change.Transition == nil {
		s.await(ctx, p) // No device to wait for

		return nil
	}

	logger = logger.With("sceneId", p.change.Transition.To.SceneID)

	// Goes on when ctx ends, as the scene event still has to follow
	told := make(chan error, 1)
	go func() { told <- s.await(ctx, p).DeviceError() }()
	select {
	case err = <-told:
	case <-ctx.Done():
		err = ctx.Err()
	}
	if err != nil {
		logger.Warn("restored the active scene, not every device could be instructed", "error", err)

		return nil
	}
	logger.Info("restored the active scene")

	return nil
}

// restore makes the campaign that was being played the current one again, with its scene. The caller holds the lock.
func (s *SceneService) restore(ctx context.Context) (*pending, error) {
	campaignID, err := s.states.CurrentCampaign(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the campaign being played: %w", err)
	}
	s.campaignID = campaignID
	trace.SpanFromContext(ctx).SetAttributes(observability.AttrCampaignID.String(campaignID))

	next, err := s.resume(ctx, campaignID)
	if next == nil || err != nil {
		return &pending{change: Change{SceneChanged: campaignID != ""}}, err
	}

	staged, err := s.stage(ctx, campaignID, next)
	if err != nil {
		return nil, fmt.Errorf("scene %q: %w", next.ID(), err)
	}

	return s.swap(ctx, scenes.Ref{}, scenes.Instructions{}, staged), nil
}

// switchCampaign is [SceneService.SwitchCampaign], the caller holds the lock. An empty ID selects no campaign.
func (s *SceneService) switchCampaign(ctx context.Context, campaignID string) (*pending, error) {
	if campaignID == s.campaignID {
		return &pending{}, nil // Already there
	}
	next, err := s.resume(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	var staged *stagedScene // Nil without a scene: there are no devices to tell then, so no room is needed
	if next != nil {
		if staged, err = s.stage(ctx, campaignID, next); err != nil {
			return nil, err
		}
	}
	var from scenes.Ref
	if s.active != nil {
		from = s.active.Ref()
	}
	if err := s.leave(ctx, func() error { return s.saveCurrentCampaign(ctx, campaignID) }); err != nil {
		return nil, err
	}
	s.campaignID, s.active, s.sent = campaignID, nil, scenes.Instructions{}
	if staged == nil {
		return &pending{change: Change{SceneChanged: true}}, nil // The campaign has no scene yet
	}
	// Two campaigns can be in the same scene and variant, listeners still have to hear about the switch
	if from == next.Ref() {
		from = scenes.Ref{}
	}

	// No previous instructions: every device is instructed, the state of the scene differs per campaign
	return s.swap(ctx, from, scenes.Instructions{}, staged), nil
}

// resume loads the scene the campaign was playing, nil when there is none. A scene that is no longer
// configured (correctly) is skipped with a warning: it must not keep the GM out of the campaign.
func (s *SceneService) resume(ctx context.Context, campaignID string) (*scenes.Scene, error) {
	if campaignID == "" {
		return nil, nil //nolint:nilnil // No campaign, no scene
	}
	session, err := s.states.LoadSession(ctx, campaignID)
	if err != nil {
		err = fmt.Errorf("loading session of campaign %q: %w", campaignID, err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)

		return nil, err
	}
	if session.SceneID == "" {
		return nil, nil //nolint:nilnil // Nothing was activated yet
	}

	skip := func(err error) (*scenes.Scene, error) {
		SceneLogger.From(ctx, "campaignId", campaignID, "sceneId", session.SceneID).
			Warn("could not resume the scene of the campaign", "error", err)

		return nil, nil //nolint:nilnil // Skipped
	}

	cfg, err := s.config(ctx, session.SceneID)
	if errors.Is(err, context.Canceled) {
		return nil, err
	}
	if err != nil {
		return skip(err)
	}
	// A state that can't be read is not skipped: activating the scene again would overwrite it
	state, err := s.savedState(ctx, campaignID, session.SceneID)
	if err != nil {
		return nil, err
	}
	scene, err := scenes.Load(cfg, state)
	if err != nil {
		return skip(err)
	}
	// Checked here, so it can't fail after the campaign was switched
	if _, err := scene.Instructions(); err != nil {
		return skip(err)
	}

	return scene, nil
}

// saveCurrentCampaign remembers which campaign is being played.
func (s *SceneService) saveCurrentCampaign(ctx context.Context, campaignID string) error {
	if err := s.states.SetCurrentCampaign(ctx, campaignID); err != nil {
		err = fmt.Errorf("saving the current campaign: %w", err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)

		return err
	}

	return nil
}

// saveSession remembers the scene the current campaign is playing.
func (s *SceneService) saveSession(ctx context.Context, sceneID string) error {
	err := s.states.SaveSession(ctx, scenes.Session{CampaignID: s.campaignID, SceneID: sceneID})
	if err != nil {
		err = fmt.Errorf("saving session of campaign %q: %w", s.campaignID, err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)
	}

	return err
}
