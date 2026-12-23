package application

import (
	"context"

	scenes0 "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/events"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
)

// CharacterService manages the characters of the campaigns.
type CharacterService struct {
	repo          *repositories.CharacterRepository
	onTokenChange events.Hooks[string] // Called with the character ID
}

var _ scenes0.CharacterLookReader = &CharacterService{}

// OnTokenChange registers a function called with the character ID after the token of a character changed, or the
// character was deleted. Register while wiring the application, before it serves requests.
func (s *CharacterService) OnTokenChange(f events.Hookfn[string]) events.Subscription {
	return s.onTokenChange.Register(f)
}

// CharacterLooks implements [CharacterLookReader].
func (s *CharacterService) CharacterLooks(ctx context.Context, id string) ([]scenes.Look, error) {
	character, err := s.repo.Get(ctx, id)
	if persistence.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return character.Looks, nil
}

// SetLooks replaces the looks of a character's token, none removes the token.
func (s *CharacterService) SetLooks(ctx context.Context, id string, looks []scenes.Look) error {
	return s.changed(ctx, id, s.repo.SetLooks(ctx, id, looks))
}

// changed calls the [CharacterService.OnTokenChange] hooks when a change of a token succeeded, and returns its error.
func (s *CharacterService) changed(ctx context.Context, id string, err error) error {
	if err == nil {
		s.onTokenChange.Call(ctx, id)
	}

	return err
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
	return s.changed(ctx, id, s.repo.Delete(ctx, id))
}
