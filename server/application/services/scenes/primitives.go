package scenes

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
)

// ErrSceneSwitched is returned when another scene became active before a change of one of its entities was made.
var ErrSceneSwitched = errors.New("another scene is being played now")

// Playing returns the campaign being played and the entities of the active scene, no entities without one.
func (s *SceneService) Playing() (campaignID string, ref scenes.Ref, entities []ActiveEntity) {
	s.lock.Lock()
	defer s.lock.Unlock()

	campaignID = s.sessions.CurrentCampaign()
	if s.active == nil {
		return campaignID, scenes.Ref{}, nil
	}

	return campaignID, s.active.Ref(), s.entities()
}

// ChangeEntityValues changes the bars and conditions the active scene keeps of an entity that isn't linked to a
// character. sceneID is the scene the caller looked at, [ErrSceneSwitched] when it isn't active anymore. With a userID
// the change is refused with [scenes.ErrNotController] when that user doesn't control the entity.
func (s *SceneService) ChangeEntityValues(ctx context.Context, sceneID, entityID, userID string, change func(*scenes.EntityValues) error) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.ChangeEntityValues", semconv.SceneID.String(sceneID), semconv.EntityID.String(entityID))
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error {
		if sc.ID() != sceneID {
			return ErrSceneSwitched
		}
		if userID != "" && !slices.Contains(sc.State.Entities[entityID].ControlledBy, userID) {
			return fmt.Errorf("%q: %w", entityID, scenes.ErrNotController)
		}

		return sc.State.ChangeValues(entityID, change)
	})
}

// NextRound lowers the round counters the active scene keeps. Those of characters are not kept by the scene.
func (s *SceneService) NextRound(ctx context.Context) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.NextRound")
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error {
		sc.State.NextRound()

		return nil
	})
}

// CharacterValuesChanged brings the devices up to date when an entity of the active scene is linked to the character.
// The values did change, so failures are only logged.
func (s *SceneService) CharacterValuesChanged(ctx context.Context, characterID string) {
	s.refreshIf(ctx, func() bool {
		return slices.ContainsFunc(s.active.Entities(), func(e scenes.Entity) bool { return e.CharacterID == characterID })
	})
}
