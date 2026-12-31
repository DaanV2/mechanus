package campaigns

import (
	"context"
	"fmt"
	"slices"

	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xerrors"
)

// Caller is who asks for a campaign or what is in it.
type Caller struct {
	UserID string
	GM     bool // Has the gm role or higher
}

var (
	// ErrMissingID is returned when something is asked for without its id.
	ErrMissingID = fmt.Errorf("missing id: %w", xerrors.ErrNotExist)
	// ErrNotFound is returned for what doesn't exist, and for what the caller may not see.
	ErrNotFound = fmt.Errorf("not found: %w", xerrors.ErrNotExist)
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

// IsMember tells whenever the user is in the campaign.
func IsMember(campaign *models.Campaign, userID string) bool {
	return slices.ContainsFunc(campaign.Users, func(u *models.User) bool {
		return u.ID == userID
	})
}
