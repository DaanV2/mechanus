package application

import (
	"context"

	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
)

// CharacterService manages the characters of the campaigns.
type CharacterService struct {
	repo *repositories.CharacterRepository
}

// NewCharacterService creates a new CharacterService.
func NewCharacterService(repo *repositories.CharacterRepository) *CharacterService {
	return &CharacterService{repo: repo}
}

// Get returns the character, the error of an unknown one is the not found of the database.
func (s *CharacterService) Get(ctx context.Context, id string) (*models.Character, error) {
	return s.repo.Get(ctx, id)
}

// List returns the characters of a campaign, or of every campaign when campaignID is empty.
func (s *CharacterService) List(ctx context.Context, campaignID string) ([]*models.Character, error) {
	return s.repo.List(ctx, campaignID)
}

// Create stores a new character.
func (s *CharacterService) Create(ctx context.Context, character *models.Character) error {
	return s.repo.Create(ctx, character)
}

// Rename changes the name of a character.
func (s *CharacterService) Rename(ctx context.Context, id, name string) error {
	return s.repo.Rename(ctx, id, name)
}

// Delete removes a character.
func (s *CharacterService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
