package scenes

import (
	"context"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// SetCharacters registers where the tokens of characters come from. Without it their entities are placeholders.
func (s *SceneService) SetCharacters(characters CharacterLookReader) {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.composer.characters = characters
}

// CharacterTokenChanged brings the devices up to date when an entity of the active scene looks like the character. The
// token did change, so failures are only logged.
func (s *SceneService) CharacterTokenChanged(ctx context.Context, characterID string) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil || !slices.ContainsFunc(s.active.Entities(), func(e scenes.Entity) bool { return e.CharacterToken == characterID }) {
		return
	}
	s.refresh(ctx)
}
