package repositories

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
)

// APITokenRepository stores the API tokens.
type APITokenRepository struct {
	db *persistence.DB
}

// NewAPITokenRepository creates a new APITokenRepository.
func NewAPITokenRepository(db *persistence.DB) *APITokenRepository {
	return &APITokenRepository{db: db}
}

// Create stores a new token, keeping the ID it was given.
func (r *APITokenRepository) Create(ctx context.Context, token *models.APIToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

// Update saves the changes of a token.
func (r *APITokenRepository) Update(ctx context.Context, token *models.APIToken) error {
	return r.db.WithContext(ctx).Save(token).Error
}

// Get returns the token with the ID.
func (r *APITokenRepository) Get(ctx context.Context, id string) (*models.APIToken, error) {
	var result models.APIToken
	if err := r.db.WithContext(ctx).First(&result, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &result, nil
}

// List returns every token, oldest first.
func (r *APITokenRepository) List(ctx context.Context) ([]models.APIToken, error) {
	var result []models.APIToken
	err := r.db.WithContext(ctx).Order("created_at").Find(&result).Error

	return result, err
}

// Delete removes the token with the ID.
func (r *APITokenRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.APIToken{}, "id = ?", id).Error
}
