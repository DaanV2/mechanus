package scenes

import (
	"context"
	"maps"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel/trace"
)

// Refresh brings the devices up to date after something the campaign's scenes show was changed: its journal, its
// distance settings, ... Nothing happens when the campaign isn't being played or nothing on a device differs. The
// change did happen, so failures are only logged. It waits for the devices that have to change, not for others.
func (s *SceneService) Refresh(ctx context.Context, campaignID string) {
	s.refreshIf(ctx, func() bool { return s.sessions.CurrentCampaign() == campaignID })
}

// refreshIf instructs the devices of what differs from what they were last told, when a scene is active and applies,
// called while holding the lock, returns true.
func (s *SceneService) refreshIf(ctx context.Context, applies func() bool) {
	var span trace.Span
	logger := SceneLogger.From(ctx)
	p, err := s.locked(func() (*pending, error) {
		if s.active == nil || !applies() {
			return nil, nil //nolint:nilnil // Nothing to refresh
		}
		logger = logger.With("sceneId", s.active.ID(), "campaignId", s.sessions.CurrentCampaign())
		// The devices are brought up to date also when whoever made the change went away
		refreshCtx, started := startSpan(context.WithoutCancel(ctx), "scenes.Refresh",
			semconv.CampaignID.String(s.sessions.CurrentCampaign()), semconv.SceneID.String(s.active.ID()))
		span = started

		p, err := s.change(refreshCtx, func(*scenes.Scene) error { return nil })
		if err == nil {
			p.change.SceneChanged = !p.change.Transition.Changes.IsEmpty()
		}

		return p, err
	})
	if span == nil {
		return
	}
	defer span.End()

	if err == nil {
		err = s.await(ctx, p).DeviceError()
	}
	if err != nil {
		xtrace.Fail(span, err)
		logger.Warn("not every device could be brought up to date", "error", err)
	}
}

// emptyInfoBoards takes everything of the journal off the info boards of the active scene, nil when they show nothing.
// The caller holds the lock.
func (s *SceneService) emptyInfoBoards(ctx context.Context) (*pending, error) {
	next := s.sent
	next.Screens = maps.Clone(s.sent.Screens)
	for target := range next.Screens {
		if screen := next.Screens[target]; screen.View == scenes.ViewInfoBoard {
			screen.InfoBoard = scenes.NewInfoBoard(nil, "")
			next.Screens[target] = screen
		}
	}
	changes := s.sent.Changes(next)
	if changes.IsEmpty() {
		return nil, nil //nolint:nilnil // Empty already
	}
	room, err := s.room(ctx)
	if err != nil {
		return nil, err
	}
	s.sent = next

	return &pending{delivery: s.dispatcher.Instruct(ctx, room, s.active.Ref(), changes)}, nil
}

// keepLive takes over what was changed live on the battle maps: positions, cameras and fog. The devices are told
// about these directly, so the next change doesn't have to send the map again. Returns the targets showing one.
func (s *SceneService) keepLive() ([]string, error) {
	targets, err := s.active.BattleMapTargets()
	if err != nil {
		return nil, err
	}
	ins, err := s.active.Instructions()
	if err != nil {
		return nil, err
	}

	// Cloned, the transition of the last change has the same map
	screens := maps.Clone(s.sent.Screens)
	for _, target := range targets {
		screen, ok := screens[target]
		if !ok {
			continue
		}
		live := ins.Screens[target]
		screen.Positions, screen.Camera, screen.Fog = live.Positions, live.Camera, live.Fog
		screens[target] = screen
	}
	s.sent.Screens = screens

	return targets, nil
}
