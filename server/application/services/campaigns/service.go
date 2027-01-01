package campaigns

import (
	"context"
	"errors"
	"fmt"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/engine/scenes"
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
	repo   *repositories.CampaignRepository
	events *appevents.CampaignEvents
}

// Ruler implements [RulerReader].
func (s *Service) Ruler(ctx context.Context, campaignId string) (scenes.Ruler, error) {
	campaign, err := s.repo.Get(ctx, campaignId)
	if err != nil {
		return scenes.Ruler{}, fmt.Errorf("reading campaign %q: %w", campaignId, err)
	}

	return scenes.NewRuler(scenes.DiagonalRule(campaign.DiagonalRule), campaign.FeetPerSquare), nil
}

// Definitions returns the resource bars and condition tags of the campaign.
func (s *Service) Definitions(ctx context.Context, campaignId string) (scenes.Definitions, error) {
	campaign, err := s.repo.Get(ctx, campaignId)
	if err != nil {
		return scenes.Definitions{}, fmt.Errorf("reading campaign %q: %w", campaignId, err)
	}

	return campaign.Definitions, nil
}

// SetDefinitions replaces the resource bars and condition tags of the campaign, which must have their ids.
func (s *Service) SetDefinitions(ctx context.Context, campaignId string, definitions scenes.Definitions) error {
	if err := definitions.Check(); err != nil {
		return err
	}
	// Read first, only for its name
	campaign, err := s.repo.Get(ctx, campaignId)
	if err != nil {
		return err
	}
	if err := s.repo.SetDefinitions(ctx, campaignId, definitions); err != nil {
		return err
	}
	s.edited(ctx, campaignId, campaignId, campaign.Name, appevents.Updated)
	s.events.AfterUpdate.Call(ctx, campaignId)

	return nil
}

// NewService creates a new Service with the provided repository, that tells the events about changes.
func NewService(repo *repositories.CampaignRepository, events *appevents.CampaignEvents) *Service {
	return &Service{repo: repo, events: events}
}

// Create creates a new campaign in the database.
func (s *Service) Create(ctx context.Context, campaign *models.Campaign) error {
	if err := s.repo.Create(ctx, campaign); err != nil {
		return err
	}
	s.edited(ctx, campaign.ID, campaign.ID, campaign.Name, appevents.Created)

	return nil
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
	s.edited(ctx, campaign.ID, campaign.ID, campaign.Name, appevents.Updated)
	s.events.AfterUpdate.Call(ctx, campaign.ID)

	return nil
}

// Delete soft deletes the campaign: it disappears from lookups and lists, but stays in the database.
func (s *Service) Delete(ctx context.Context, campaignId string) error {
	// Read while it can still be found, only for its name
	name := ""
	if campaign, err := s.repo.Get(ctx, campaignId); err == nil {
		name = campaign.Name
	}
	if err := s.repo.Delete(ctx, campaignId); err != nil {
		return err
	}
	s.edited(ctx, campaignId, campaignId, name, appevents.Deleted)
	s.events.AfterDelete.Call(ctx, campaignId)

	return nil
}

// edited tells what was done to the campaign, see [appevents.CampaignEvents.AfterEdit].
func (s *Service) edited(ctx context.Context, campaignID, id, name string, action appevents.EditAction) {
	s.events.AfterEdit.Call(ctx, appevents.Edit{CampaignID: campaignID, ID: id, Name: name, Action: action})
}

// AddUsers adds a user to a campaign and updates the relationships in both objects.
func (s *Service) AddUsers(ctx context.Context, campaign *models.Campaign, user *models.User) error {
	err := s.repo.LinkUser(ctx, campaign, user)
	if err != nil {
		return err
	}

	campaign.Users = xslices.AddIfMissing(campaign.Users, user)
	user.Campaigns = xslices.AddIfMissing(user.Campaigns, campaign)
	s.edited(ctx, campaign.ID, user.ID, user.Username, appevents.MemberAdded)
	s.events.AfterMembersChange.Call(ctx, campaign.ID)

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
	s.edited(ctx, campaign.ID, user.ID, user.Username, appevents.MemberRemoved)
	s.events.AfterMembersChange.Call(ctx, campaign.ID)

	return nil
}
