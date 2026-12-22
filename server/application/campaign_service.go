package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xslices"
)

var (
	// ErrCannotRemoveOwner is returned when the owner of a campaign is removed from it.
	ErrCannotRemoveOwner = errors.New("the owner of a campaign cannot be removed from it")
)

// CampaignService provides operations for managing campaigns in the application.
type CampaignService struct {
	repo     *repositories.CampaignRepository
	onDelete []func(ctx context.Context, campaignId string)
	listener JournalListener
	onUpdate []func(ctx context.Context, campaignId string)
}

// OnUpdate registers a function called after a campaign was updated. Register while wiring the application, before
// it serves requests.
func (s *CampaignService) OnUpdate(f func(ctx context.Context, campaignId string)) {
	s.onUpdate = append(s.onUpdate, f)
}

// Ruler implements [RulerReader].
func (s *CampaignService) Ruler(ctx context.Context, campaignId string) (scenes.Ruler, error) {
	campaign, err := s.repo.Get(ctx, campaignId)
	if err != nil {
		return scenes.Ruler{}, fmt.Errorf("reading campaign %q: %w", campaignId, err)
	}

	return scenes.NewRuler(scenes.DiagonalRule(campaign.DiagonalRule), campaign.FeetPerSquare), nil
}

// SetJournalListener registers who is told that a campaign's journal is gone, to call before the service is used.
func (s *CampaignService) SetJournalListener(listener JournalListener) {
	s.listener = listener
}

// NewCampaignService creates a new CampaignService with the provided repository.
func NewCampaignService(repo *repositories.CampaignRepository) *CampaignService {
	return &CampaignService{repo: repo}
}

// Create creates a new campaign in the database.
func (s *CampaignService) Create(ctx context.Context, campaign *models.Campaign) error {
	return s.repo.Create(ctx, campaign)
}

// Get retrieves a campaign by its ID, soft deleted campaigns are not found.
func (s *CampaignService) Get(ctx context.Context, campaignId string) (*models.Campaign, error) {
	return s.repo.Get(ctx, campaignId)
}

// List retrieves all campaigns.
func (s *CampaignService) List(ctx context.Context) ([]*models.Campaign, error) {
	return s.repo.List(ctx)
}

// ListForUser retrieves all campaigns the given user is in.
func (s *CampaignService) ListForUser(ctx context.Context, userId string) ([]*models.Campaign, error) {
	return s.repo.ListForUser(ctx, userId)
}

// CreateWithUser creates a new campaign owned by the given user, and adds the user to it.
func (s *CampaignService) CreateWithUser(ctx context.Context, campaign *models.Campaign, user *models.User) error {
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
func (s *CampaignService) Update(ctx context.Context, campaign *models.Campaign) error {
	if err := s.repo.Update(ctx, campaign); err != nil {
		return err
	}
	for _, f := range s.onUpdate {
		f(ctx, campaign.ID)
	}

	return nil
}

// OnDelete registers a function called after a campaign was deleted, so it can let go of it. Register while
// wiring the application, before it serves requests.
func (s *CampaignService) OnDelete(f func(ctx context.Context, campaignId string)) {
	s.onDelete = append(s.onDelete, f)
}

// Delete soft deletes the campaign: it disappears from lookups and lists, but stays in the database.
func (s *CampaignService) Delete(ctx context.Context, campaignId string) error {
	if err := s.repo.Delete(ctx, campaignId); err != nil {
		return err
	}
	// The journal listener first: info boards are emptied while the campaign is still the one being played
	if s.listener != nil {
		s.listener.JournalChanged(ctx, campaignId)
	}
	for _, f := range s.onDelete {
		f(ctx, campaignId)
	}

	return nil
}

// AddUsers adds a user to a campaign and updates the relationships in both objects.
func (s *CampaignService) AddUsers(ctx context.Context, campaign *models.Campaign, user *models.User) error {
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
func (s *CampaignService) RemoveUser(ctx context.Context, campaign *models.Campaign, user *models.User) error {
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
