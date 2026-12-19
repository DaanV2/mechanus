package grpc

import (
	"context"
	"errors"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xerrors"
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
	"github.com/DaanV2/mechanus/server/proto/campaigns/v1/campaignsv1connect"
)

var _ campaignsv1connect.CharacterServiceHandler = &CharacterServiceHandler{}

const (
	CharacterLogger logging.Prefixed = "grpc-characters"
)

var (
	// ErrInvalidCharacterName is returned when a character has no name.
	ErrInvalidCharacterName = errors.New("character name cannot be empty")
	// ErrNotCharacterOwner is returned when someone else than its player or a GM changes a character.
	ErrNotCharacterOwner = errors.New("only the player of the character, a GM or an admin can do this")
)

// CharacterServiceHandler implements the characters gRPC service.
type CharacterServiceHandler struct {
	characters *application.CharacterService
	// campaigns decides who can see a campaign
	campaigns *CampaignServiceHandler
}

// NewCharacterServiceHandler creates a new CharacterServiceHandler.
func NewCharacterServiceHandler(characters *application.CharacterService, campaigns *CampaignServiceHandler) *CharacterServiceHandler {
	return &CharacterServiceHandler{characters: characters, campaigns: campaigns}
}

// Create implements campaignsv1connect.CharacterServiceHandler.
func (h *CharacterServiceHandler) Create(ctx context.Context, req *connect.Request[campaignsv1.CreateCharacterRequest]) (*connect.Response[campaignsv1.CreateCharacterResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Msg.GetName())
	if name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidCharacterName)
	}
	campaign, err := h.campaigns.visibleCampaign(ctx, jwt, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}

	ownerID := req.Msg.GetOwnerId()
	if ownerID == "" {
		ownerID = jwt.Claims.User.ID
	}
	if ownerID != jwt.Claims.User.ID && !jwt.IsAuthenicatedWithRole(roles.GM) {
		return nil, connect.NewError(connect.CodePermissionDenied, ErrNotCharacterOwner)
	}
	if !isMember(campaign, ownerID) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, ErrPlayerNotFound)
	}

	return h.create(ctx, jwt, &models.Character{Name: name, CampaignID: campaign.ID, OwnerID: ownerID})
}

// create stores the character, the caller has done the checks.
func (h *CharacterServiceHandler) create(ctx context.Context, jwt authentication.JWTContext, character *models.Character) (*connect.Response[campaignsv1.CreateCharacterResponse], error) {
	if err := h.characters.Create(ctx, character); err != nil {
		CharacterLogger.From(ctx, "campaignId", character.CampaignID).Error("error creating character", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	CharacterLogger.From(ctx).Info("character created",
		"characterId", character.ID, "campaignId", character.CampaignID, "ownerId", character.OwnerID, "userId", jwt.Claims.User.ID)

	return connect.NewResponse(&campaignsv1.CreateCharacterResponse{Character: toCharacter(jwt, character)}), nil
}

// List implements campaignsv1connect.CharacterServiceHandler.
func (h *CharacterServiceHandler) List(ctx context.Context, req *connect.Request[campaignsv1.ListCharactersRequest]) (*connect.Response[campaignsv1.ListCharactersResponse], error) {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return nil, err
	}

	id := req.Msg.GetCampaignId()
	if id == "" {
		if _, err := requireRole(ctx, roles.GM); err != nil {
			return nil, err
		}
	} else if _, err := h.campaigns.visibleCampaign(ctx, jwt, id); err != nil {
		return nil, err
	}

	return h.list(ctx, jwt, id)
}

// list returns the characters, the caller has done the checks.
func (h *CharacterServiceHandler) list(ctx context.Context, jwt authentication.JWTContext, campaignID string) (*connect.Response[campaignsv1.ListCharactersResponse], error) {
	characters, err := h.characters.List(ctx, campaignID)
	if err != nil {
		CharacterLogger.From(ctx, "campaignId", campaignID).Error("error listing characters", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	result := make([]*campaignsv1.Character, 0, len(characters))
	for _, character := range characters {
		result = append(result, toCharacter(jwt, character))
	}

	return connect.NewResponse(&campaignsv1.ListCharactersResponse{Characters: result}), nil
}

// Rename implements campaignsv1connect.CharacterServiceHandler.
func (h *CharacterServiceHandler) Rename(ctx context.Context, req *connect.Request[campaignsv1.RenameCharacterRequest]) (*connect.Response[campaignsv1.RenameCharacterResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Msg.GetName())
	if name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidCharacterName)
	}
	character, err := h.manageableCharacter(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}

	return h.rename(ctx, jwt, character, name)
}

// rename saves the new name, the caller has done the checks.
func (h *CharacterServiceHandler) rename(ctx context.Context, jwt authentication.JWTContext, character *models.Character, name string) (*connect.Response[campaignsv1.RenameCharacterResponse], error) {
	logger := CharacterLogger.From(ctx, "characterId", character.ID, "userId", jwt.Claims.User.ID)
	if err := h.characters.Rename(ctx, character.ID, name); err != nil {
		logger.Error("error renaming character", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}
	character.Name = name
	logger.Info("character renamed")

	return connect.NewResponse(&campaignsv1.RenameCharacterResponse{Character: toCharacter(jwt, character)}), nil
}

// Delete implements campaignsv1connect.CharacterServiceHandler.
func (h *CharacterServiceHandler) Delete(ctx context.Context, req *connect.Request[campaignsv1.DeleteCharacterRequest]) (*connect.Response[campaignsv1.DeleteCharacterResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	character, err := h.manageableCharacter(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}

	return h.delete(ctx, jwt, character)
}

// delete removes the character, the caller has done the checks.
func (h *CharacterServiceHandler) delete(ctx context.Context, jwt authentication.JWTContext, character *models.Character) (*connect.Response[campaignsv1.DeleteCharacterResponse], error) {
	logger := CharacterLogger.From(ctx, "characterId", character.ID, "userId", jwt.Claims.User.ID)
	if err := h.characters.Delete(ctx, character.ID); err != nil {
		logger.Error("error deleting character", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}
	logger.Info("character deleted")

	return connect.NewResponse(&campaignsv1.DeleteCharacterResponse{}), nil
}

// manageableCharacter looks up a character the caller may change. A character of a campaign the caller can't
// see answers not found, so character ids can't be probed.
func (h *CharacterServiceHandler) manageableCharacter(ctx context.Context, jwt authentication.JWTContext, id string) (*models.Character, error) {
	if id == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, xerrors.ErrNotExist)
	}
	character, err := h.characters.Get(ctx, id)
	if err != nil {
		if persistence.IsNotExist(err) {
			return nil, connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
		}
		CharacterLogger.From(ctx, "characterId", id).Error("error retrieving character", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if _, err := h.campaigns.visibleCampaign(ctx, jwt, character.CampaignID); err != nil {
		return nil, err
	}
	if !canManageCharacter(jwt, character) {
		return nil, connect.NewError(connect.CodePermissionDenied, ErrNotCharacterOwner)
	}

	return character, nil
}

// canManageCharacter tells whenever the caller may rename and delete the character: its player, GMs and admins.
func canManageCharacter(jwt authentication.JWTContext, character *models.Character) bool {
	return jwt.IsAuthenicatedWithRole(roles.GM) || character.OwnerID == jwt.Claims.User.ID
}

func toCharacter(jwt authentication.JWTContext, character *models.Character) *campaignsv1.Character {
	return &campaignsv1.Character{
		Id:         character.ID,
		Name:       character.Name,
		CampaignId: character.CampaignID,
		OwnerId:    character.OwnerID,
		CanManage:  canManageCharacter(jwt, character),
	}
}
