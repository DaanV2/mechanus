package journals

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
)

// ErrNotNoteAuthor is returned when someone who may not change or delete a note tries to.
var ErrNotNoteAuthor = errors.New("only the author of the note can do this")

// Access decides who may see and change what of a journal. GMs see everything, members of the campaign the entries that
// aren't hidden, with the shared notes and their own.
type Access struct {
	journals  *Service
	campaigns *campaigns.Service
}

// NewAccess creates a new Access.
func NewAccess(journalService *Service, campaignService *campaigns.Service) *Access {
	return &Access{journals: journalService, campaigns: campaignService}
}

// Journal returns what the caller may see of the journal of a campaign. It returns [campaigns.ErrNotFound] when they
// can't see the campaign.
func (a *Access) Journal(ctx context.Context, caller campaigns.Caller, campaignID string) (*Journal, error) {
	campaign, err := a.campaigns.Visible(ctx, caller, campaignID)
	if err != nil {
		return nil, err
	}
	journal, err := a.journals.Get(ctx, campaign.ID)
	if err != nil {
		return nil, fmt.Errorf("reading the journal of campaign %q: %w", campaign.ID, err)
	}

	journal.Entries = slices.DeleteFunc(journal.Entries, func(e *models.JournalEntry) bool { return !canSeeEntry(caller, e) })
	for id, notes := range journal.Notes {
		journal.Notes[id] = VisibleNotes(caller, notes)
	}

	return journal, nil
}

// Entry looks up an entry the caller may see. Any other returns [campaigns.ErrNotFound], so ids can't be probed.
func (a *Access) Entry(ctx context.Context, caller campaigns.Caller, id string) (*models.JournalEntry, error) {
	if id == "" {
		return nil, campaigns.ErrMissingID
	}
	entry, err := a.journals.Entry(ctx, id)
	if err != nil {
		if persistence.IsNotExist(err) {
			return nil, campaigns.ErrNotFound
		}

		return nil, fmt.Errorf("retrieving entry %q: %w", id, err)
	}
	if _, err := a.campaigns.Visible(ctx, caller, entry.CampaignID); err != nil {
		return nil, err
	}
	if !canSeeEntry(caller, entry) {
		return nil, campaigns.ErrNotFound
	}

	return entry, nil
}

// EditableNote looks up a note the caller may change, with its entry. It returns [ErrNotNoteAuthor] when they can see
// it, but not change it.
func (a *Access) EditableNote(ctx context.Context, caller campaigns.Caller, id string) (*models.JournalEntry, *models.JournalNote, error) {
	return a.noteWhere(ctx, caller, id, CanEditNote)
}

// DeletableNote looks up a note the caller may delete, with its entry. It returns [ErrNotNoteAuthor] when they can see
// it, but not delete it.
func (a *Access) DeletableNote(ctx context.Context, caller campaigns.Caller, id string) (*models.JournalEntry, *models.JournalNote, error) {
	return a.noteWhere(ctx, caller, id, CanDeleteNote)
}

// noteWhere looks up a note the caller can see and is allowed to do something with.
func (a *Access) noteWhere(ctx context.Context, caller campaigns.Caller, id string, allowed func(campaigns.Caller, *models.JournalNote) bool) (*models.JournalEntry, *models.JournalNote, error) {
	if id == "" {
		return nil, nil, campaigns.ErrMissingID
	}
	note, err := a.journals.Note(ctx, id)
	if err != nil {
		if persistence.IsNotExist(err) {
			return nil, nil, campaigns.ErrNotFound
		}

		return nil, nil, fmt.Errorf("retrieving note %q: %w", id, err)
	}
	entry, err := a.Entry(ctx, caller, note.EntryID)
	if err != nil {
		return nil, nil, err
	}
	if !canSeeNote(caller, note) {
		return nil, nil, campaigns.ErrNotFound
	}
	if !allowed(caller, note) {
		return nil, nil, ErrNotNoteAuthor
	}

	return entry, note, nil
}

// VisibleNotes returns the notes the caller may see, of an entry they may see.
func VisibleNotes(caller campaigns.Caller, notes []*models.JournalNote) []*models.JournalNote {
	result := make([]*models.JournalNote, 0, len(notes))
	for _, note := range notes {
		if canSeeNote(caller, note) {
			result = append(result, note)
		}
	}

	return result
}

// CanEditNote tells whenever the caller may change the note: only its author, not even a GM.
func CanEditNote(caller campaigns.Caller, note *models.JournalNote) bool {
	return note.AuthorID == caller.UserID
}

// CanDeleteNote tells whenever the caller may delete the note: its author, GMs and admins.
func CanDeleteNote(caller campaigns.Caller, note *models.JournalNote) bool {
	return caller.GM || note.AuthorID == caller.UserID
}

func canSeeEntry(caller campaigns.Caller, entry *models.JournalEntry) bool {
	return caller.GM || !entry.Hidden
}

func canSeeNote(caller campaigns.Caller, note *models.JournalNote) bool {
	return caller.GM || note.Shared || note.AuthorID == caller.UserID
}
