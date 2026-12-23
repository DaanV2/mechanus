package scenes

import (
	"context"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// CharacterTokenChanged brings the devices up to date when an entity of the active scene looks like the character. The
// token did change, so failures are only logged.
func (s *SceneService) CharacterTokenChanged(ctx context.Context, characterID string) {
	s.refreshIf(ctx, func() bool {
		return slices.ContainsFunc(s.active.Entities(), func(e scenes.Entity) bool { return e.CharacterToken == characterID })
	})
}
