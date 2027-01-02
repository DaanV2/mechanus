package journals

import (
	"context"
	"fmt"
	"slices"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/engine/scenes"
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
	repo   *repositories.JournalRepository
	users  *repositories.UserRepository
	events *appevents.JournalEvents
}

// Journal is the content of a campaign's journal.
type Journal struct {
	Entries []*models.JournalEntry
	Notes   map[string][]*models.JournalNote // By entry ID
	Authors map[string]string                // Names of the note authors by user ID
}

var _ Reader = &Service{}

// NewService creates a new Service.
func NewService(repo *repositories.JournalRepository, users *repositories.UserRepository, events *appevents.JournalEvents) *Service {
	return &Service{repo: repo, users: users, events: events}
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

// changed calls the [appevents.JournalEvents.AfterChange] hooks when a change of an entry succeeded, and returns its error.
func (s *Service) changed(ctx context.Context, campaignID string, err error) error {
	if err == nil {
		s.events.AfterChange.Call(ctx, campaignID)
	}

	return err
}

// edited is [Service.changed] for a change of the given entry, and tells what was done to it.
func (s *Service) edited(ctx context.Context, entry *models.JournalEntry, action appevents.EditAction, err error) error {
	if err == nil {
		s.events.AfterEdit.Call(ctx, appevents.Edit{CampaignID: entry.CampaignID, ID: entry.ID, Name: entry.Title, Action: action})
	}

	return s.changed(ctx, entry.CampaignID, err)
}

// notesChanged is [Service.changed] for a change of a note.
func (s *Service) notesChanged(ctx context.Context, campaignID string, err error) error {
	if err == nil {
		s.events.AfterNotesChange.Call(ctx, campaignID)
	}

	return err
}

// Get returns the whole journal of a campaign, see [Access.Journal] for what of it a user may see.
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
	if err := checkEntry(entry); err != nil {
		return err
	}

	err := s.repo.CreateEntry(ctx, entry)

	// After the create, which gives the entry its ID
	return s.edited(ctx, entry, appevents.Created, err)
}

// UpdateEntry saves the title, text and image of an entry.
func (s *Service) UpdateEntry(ctx context.Context, entry *models.JournalEntry) error {
	if err := checkEntry(entry); err != nil {
		return err
	}

	return s.edited(ctx, entry, appevents.Updated, s.repo.UpdateEntry(ctx, entry))
}

// SetEntryHidden hides or unhides an entry.
func (s *Service) SetEntryHidden(ctx context.Context, entry *models.JournalEntry, hidden bool) error {
	action := appevents.Unhidden
	if hidden {
		action = appevents.Hidden
	}

	return s.edited(ctx, entry, action, s.repo.SetEntryHidden(ctx, entry.ID, hidden))
}

// DeleteEntry removes an entry and its notes.
func (s *Service) DeleteEntry(ctx context.Context, entry *models.JournalEntry) error {
	return s.edited(ctx, entry, appevents.Deleted, s.repo.DeleteEntry(ctx, entry.ID))
}

// Note returns the note, the error of an unknown one is the not found of the database.
func (s *Service) Note(ctx context.Context, id string) (*models.JournalNote, error) {
	return s.repo.GetNote(ctx, id)
}

// CreateNote stores a new note on the entry.
func (s *Service) CreateNote(ctx context.Context, entry *models.JournalEntry, note *models.JournalNote) error {
	if err := checkNote(note); err != nil {
		return err
	}
	note.EntryID = entry.ID

	return s.notesChanged(ctx, entry.CampaignID, s.repo.CreateNote(ctx, note))
}

// UpdateNote saves the text of a note on the entry, and whether it is shared.
func (s *Service) UpdateNote(ctx context.Context, entry *models.JournalEntry, note *models.JournalNote) error {
	if err := checkNote(note); err != nil {
		return err
	}

	return s.notesChanged(ctx, entry.CampaignID, s.repo.UpdateNote(ctx, note))
}

// DeleteNote removes a note from the entry.
func (s *Service) DeleteNote(ctx context.Context, entry *models.JournalEntry, id string) error {
	return s.notesChanged(ctx, entry.CampaignID, s.repo.DeleteNote(ctx, id))
}

// checkEntry applies [EntryContent] to what is about to be stored.
func checkEntry(entry *models.JournalEntry) error {
	title, err := EntryContent(entry.Title, entry.Text)
	if err == nil {
		entry.Title = title
	}

	return err
}

// checkNote applies [NoteText] to what is about to be stored.
func checkNote(note *models.JournalNote) error {
	text, err := NoteText(note.Text)
	if err == nil {
		note.Text = text
	}

	return err
}
