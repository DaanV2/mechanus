package characters

import (
	"context"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
)

// Service manages the characters of the campaigns.
type Service struct {
	repo   *repositories.CharacterRepository
	events *appevents.CharacterEvents
	images scenes.ImageLibrary
}

var (
	_ appscenes.CharacterLookReader  = &Service{}
	_ appscenes.CharacterValueReader = &Service{}
)

// CharacterLooks implements [appscenes.CharacterLookReader].
func (s *Service) CharacterLooks(ctx context.Context, id string) ([]scenes.Look, error) {
	character, err := s.repo.Get(ctx, id)
	if persistence.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return character.Looks, nil
}

// CharacterValues implements [appscenes.CharacterValueReader].
func (s *Service) CharacterValues(ctx context.Context, id string) (scenes.EntityValues, error) {
	character, err := s.repo.Get(ctx, id)
	if persistence.IsNotExist(err) {
		return scenes.EntityValues{}, nil
	}
	if err != nil {
		return scenes.EntityValues{}, err
	}

	return character.Values, nil
}

// ChangeValues changes the bars and conditions of the characters, all or none, and calls the
// [appevents.CharacterEvents.AfterValuesChange] hooks for those that changed. Don't call it while holding a lock that
// those hooks take.
func (s *Service) ChangeValues(ctx context.Context, ids []string, change func(*scenes.EntityValues) (bool, error)) error {
	changed, err := s.repo.UpdateValues(ctx, ids, change)
	if err != nil {
		return err
	}
	for _, id := range changed {
		s.events.AfterValuesChange.Call(ctx, id)
	}

	return nil
}

// SetLooks replaces the looks of a character's token, none removes the token.
func (s *Service) SetLooks(ctx context.Context, id string, looks []scenes.Look) error {
	return s.changed(ctx, id, s.repo.SetLooks(ctx, id, looks))
}

// changed calls the [appevents.CharacterEvents.AfterTokenChange] hooks when a change of a token succeeded, and returns its error.
func (s *Service) changed(ctx context.Context, id string, err error) error {
	if err == nil {
		s.events.AfterTokenChange.Call(ctx, id)
	}

	return err
}

// NewService creates a new Service, images checks the art of tokens.
func NewService(repo *repositories.CharacterRepository, events *appevents.CharacterEvents, images scenes.ImageLibrary) *Service {
	return &Service{repo: repo, events: events, images: images}
}

// Get returns the character, the error of an unknown one is the not found of the database.
func (s *Service) Get(ctx context.Context, id string) (*models.Character, error) {
	return s.repo.Get(ctx, id)
}

// List returns the characters of a campaign, or of every campaign when campaignID is empty.
func (s *Service) List(ctx context.Context, campaignID string) ([]*models.Character, error) {
	return s.repo.List(ctx, campaignID)
}

// ListOwn returns the characters of a player, of a campaign or of every campaign when campaignID is empty. With
// membersOnly it leaves out those of campaigns the player is no longer in.
func (s *Service) ListOwn(ctx context.Context, ownerID, campaignID string, membersOnly bool) ([]*models.Character, error) {
	return s.repo.ListOwn(ctx, ownerID, campaignID, membersOnly)
}

// Create stores a new character.
func (s *Service) Create(ctx context.Context, character *models.Character) error {
	return s.repo.Create(ctx, character)
}

// Rename changes the name of a character.
func (s *Service) Rename(ctx context.Context, id, name string) error {
	return s.repo.Rename(ctx, id, name)
}

// Delete removes a character.
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.changed(ctx, id, s.repo.Delete(ctx, id))
}

// CheckLooks checks the looks a character is about to get, see [scenes.CheckLookArt]. With anyShared every shared
// image can be used, as a GM may, else only the images of the character itself.
func (s *Service) CheckLooks(character *models.Character, looks []scenes.Look, anyShared bool) error {
	within := ""
	if !anyShared {
		within = resources.SharedAssetPrefix + scenes.CharacterImageFolder(character.OwnerID, character.ID) + "/"
	}

	return scenes.CheckLookArt(s.images, looks, character.Looks, within)
}
