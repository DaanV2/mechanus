package scenes

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
)

// ErrHandoutNotFound is returned when the handout to show is not a visible entry of the journal of the active
// campaign being played. It doesn't tell a hidden entry from one that doesn't exist.
var ErrHandoutNotFound = errors.New("no visible journal entry of the campaign being played with that id")

// ActiveInfoBoard is what the info boards of the active scene show.
type ActiveInfoBoard struct {
	CampaignID string
	Handouts   []string // IDs of the entries shown as handout, targets can differ
}

// ShowHandout shows the journal entry on the info boards of the active scene, or none with an empty ID. It
// replaces the handout of the scene file until the variant is switched.
func (s *SceneService) ShowHandout(ctx context.Context, entryID string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.ShowHandout")
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		if s.active == nil {
			return nil, ErrNoActiveScene
		}

		// Checked against the journal as it is now, not as the boards last showed it
		board, err := s.composer.VisibleEntries(ctx, s.sessions.CurrentCampaign())
		if err != nil {
			xtrace.Fail(span, err)

			return nil, err
		}
		if entryID != "" && !slices.ContainsFunc(board, func(e scenes.JournalEntry) bool { return e.ID == entryID }) {
			return nil, fmt.Errorf("entry %q: %w", entryID, ErrHandoutNotFound)
		}

		return s.change(ctx, func(sc *scenes.Scene) error {
			sc.State.Handout = &entryID

			return nil
		})
	})
}

// infoBoard returns what the info boards of the active scene show, nil when it has none. The caller holds the lock.
func (s *SceneService) infoBoard() *ActiveInfoBoard {
	var result *ActiveInfoBoard
	for _, target := range slices.Sorted(maps.Keys(s.sent.Screens)) {
		board := s.sent.Screens[target].InfoBoard
		if board == nil {
			continue
		}
		if result == nil {
			result = &ActiveInfoBoard{CampaignID: s.sessions.CurrentCampaign()}
		}
		if board.Handout != nil && !slices.Contains(result.Handouts, board.Handout.ID) {
			result.Handouts = append(result.Handouts, board.Handout.ID)
		}
	}

	return result
}

// warnMissingHandouts logs the info boards that were instructed with a handout that can't be shown.
func warnMissingHandouts(ctx context.Context, sceneID string, changes scenes.Instructions) {
	for target := range changes.Screens {
		screen := changes.Screens[target]
		if screen.InfoBoard != nil && screen.Handout != "" && screen.InfoBoard.Handout == nil {
			SceneLogger.From(ctx, "sceneId", sceneID, "target", target, "entryId", screen.Handout).
				Warn("handout not shown", "error", ErrHandoutNotFound)
		}
	}
}
