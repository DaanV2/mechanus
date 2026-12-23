package scenes

import (
	"context"
	"fmt"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel/trace"
)

// CharacterLookReader reads the tokens stored on characters.
type CharacterLookReader interface {
	// CharacterLooks returns the looks of the character's token, none for a character without a token or that
	// doesn't exist.
	CharacterLooks(ctx context.Context, characterID string) ([]scenes.Look, error)
}

// TODO why is this not a TokenService?

// SetCharacters registers where the tokens of characters come from. Without it their entities are placeholders.
func (s *SceneService) SetCharacters(characters CharacterLookReader) {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.characters = characters
}

// CharacterTokenChanged is called when the token of a character changed: the battle maps of the active scene are
// re-instructed when one of its entities looks like that character. The change did happen, so failures are only
// logged.
func (s *SceneService) CharacterTokenChanged(ctx context.Context, characterID string) {
	// The screens are brought up to date also when whoever made the change went away
	ctx, span := startSpan(context.WithoutCancel(ctx), "scenes.RefreshCharacterToken")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil || !slices.ContainsFunc(s.active.Entities(), func(e scenes.Entity) bool { return e.CharacterToken == characterID }) {
		return
	}
	logger := SceneLogger.From(ctx, "sceneId", s.active.ID(), "characterId", characterID)
	prev, err := s.instructions(s.active)
	if err != nil {
		xtrace.Fail(span, err)
		logger.Error("could not refresh the token of a character", "error", err)

		return
	}
	s.looks = s.readLooks(ctx, s.active)
	if _, err := s.transition(ctx, s.active.Ref(), prev, s.active); err != nil {
		xtrace.Fail(span, err)
		logger.Warn("not every battle map could be refreshed", "error", err)
	}
}

// readLooks reads the looks of the characters the entities of the scene look like. A character that can't be read
// is left out, its entities are placeholders: that must not keep the GM from the scene.
func (s *SceneService) readLooks(ctx context.Context, scene *scenes.Scene) map[string][]scenes.Look {
	result := map[string][]scenes.Look{}
	if s.characters == nil {
		return result
	}
	entities := scene.Entities()
	for i := range entities {
		id := entities[i].CharacterToken
		if _, ok := result[id]; ok || id == "" {
			continue
		}
		looks, err := s.characters.CharacterLooks(ctx, id)
		if err != nil {
			err = fmt.Errorf("reading the token of character %q: %w", id, err)
			xtrace.Fail(trace.SpanFromContext(ctx), err)
			SceneLogger.From(ctx, "sceneId", scene.ID(), "characterId", id).
				Error("entity drawn as a placeholder, its character token can't be read", "error", err)
		}
		result[id] = looks
	}

	return result
}

// dressCharacters fills in the art of the entities that look like a character, from their looks.
func dressCharacters(entities []scenes.Entity, looks map[string][]scenes.Look) {
	for i := range entities {
		if id := entities[i].CharacterToken; id != "" {
			entities[i].Art = scenes.Art(looks[id], "")
		}
	}
}
