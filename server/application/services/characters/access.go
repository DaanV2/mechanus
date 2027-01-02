package characters

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
)

var (
	// ErrNotOwner is returned when someone else than its player or a GM changes a character.
	ErrNotOwner = errors.New("only the player of the character, a GM or an admin can do this")
	// ErrOwnerNotPlayer is returned when a character is made for someone who isn't in its campaign.
	ErrOwnerNotPlayer = errors.New("player not found")
	// ErrInvalidImageName is returned for the name of a character image that is a path or not an image.
	ErrInvalidImageName = errors.New("give the name of an image file (avif, gif, jpg, png, svg, webp)")
)

// Access decides who may see and change which character.
type Access struct {
	characters *Service
	campaigns  *campaigns.Service
}

// NewAccess creates a new Access.
func NewAccess(characterService *Service, campaignService *campaigns.Service) *Access {
	return &Access{characters: characterService, campaigns: campaignService}
}

// NewCharacter returns a character to create in the campaign, for the owner or else for the caller. Only a GM makes one
// for someone else, others get [ErrNotOwner]. An owner who isn't in the campaign returns [ErrOwnerNotPlayer].
func (a *Access) NewCharacter(ctx context.Context, caller campaigns.Caller, campaignID, ownerID, name string) (*models.Character, error) {
	campaign, err := a.campaigns.Visible(ctx, caller, campaignID)
	if err != nil {
		return nil, err
	}
	if ownerID == "" {
		ownerID = caller.UserID
	}
	character := &models.Character{Name: name, CampaignID: campaign.ID, OwnerID: ownerID}
	if !CanManage(caller, character) {
		return nil, ErrNotOwner
	}
	if !campaigns.IsMember(campaign, ownerID) {
		return nil, ErrOwnerNotPlayer
	}

	return character, nil
}

// Visible looks up a character the caller may see. A character of a campaign the caller can't see returns
// [campaigns.ErrNotFound], so character ids can't be probed.
func (a *Access) Visible(ctx context.Context, caller campaigns.Caller, id string) (*models.Character, error) {
	if id == "" {
		return nil, campaigns.ErrMissingID
	}
	character, err := a.characters.Get(ctx, id)
	if err != nil {
		if persistence.IsNotExist(err) {
			return nil, campaigns.ErrNotFound
		}

		return nil, fmt.Errorf("retrieving character %q: %w", id, err)
	}
	if _, err := a.campaigns.Visible(ctx, caller, character.CampaignID); err != nil {
		return nil, err
	}

	return character, nil
}

// Manageable looks up a character the caller may change, see [Access.Visible]. It returns [ErrNotOwner] when the
// caller can see it, but not change it.
func (a *Access) Manageable(ctx context.Context, caller campaigns.Caller, id string) (*models.Character, error) {
	character, err := a.Visible(ctx, caller, id)
	if err != nil {
		return nil, err
	}
	if !CanManage(caller, character) {
		return nil, ErrNotOwner
	}

	return character, nil
}

// NewImagePath returns where an image of the character is stored, relative to the shared folder, when the caller may
// add one.
func (a *Access) NewImagePath(ctx context.Context, caller campaigns.Caller, characterID, name string) (string, error) {
	character, err := a.Manageable(ctx, caller, characterID)
	if err != nil {
		return "", err
	}

	return a.ImagePath(character, name)
}

// CanManage tells whenever the caller may create, rename, delete and set the token of the character: its player, GMs and admins.
func CanManage(caller campaigns.Caller, character *models.Character) bool {
	return caller.GM || character.OwnerID == caller.UserID
}

// ImagePath returns the path of an image of the character: one file, in the character's folder.
func (a *Access) ImagePath(character *models.Character, name string) (string, error) {
	if strings.ContainsAny(name, `/\`) || !a.characters.images.IsImageName(name) {
		return "", ErrInvalidImageName
	}

	return path.Join(scenes.CharacterImageFolder(character.OwnerID, character.ID), name), nil
}
