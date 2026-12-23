package scenes

import (
	"context"
	"maps"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
)

// Refresh brings the devices up to date after something the campaign's scenes show was changed: its journal, its
// distance settings, ... Nothing happens when the campaign isn't being played or nothing on a device differs. The
// change did happen, so failures are only logged.
func (s *SceneService) Refresh(ctx context.Context, campaignID string) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil || s.campaignID != campaignID {
		return
	}
	s.refresh(ctx)
}

// refresh instructs the devices of what differs from what they were last told. The caller holds the lock and has
// checked that a scene is active.
func (s *SceneService) refresh(ctx context.Context) {
	// The devices are brought up to date also when whoever made the change went away
	ctx, span := startSpan(context.WithoutCancel(ctx), "scenes.Refresh",
		attrCampaignID.String(s.campaignID), attrSceneID.String(s.active.ID()))
	defer span.End()

	if _, err := s.change(ctx, func(*scenes.Scene) error { return nil }); err != nil {
		xtrace.Fail(span, err)
		SceneLogger.From(ctx, "sceneId", s.active.ID(), "campaignId", s.campaignID).
			Warn("not every device could be brought up to date", "error", err)
	}
}

// emptyInfoBoards takes everything of the journal off the info boards of the active scene.
func (s *SceneService) emptyInfoBoards(ctx context.Context) error {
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
		return nil
	}
	room, err := s.dispatcher.Room(ctx)
	if err != nil {
		return err
	}
	s.sent = next

	return s.dispatcher.Instruct(ctx, room, s.active.Ref(), changes)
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
