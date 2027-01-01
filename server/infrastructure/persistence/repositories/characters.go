package repositories

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"gorm.io/gorm"
)

const (
	CharacterLogger logging.Prefixed = "characters"
)

// CharacterRepository provides database operations for characters.
type CharacterRepository struct {
	db *persistence.DB
}

// NewCharacterRepository creates a new character repository with the provided database.
func NewCharacterRepository(db *persistence.DB) *CharacterRepository {
	return &CharacterRepository{db: db}
}

// Get looks up the character by the given id.
func (repo *CharacterRepository) Get(ctx context.Context, id string) (*models.Character, error) {
	CharacterLogger.From(ctx, "characterId", id).Debug("getting character")

	var character models.Character
	if err := repo.db.WithContext(ctx).First(&character, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &character, nil
}

// List returns the characters of a campaign, or of every campaign when campaignID is empty, ordered by name.
// Characters of deleted campaigns are left out.
func (repo *CharacterRepository) List(ctx context.Context, campaignID string) ([]*models.Character, error) {
	CharacterLogger.From(ctx, "campaignId", campaignID).Debug("listing characters")

	var characters []*models.Character
	err := repo.list(ctx, campaignID).Find(&characters).Error

	return characters, err
}

// ListOwn returns the characters of the player, of a campaign or of every campaign when campaignID is empty,
// ordered by name. Characters of deleted campaigns are left out, and with membersOnly also those of campaigns
// the player is no longer in.
func (repo *CharacterRepository) ListOwn(ctx context.Context, ownerID, campaignID string, membersOnly bool) ([]*models.Character, error) {
	CharacterLogger.From(ctx, "ownerId", ownerID, "campaignId", campaignID).Debug("listing the characters of a player")

	tx := repo.list(ctx, campaignID).Where("characters.owner_id = ?", ownerID)
	if membersOnly {
		tx = tx.Joins("JOIN user_campaigns ON user_campaigns.campaign_id = characters.campaign_id AND user_campaigns.user_id = characters.owner_id")
	}

	var characters []*models.Character
	err := tx.Find(&characters).Error

	return characters, err
}

// list is the query of the characters of a campaign, or of every campaign when campaignID is empty.
func (repo *CharacterRepository) list(ctx context.Context, campaignID string) *gorm.DB {
	tx := repo.db.WithContext(ctx).
		Joins("JOIN campaigns ON campaigns.id = characters.campaign_id AND campaigns.deleted_at IS NULL").
		Order("characters.name, characters.created_at")
	if campaignID != "" {
		tx = tx.Where("characters.campaign_id = ?", campaignID)
	}

	return tx
}

// Create stores a new character, setting its ID.
func (repo *CharacterRepository) Create(ctx context.Context, character *models.Character) error {
	CharacterLogger.From(ctx, "campaignId", character.CampaignID).Debug("creating character")

	return repo.db.WithContext(ctx).Create(character).Error
}

// Rename changes the name of a character.
func (repo *CharacterRepository) Rename(ctx context.Context, id, name string) error {
	CharacterLogger.From(ctx, "characterId", id).Debug("renaming character")

	tx := repo.db.WithContext(ctx).Model(&models.Character{}).Where("id = ?", id).Update("name", name)
	if tx.Error == nil && tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return tx.Error
}

// SetLooks replaces the looks of the character's token.
func (repo *CharacterRepository) SetLooks(ctx context.Context, id string, looks []scenes.Look) error {
	CharacterLogger.From(ctx, "characterId", id).Debug("setting the looks of a character")

	tx := repo.db.WithContext(ctx).Model(&models.Character{}).Where("id = ?", id).
		Select("Looks").Updates(&models.Character{Looks: looks})
	if tx.Error == nil && tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return tx.Error
}

// UpdateValues changes the bars and conditions of the characters in one transaction, so changes made at the same time
// don't overwrite each other. It returns the ids of those that changed. Characters that don't exist are skipped.
func (repo *CharacterRepository) UpdateValues(ctx context.Context, ids []string, change func(*scenes.EntityValues) (bool, error)) ([]string, error) {
	CharacterLogger.From(ctx, "characterIds", ids).Debug("changing the values of characters")

	var changed []string
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		changed = nil
		for _, id := range ids {
			var character models.Character
			// Written first, which locks the row, or on SQLite the database, before it is read
			touched := tx.Model(&models.Character{}).Where("id = ?", id).UpdateColumn("id", id)
			if touched.Error != nil {
				return touched.Error
			}
			if touched.RowsAffected == 0 {
				continue
			}
			if err := tx.First(&character, "id = ?", id).Error; err != nil {
				return err
			}
			values := character.Values.Clone()
			did, err := change(&values)
			if err != nil {
				return err
			}
			if !did {
				continue
			}
			if err := tx.Model(&models.Character{}).Where("id = ?", id).
				Select("Values").Updates(&models.Character{Values: values}).Error; err != nil {
				return err
			}
			changed = append(changed, id)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return changed, nil
}

// Delete soft deletes the character.
func (repo *CharacterRepository) Delete(ctx context.Context, id string) error {
	CharacterLogger.From(ctx, "characterId", id).Debug("deleting character")

	tx := repo.db.WithContext(ctx).Delete(&models.Character{}, "id = ?", id)
	if tx.Error == nil && tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return tx.Error
}
