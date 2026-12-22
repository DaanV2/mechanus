package scenes

import (
	"context"
	"errors"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel/trace"
)

// RulerReader reads how a campaign measures distance.
type RulerReader interface {
	Ruler(ctx context.Context, campaignID string) (scenes.Ruler, error)
}

// TODO: should this be a Ruler service?

// SetRuler registers where the distance settings of campaigns come from. Without it they are the defaults.
func (s *SceneService) SetRuler(reader RulerReader) {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.rulers = reader
}

// readRuler reads the distance settings of the campaign, the defaults when they can't be read.
func (s *SceneService) readRuler(ctx context.Context, campaignID string) scenes.Ruler {
	if s.rulers == nil || campaignID == "" {
		return scenes.NewRuler("", 0)
	}
	ruler, err := s.rulers.Ruler(ctx, campaignID)
	if err != nil {
		xtrace.Fail(trace.SpanFromContext(ctx), err)
		SceneLogger.From(ctx, "campaignId", campaignID).Error("rulers use the defaults, the campaign can't be read", "error", err)

		return scenes.NewRuler("", 0)
	}

	return ruler
}

// CampaignUpdated re-instructs the battle maps when the distance settings of the campaign being played changed.
// The change did happen, so failures are only logged.
func (s *SceneService) CampaignUpdated(ctx context.Context, campaignID string) {
	ctx, span := startSpan(context.WithoutCancel(ctx), "scenes.RefreshRuler")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.campaignID != campaignID {
		return
	}
	if s.active == nil {
		s.ruler = s.readRuler(ctx, campaignID)

		return
	}
	logger := SceneLogger.From(ctx, "sceneId", s.active.ID(), "campaignId", campaignID)
	prev, err := s.instructions(s.active)
	if err != nil {
		xtrace.Fail(span, err)
		logger.Error("could not refresh the rulers", "error", err)

		return
	}
	s.ruler = s.readRuler(ctx, campaignID)
	if _, err := s.transition(ctx, s.active.Ref(), prev, s.active); err != nil {
		xtrace.Fail(span, err)
		logger.Warn("not every screen got the new ruler", "error", err)
	}
}

// Ping shows a ping on every screen showing the battle map the device shows.
func (s *SceneService) Ping(ctx context.Context, deviceID string, ping scenes.Ping) error {
	ctx, span := startSpan(ctx, "scenes.Ping", attrDeviceID.String(deviceID))
	defer span.End()

	if err := scenes.ValidatePosition(ping.Position); err != nil {
		return err
	}

	return s.showOnMap(ctx, deviceID, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.Ping(ctx, device, ping)
	})
}

// Measure shows a ruler on every screen showing the battle map the device shows.
func (s *SceneService) Measure(ctx context.Context, deviceID string, m scenes.Measurement) error {
	ctx, span := startSpan(ctx, "scenes.Measure", attrDeviceID.String(deviceID))
	defer span.End()

	if m.ID == "" || len(m.ID) > scenes.MaxMeasureIDLength {
		return scenes.ErrInvalidRuler
	}
	if err := errors.Join(scenes.ValidatePosition(m.Start), scenes.ValidatePosition(m.End)); err != nil {
		return err
	}

	return s.showOnMap(ctx, deviceID, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.Measure(ctx, device, m)
	})
}

// showOnMap runs update for every device showing the same battle map file as the device. A scene can show
// different maps on different targets, where the same spot means something else.
func (s *SceneService) showOnMap(ctx context.Context, deviceID string, update battleMapUpdate) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	own, err := s.battleMapTargetsOf(ctx, deviceID)
	if err != nil {
		return err
	}
	ins, err := s.active.Instructions()
	if err != nil {
		return err
	}
	all, err := s.active.BattleMapTargets()
	if err != nil {
		return err
	}
	assets := make([]string, 0, len(own))
	for _, target := range own {
		assets = append(assets, ins.Screens[target].Asset)
	}
	targets := slices.DeleteFunc(all, func(target string) bool {
		return !slices.Contains(assets, ins.Screens[target].Asset)
	})

	return s.updateBattleMaps(ctx, targets, update)
}
