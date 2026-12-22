package application

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel/trace"
)

// ErrHandoutNotFound is returned when the handout to show is not a visible entry of the journal of the active
// campaign being played. It doesn't tell a hidden entry from one that doesn't exist.
var ErrHandoutNotFound = errors.New("no visible journal entry of the campaign being played with that id")

// JournalReader reads what info boards may show of a campaign's journal.
type JournalReader interface {
	// VisibleEntries returns the entries of a campaign that are not hidden, oldest first. None for a campaign
	// that doesn't exist.
	VisibleEntries(ctx context.Context, campaignID string) ([]scenes.JournalEntry, error)
}

// ActiveInfoBoard is what the info boards of the active scene show.
type ActiveInfoBoard struct {
	CampaignID string
	Handouts   []string // IDs of the entries shown as handout, targets can differ
}

// SetJournal registers where the content of info boards comes from. Without it they are empty.
func (s *SceneService) SetJournal(journal JournalReader) {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.journal = journal
}

// JournalChanged implements [JournalListener]: the info boards of the active scene are re-instructed when they
// show the journal of that campaign. The change of the journal did happen, so failures are only logged.
func (s *SceneService) JournalChanged(ctx context.Context, campaignID string) {
	// The screens are brought up to date also when whoever made the change went away
	ctx, span := startSpan(context.WithoutCancel(ctx), "scenes.RefreshInfoBoards")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil || s.campaignID != campaignID {
		return
	}
	logger := SceneLogger.From(ctx, "sceneId", s.active.ID(), "campaignId", campaignID)
	prev, err := s.instructions(s.active)
	if err != nil {
		xtrace.Fail(span, err)
		logger.Error("could not refresh the info boards", "error", err)

		return
	}
	s.board = s.readBoard(ctx, campaignID)
	if _, err := s.transition(ctx, s.active.Ref(), prev, s.active); err != nil {
		xtrace.Fail(span, err)
		logger.Warn("not every info board could be refreshed", "error", err)
	}
}

// ShowHandout shows the journal entry on the info boards of the active scene, or none with an empty ID. It
// replaces the handout of the scene file until the variant is switched.
func (s *SceneService) ShowHandout(ctx context.Context, entryID string) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.ShowHandout")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return nil, ErrNoActiveScene
	}
	prev, err := s.instructions(s.active)
	if err != nil {
		return nil, err
	}

	// Checked against the journal as it is now, not as the boards last showed it
	board, err := s.visibleEntries(ctx, s.campaignID)
	if err != nil {
		xtrace.Fail(span, err)

		return nil, err
	}
	if entryID != "" && !slices.ContainsFunc(board, func(e scenes.JournalEntry) bool { return e.ID == entryID }) {
		return nil, fmt.Errorf("entry %q: %w", entryID, ErrHandoutNotFound)
	}
	s.board = board
	s.active.State.Handout = &entryID

	return s.transition(ctx, s.active.Ref(), prev, s.active)
}

// ActiveInfoBoard returns what the info boards of the active scene show, nil when it has none.
func (s *SceneService) ActiveInfoBoard() *ActiveInfoBoard {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return nil
	}
	ins, err := s.instructions(s.active)
	if err != nil {
		return nil
	}

	var result *ActiveInfoBoard
	for _, target := range slices.Sorted(maps.Keys(ins.Screens)) {
		board := ins.Screens[target].InfoBoard
		if board == nil {
			continue
		}
		if result == nil {
			result = &ActiveInfoBoard{CampaignID: s.campaignID}
		}
		if board.Handout != nil && !slices.Contains(result.Handouts, board.Handout.ID) {
			result.Handouts = append(result.Handouts, board.Handout.ID)
		}
	}

	return result
}

// instructions returns the instructions of the scene, with the content of the info boards and the art of
// character tokens filled in.
func (s *SceneService) instructions(scene *scenes.Scene) (scenes.Instructions, error) {
	ins, err := scene.Instructions()
	if err != nil {
		return ins, err
	}
	for target := range ins.Screens {
		screen := ins.Screens[target]
		dressCharacters(screen.Entities, s.looks)
		if screen.View == scenes.ViewBattleMap {
			ruler := s.ruler
			screen.Ruler = &ruler
			ins.Screens[target] = screen
		}
		if screen.View == scenes.ViewInfoBoard {
			screen.InfoBoard = scenes.NewInfoBoard(s.board, screen.Handout)
			ins.Screens[target] = screen
		}
	}

	return ins, nil
}

// visibleEntries reads the journal for the info boards, none without a campaign.
func (s *SceneService) visibleEntries(ctx context.Context, campaignID string) ([]scenes.JournalEntry, error) {
	if s.journal == nil || campaignID == "" {
		return nil, nil
	}

	entries, err := s.journal.VisibleEntries(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("reading the journal of campaign %q: %w", campaignID, err)
	}

	return entries, nil
}

// readBoard is [SceneService.visibleEntries] where a change can't be refused. When the journal can't be read
// the boards are emptied: what they showed may have been hidden since.
func (s *SceneService) readBoard(ctx context.Context, campaignID string) []scenes.JournalEntry {
	entries, err := s.visibleEntries(ctx, campaignID)
	if err != nil {
		xtrace.Fail(trace.SpanFromContext(ctx), err)
		SceneLogger.From(ctx, "campaignId", campaignID).Error("info boards are empty, the journal can't be read", "error", err)
	}

	return entries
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
