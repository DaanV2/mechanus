package journals

import (
	"context"
	"fmt"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/events"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
)

// Reader reads what info boards may show of a campaign's journal.
type Reader interface {
	// VisibleEntries returns the entries of a campaign that are not hidden, oldest first. None for a campaign
	// that doesn't exist.
	VisibleEntries(ctx context.Context, campaignID string) ([]scenes.JournalEntry, error)
}

// Service manages the journals of the campaigns.
type Service struct {
	repo     *repositories.JournalRepository
	users    *repositories.UserRepository
	onChange events.Hooks[string] // Called with the campaign ID

	onNotesChange events.Hooks[string] // Called with the campaign ID
}

// Journal is the content of a campaign's journal.
type Journal struct {
	Entries []*models.JournalEntry
	Notes   map[string][]*models.JournalNote // By entry ID
	Authors map[string]string                // Names of the note authors by user ID
}

var _ Reader = &Service{}

// NewService creates a new Service.
func NewService(repo *repositories.JournalRepository, users *repositories.UserRepository) *Service {
	return &Service{repo: repo, users: users}
}

// OnChange registers a function called with the campaign ID after the entries of its journal changed. Register while
// wiring the application, before it serves requests.
func (s *Service) OnChange(f events.Hookfn[string]) events.Subscription {
	return s.onChange.Register(f)
}

// OnNotesChange registers a function called with the campaign ID after a note in its journal was written, changed or
// deleted, also a private one. Notes are not shown on devices, so they are not part of [Service.OnChange]. Register
// while wiring the application, before it serves requests.
func (s *Service) OnNotesChange(f events.Hookfn[string]) events.Subscription {
	return s.onNotesChange.Register(f)
}

// VisibleEntries implements [Reader].
func (s *Service) VisibleEntries(ctx context.Context, campaignID string) ([]scenes.JournalEntry, error) {
	entries, err := s.repo.ListVisibleEntries(ctx, campaignID)
	if err != nil {
		return nil, err
	}

	result := make([]scenes.JournalEntry, 0, len(entries))
	for _, e := range entries {
		result = append(result, scenes.JournalEntry{ID: e.ID, Title: e.Title, Text: e.Text, Image: e.Image})
	}

	return result, nil
}

// changed calls the [Service.OnChange] hooks when a change of an entry succeeded, and returns its error.
func (s *Service) changed(ctx context.Context, campaignID string, err error) error {
	if err == nil {
		s.onChange.Call(ctx, campaignID)
	}

	return err
}

// notesChanged is [Service.changed] for a change of a note.
func (s *Service) notesChanged(ctx context.Context, campaignID string, err error) error {
	if err == nil {
		s.onNotesChange.Call(ctx, campaignID)
	}

	return err
}

// Get returns the whole journal of a campaign, what of it a user may see is up to the caller.
func (s *Service) Get(ctx context.Context, campaignID string) (*Journal, error) {
	entries, err := s.repo.ListEntries(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("listing entries: %w", err)
	}

	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.ID)
	}
	notes, err := s.repo.ListNotes(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("listing notes: %w", err)
	}

	journal := &Journal{Entries: entries, Notes: map[string][]*models.JournalNote{}}
	var authors []string
	for _, n := range notes {
		journal.Notes[n.EntryID] = append(journal.Notes[n.EntryID], n)
		if !slices.Contains(authors, n.AuthorID) {
			authors = append(authors, n.AuthorID)
		}
	}
	journal.Authors, err = s.users.Names(ctx, authors)
	if err != nil {
		return nil, fmt.Errorf("looking up authors: %w", err)
	}

	return journal, nil
}

// Entry returns the entry, the error of an unknown one is the not found of the database.
func (s *Service) Entry(ctx context.Context, id string) (*models.JournalEntry, error) {
	return s.repo.GetEntry(ctx, id)
}

// Notes returns the notes of an entry, oldest first.
func (s *Service) Notes(ctx context.Context, entryID string) ([]*models.JournalNote, error) {
	return s.repo.ListNotes(ctx, []string{entryID})
}

// AuthorNames returns the names of the users by their ID.
func (s *Service) AuthorNames(ctx context.Context, ids []string) (map[string]string, error) {
	return s.users.Names(ctx, ids)
}

// CreateEntry stores a new entry.
func (s *Service) CreateEntry(ctx context.Context, entry *models.JournalEntry) error {
	return s.changed(ctx, entry.CampaignID, s.repo.CreateEntry(ctx, entry))
}

// UpdateEntry saves the title, text and image of an entry.
func (s *Service) UpdateEntry(ctx context.Context, entry *models.JournalEntry) error {
	return s.changed(ctx, entry.CampaignID, s.repo.UpdateEntry(ctx, entry))
}

// SetEntryHidden hides or unhides an entry.
func (s *Service) SetEntryHidden(ctx context.Context, entry *models.JournalEntry, hidden bool) error {
	return s.changed(ctx, entry.CampaignID, s.repo.SetEntryHidden(ctx, entry.ID, hidden))
}

// DeleteEntry removes an entry and its notes.
func (s *Service) DeleteEntry(ctx context.Context, entry *models.JournalEntry) error {
	return s.changed(ctx, entry.CampaignID, s.repo.DeleteEntry(ctx, entry.ID))
}

// Note returns the note, the error of an unknown one is the not found of the database.
func (s *Service) Note(ctx context.Context, id string) (*models.JournalNote, error) {
	return s.repo.GetNote(ctx, id)
}

// CreateNote stores a new note on the entry.
func (s *Service) CreateNote(ctx context.Context, entry *models.JournalEntry, note *models.JournalNote) error {
	note.EntryID = entry.ID

	return s.notesChanged(ctx, entry.CampaignID, s.repo.CreateNote(ctx, note))
}

// UpdateNote saves the text of a note on the entry, and whether it is shared.
func (s *Service) UpdateNote(ctx context.Context, entry *models.JournalEntry, note *models.JournalNote) error {
	return s.notesChanged(ctx, entry.CampaignID, s.repo.UpdateNote(ctx, note))
}

// DeleteNote removes a note from the entry.
func (s *Service) DeleteNote(ctx context.Context, entry *models.JournalEntry, id string) error {
	return s.notesChanged(ctx, entry.CampaignID, s.repo.DeleteNote(ctx, id))
}
