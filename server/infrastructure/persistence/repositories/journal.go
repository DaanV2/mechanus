package repositories

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"gorm.io/gorm"
)

const (
	JournalLogger logging.Prefixed = "journal"
)

// JournalRepository provides database operations for the journal entries and their notes.
type JournalRepository struct {
	db *persistence.DB
}

// NewJournalRepository creates a new journal repository with the provided database.
func NewJournalRepository(db *persistence.DB) *JournalRepository {
	return &JournalRepository{db: db}
}

// ListEntries returns the entries of a campaign, oldest first.
func (repo *JournalRepository) ListEntries(ctx context.Context, campaignID string) ([]*models.JournalEntry, error) {
	JournalLogger.From(ctx, "campaignId", campaignID).Debug("listing journal entries")

	var entries []*models.JournalEntry
	err := repo.db.WithContext(ctx).Order("created_at, id").Find(&entries, "campaign_id = ?", campaignID).Error

	return entries, err
}

// ListVisibleEntries returns the entries of a campaign that are not hidden, oldest first. A deleted campaign
// has none.
func (repo *JournalRepository) ListVisibleEntries(ctx context.Context, campaignID string) ([]*models.JournalEntry, error) {
	var entries []*models.JournalEntry
	err := repo.db.WithContext(ctx).
		Joins("JOIN campaigns ON campaigns.id = journal_entries.campaign_id AND campaigns.deleted_at IS NULL").
		Order("journal_entries.created_at, journal_entries.id").
		Find(&entries, "journal_entries.campaign_id = ? AND journal_entries.hidden = ?", campaignID, false).Error

	return entries, err
}

// ListNotes returns the notes of the given entries, oldest first.
func (repo *JournalRepository) ListNotes(ctx context.Context, entryIDs []string) ([]*models.JournalNote, error) {
	if len(entryIDs) == 0 {
		return nil, nil
	}

	var notes []*models.JournalNote
	err := repo.db.WithContext(ctx).Order("created_at, id").Find(&notes, "entry_id IN ?", entryIDs).Error

	return notes, err
}

// UserNames returns the names of the users by their ID, deleted users included.
func (repo *JournalRepository) UserNames(ctx context.Context, ids []string) (map[string]string, error) {
	names := make(map[string]string, len(ids))
	if len(ids) == 0 {
		return names, nil
	}

	var users []*models.User
	if err := repo.db.WithContext(ctx).Unscoped().Select("id", "username").Find(&users, "id IN ?", ids).Error; err != nil {
		return nil, err
	}
	for _, u := range users {
		names[u.ID] = u.Username
	}

	return names, nil
}

// GetEntry looks up the entry by the given id.
func (repo *JournalRepository) GetEntry(ctx context.Context, id string) (*models.JournalEntry, error) {
	var entry models.JournalEntry
	if err := repo.db.WithContext(ctx).First(&entry, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &entry, nil
}

// CreateEntry stores a new entry, setting its ID.
func (repo *JournalRepository) CreateEntry(ctx context.Context, entry *models.JournalEntry) error {
	return repo.db.WithContext(ctx).Create(entry).Error
}

// UpdateEntry saves the title, text and image of the entry, also when they are emptied.
func (repo *JournalRepository) UpdateEntry(ctx context.Context, entry *models.JournalEntry) error {
	return updateOne(repo.db.WithContext(ctx).Model(&models.JournalEntry{}).Where("id = ?", entry.ID).
		Updates(map[string]any{"title": entry.Title, "text": entry.Text, "image": entry.Image}))
}

// SetEntryHidden hides or unhides the entry.
func (repo *JournalRepository) SetEntryHidden(ctx context.Context, id string, hidden bool) error {
	return updateOne(repo.db.WithContext(ctx).Model(&models.JournalEntry{}).Where("id = ?", id).
		Updates(map[string]any{"hidden": hidden}))
}

// DeleteEntry soft deletes the entry and its notes.
func (repo *JournalRepository) DeleteEntry(ctx context.Context, id string) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.JournalNote{}, "entry_id = ?", id).Error; err != nil {
			return err
		}

		return updateOne(tx.Delete(&models.JournalEntry{}, "id = ?", id))
	})
}

// GetNote looks up the note by the given id.
func (repo *JournalRepository) GetNote(ctx context.Context, id string) (*models.JournalNote, error) {
	var note models.JournalNote
	if err := repo.db.WithContext(ctx).First(&note, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &note, nil
}

// CreateNote stores a new note, setting its ID.
func (repo *JournalRepository) CreateNote(ctx context.Context, note *models.JournalNote) error {
	return repo.db.WithContext(ctx).Create(note).Error
}

// UpdateNote saves the text of the note and whether it is shared.
func (repo *JournalRepository) UpdateNote(ctx context.Context, note *models.JournalNote) error {
	return updateOne(repo.db.WithContext(ctx).Model(&models.JournalNote{}).Where("id = ?", note.ID).
		Updates(map[string]any{"text": note.Text, "shared": note.Shared}))
}

// DeleteNote soft deletes the note.
func (repo *JournalRepository) DeleteNote(ctx context.Context, id string) error {
	return updateOne(repo.db.WithContext(ctx).Delete(&models.JournalNote{}, "id = ?", id))
}

// updateOne turns a change that hit no row into a not found error.
func updateOne(tx *gorm.DB) error {
	if tx.Error == nil && tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return tx.Error
}
