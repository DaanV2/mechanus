package campaigns

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xerrors"
)

// Who may do what with a campaign:
//   - GMs, admins and members can see a campaign and its players, everyone else gets "not found"
//   - GMs, admins and the owner (the user who created it) can edit it, add / remove players and delete it
//   - players can remove themselves (leave the campaign), except the owner, who can't be removed at all

// Caller is who asks for something.
type Caller struct {
	UserID string
	GM     bool // Has the gm role or higher
}

// NewCaller returns the caller that is the user with these roles.
func NewCaller(userID string, granted roles.RoleContainer) Caller {
	return Caller{UserID: userID, GM: roles.GrantsHasRole(granted, roles.GM)}
}

var (
	// ErrMissingID is returned when something is asked for without its id.
	ErrMissingID = fmt.Errorf("missing id: %w", xerrors.ErrNotExist)
	// ErrNotFound is returned for what doesn't exist, and for what the caller may not see.
	ErrNotFound = fmt.Errorf("not found: %w", xerrors.ErrNotExist)
	// ErrNotOwner is returned when a member tries to manage a campaign they don't own.
	ErrNotOwner = errors.New("only the owner of the campaign, a GM or an admin can do this")
	// ErrNotDeleter is returned when someone who may not delete a campaign tries to.
	ErrNotDeleter = errors.New("only the owner of the campaign, a GM or an admin can delete it")
	// ErrPlayerNotFound is returned when the user to add or remove doesn't exist or isn't a player.
	ErrPlayerNotFound = errors.New("player not found")
)

// Visible looks up the campaign. It returns [ErrNotFound] when the campaign doesn't exist, or when the caller is
// neither a GM, an admin nor a member, so campaign ids can't be probed.
func (s *Service) Visible(ctx context.Context, caller Caller, id string) (*models.Campaign, error) {
	if id == "" {
		return nil, ErrMissingID
	}

	campaign, err := s.Get(ctx, id)
	if err != nil {
		if persistence.IsNotExist(err) {
			return nil, ErrNotFound
		}

		return nil, fmt.Errorf("retrieving campaign %q: %w", id, err)
	}

	if !caller.GM && !IsMember(campaign, caller.UserID) {
		return nil, ErrNotFound
	}

	return campaign, nil
}

// ListVisible returns the campaigns the caller may see: every campaign for GMs and admins, else those they are in.
func (s *Service) ListVisible(ctx context.Context, caller Caller) ([]*models.Campaign, error) {
	if caller.GM {
		return s.List(ctx)
	}

	return s.ListForUser(ctx, caller.UserID)
}

// Manageable looks up a campaign the caller may manage, see [Service.Visible]. It returns [ErrNotOwner] when the caller
// can see it, but not manage it.
func (s *Service) Manageable(ctx context.Context, caller Caller, id string) (*models.Campaign, error) {
	campaign, err := s.Visible(ctx, caller, id)
	if err != nil {
		return nil, err
	}
	if !CanManage(caller, campaign) {
		return nil, ErrNotOwner
	}

	return campaign, nil
}

// Deletable looks up a campaign the caller may delete, see [Service.Visible]. It returns [ErrNotDeleter] when the caller
// can see it, but not delete it.
func (s *Service) Deletable(ctx context.Context, caller Caller, id string) (*models.Campaign, error) {
	campaign, err := s.Visible(ctx, caller, id)
	if err != nil {
		return nil, err
	}
	if !CanDelete(caller, campaign) {
		return nil, ErrNotDeleter
	}

	return campaign, nil
}

// RemovablePlayer looks up a campaign, and the player of it that the caller wants to remove. Players may leave
// themselves, for others it returns [ErrNotOwner] when the caller can't manage the campaign. Who isn't a player returns
// [ErrPlayerNotFound]. That the owner has to stay is up to [Service.RemoveUser].
func (s *Service) RemovablePlayer(ctx context.Context, caller Caller, id, playerID string) (*models.Campaign, *models.User, error) {
	campaign, err := s.Visible(ctx, caller, id)
	if err != nil {
		return nil, nil, err
	}
	if playerID != caller.UserID && !CanManage(caller, campaign) {
		return nil, nil, ErrNotOwner
	}

	idx := slices.IndexFunc(campaign.Users, func(u *models.User) bool { return u.ID == playerID })
	if idx < 0 {
		return nil, nil, ErrPlayerNotFound
	}

	return campaign, campaign.Users[idx], nil
}

// CanManage tells whenever the caller may edit the campaign and manage its players: GMs, admins and the owner.
func CanManage(caller Caller, campaign *models.Campaign) bool {
	return caller.GM || (campaign.OwnerID != "" && campaign.OwnerID == caller.UserID)
}

// CanDelete tells whenever the caller may delete the campaign: everyone who can manage it.
func CanDelete(caller Caller, campaign *models.Campaign) bool {
	return CanManage(caller, campaign)
}

// IsMember tells whenever the user is in the campaign.
func IsMember(campaign *models.Campaign, userID string) bool {
	return slices.ContainsFunc(campaign.Users, func(u *models.User) bool {
		return u.ID == userID
	})
}
