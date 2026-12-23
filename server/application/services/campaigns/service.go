package campaigns

import (
	"context"
	"errors"
	"fmt"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/events"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xslices"
)

var (
	// ErrCannotRemoveOwner is returned when the owner of a campaign is removed from it.
	ErrCannotRemoveOwner = errors.New("the owner of a campaign cannot be removed from it")
)

// Service provides operations for managing campaigns in the application.
type Service struct {
	repo *repositories.CampaignRepository

	// Called with the campaign ID
	onUpdate      events.Hooks[string]
	onJournalGone events.Hooks[string]
	onDelete      events.Hooks[string]
}

// OnUpdate registers a function called with the campaign ID after a campaign was updated. Register while wiring the
// application, before it serves requests.
func (s *Service) OnUpdate(f events.Hookfn[string]) events.Subscription {
	return s.onUpdate.Register(f)
}

// Ruler implements [RulerReader].
func (s *Service) Ruler(ctx context.Context, campaignId string) (scenes.Ruler, error) {
	campaign, err := s.repo.Get(ctx, campaignId)
	if err != nil {
		return scenes.Ruler{}, fmt.Errorf("reading campaign %q: %w", campaignId, err)
	}

	return scenes.NewRuler(scenes.DiagonalRule(campaign.DiagonalRule), campaign.FeetPerSquare), nil
}

// OnJournalGone registers a function called with the campaign ID when its journal is gone because the campaign was
// deleted, before the [Service.OnDelete] ones. Register while wiring the application, before it serves requests.
func (s *Service) OnJournalGone(f events.Hookfn[string]) events.Subscription {
	return s.onJournalGone.Register(f)
}

// NewService creates a new Service with the provided repository.
func NewService(repo *repositories.CampaignRepository) *Service {
	return &Service{repo: repo}
}

// Create creates a new campaign in the database.
func (s *Service) Create(ctx context.Context, campaign *models.Campaign) error {
	return s.repo.Create(ctx, campaign)
}

// Get retrieves a campaign by its ID, soft deleted campaigns are not found.
func (s *Service) Get(ctx context.Context, campaignId string) (*models.Campaign, error) {
	return s.repo.Get(ctx, campaignId)
}

// List retrieves all campaigns.
func (s *Service) List(ctx context.Context) ([]*models.Campaign, error) {
	return s.repo.List(ctx)
}

// ListForUser retrieves all campaigns the given user is in.
func (s *Service) ListForUser(ctx context.Context, userId string) ([]*models.Campaign, error) {
	return s.repo.ListForUser(ctx, userId)
}

// CreateWithUser creates a new campaign owned by the given user, and adds the user to it.
func (s *Service) CreateWithUser(ctx context.Context, campaign *models.Campaign, user *models.User) error {
	campaign.OwnerID = user.ID
	err := s.Create(ctx, campaign)
	if err != nil {
		return fmt.Errorf("creating campaign: %w", err)
	}

	err = s.AddUsers(ctx, campaign, user)
	if err != nil {
		return fmt.Errorf("adding user to campaign: %w", err)
	}

	return nil
}

// Update saves the name, description and distance settings of the campaign.
func (s *Service) Update(ctx context.Context, campaign *models.Campaign) error {
	if err := s.repo.Update(ctx, campaign); err != nil {
		return err
	}
	s.onUpdate.Call(ctx, campaign.ID)

	return nil
}

// OnDelete registers a function called with the campaign ID after a campaign was deleted, so it can let go of it.
// Register while wiring the application, before it serves requests.
func (s *Service) OnDelete(f events.Hookfn[string]) events.Subscription {
	return s.onDelete.Register(f)
}

// Delete soft deletes the campaign: it disappears from lookups and lists, but stays in the database.
func (s *Service) Delete(ctx context.Context, campaignId string) error {
	if err := s.repo.Delete(ctx, campaignId); err != nil {
		return err
	}
	// The journal first: info boards are emptied while the campaign is still the one being played
	s.onJournalGone.Call(ctx, campaignId)
	s.onDelete.Call(ctx, campaignId)

	return nil
}

// AddUsers adds a user to a campaign and updates the relationships in both objects.
func (s *Service) AddUsers(ctx context.Context, campaign *models.Campaign, user *models.User) error {
	err := s.repo.LinkUser(ctx, campaign, user)
	if err != nil {
		return err
	}

	campaign.Users = xslices.AddIfMissing(campaign.Users, user)
	user.Campaigns = xslices.AddIfMissing(user.Campaigns, campaign)

	return nil
}

// RemoveUser removes a user from a campaign and updates the relationships in both objects.
// The owner of the campaign can't be removed, that returns [ErrCannotRemoveOwner].
func (s *Service) RemoveUser(ctx context.Context, campaign *models.Campaign, user *models.User) error {
	if campaign.OwnerID != "" && campaign.OwnerID == user.ID {
		return ErrCannotRemoveOwner
	}

	err := s.repo.UnlinkUser(ctx, campaign, user)
	if err != nil {
		return err
	}

	campaign.Users = xslices.RemoveID(campaign.Users, user)
	user.Campaigns = xslices.RemoveID(user.Campaigns, campaign)

	return nil
}
