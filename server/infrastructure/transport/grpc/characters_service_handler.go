package grpc

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"

	"connectrpc.com/connect"
	campaignservice "github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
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
)

// CharacterServiceHandler implements the characters gRPC service.
type CharacterServiceHandler struct {
	characters *characters.Service
	// access decides who can see and change a character
	access *characters.Access
	// campaigns decides who can see a campaign
	campaigns *CampaignServiceHandler
	// images are the files a character's own images are among
	images CharacterImageStore
}

// CharacterImageStore lists and removes the images of characters, see [assets.Manager].
type CharacterImageStore interface {
	ListBelow(ctx context.Context, location, dir string) ([]*assets.Asset, error)
	Delete(ctx context.Context, location, path string) error
}

// NewCharacterServiceHandler creates a new CharacterServiceHandler.
func NewCharacterServiceHandler(characterService *characters.Service, access *characters.Access, campaigns *CampaignServiceHandler, images CharacterImageStore) *CharacterServiceHandler {
	return &CharacterServiceHandler{characters: characterService, access: access, campaigns: campaigns, images: images}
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
		return nil, connect.NewError(connect.CodePermissionDenied, characters.ErrNotOwner)
	}
	if !campaignservice.IsMember(campaign, ownerID) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, ErrPlayerNotFound)
	}

	return h.create(ctx, jwt, &models.Character{Name: name, CampaignID: campaign.ID, OwnerID: ownerID})
}

// create stores the character, the caller has done the checks.
func (h *CharacterServiceHandler) create(ctx context.Context, jwt authentication.JWTContext, character *models.Character) (*connect.Response[campaignsv1.CreateCharacterResponse], error) {
	if err := h.characters.Create(ctx, character); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("creating character in campaign %q: %w", character.CampaignID, err))
	}

	CharacterLogger.From(ctx).Info("character created",
		"characterId", character.ID, "campaignId", character.CampaignID, "ownerId", character.OwnerID)

	return connect.NewResponse(&campaignsv1.CreateCharacterResponse{Character: toCharacter(jwt, character)}), nil
}

// List implements campaignsv1connect.CharacterServiceHandler.
func (h *CharacterServiceHandler) List(ctx context.Context, req *connect.Request[campaignsv1.ListCharactersRequest]) (*connect.Response[campaignsv1.ListCharactersResponse], error) {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return nil, err
	}

	id := req.Msg.GetCampaignId()
	switch {
	case id != "":
		if _, err := h.campaigns.visibleCampaign(ctx, jwt, id); err != nil {
			return nil, err
		}
	case !req.Msg.GetOwn():
		if _, err := requireRole(ctx, roles.GM); err != nil {
			return nil, err
		}
	}

	if req.Msg.GetOwn() {
		return h.listOwn(ctx, jwt, id)
	}

	return h.list(ctx, jwt, id)
}

// list returns the characters, the caller has done the checks.
func (h *CharacterServiceHandler) list(ctx context.Context, jwt authentication.JWTContext, campaignID string) (*connect.Response[campaignsv1.ListCharactersResponse], error) {
	found, err := h.characters.List(ctx, campaignID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("listing characters of campaign %q: %w", campaignID, err))
	}

	return charactersResponse(jwt, found), nil
}

// listOwn returns the characters of the caller, the caller has done the checks. Without the gm role only those
// of campaigns the caller is in, as they can't see the others.
func (h *CharacterServiceHandler) listOwn(ctx context.Context, jwt authentication.JWTContext, campaignID string) (*connect.Response[campaignsv1.ListCharactersResponse], error) {
	userID := jwt.Claims.User.ID
	found, err := h.characters.ListOwn(ctx, userID, campaignID, !jwt.IsAuthenicatedWithRole(roles.GM))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("listing characters of user %q in campaign %q: %w", userID, campaignID, err))
	}

	return charactersResponse(jwt, found), nil
}

func charactersResponse(jwt authentication.JWTContext, found []*models.Character) *connect.Response[campaignsv1.ListCharactersResponse] {
	result := make([]*campaignsv1.Character, 0, len(found))
	for _, character := range found {
		result = append(result, toCharacter(jwt, character))
	}

	return connect.NewResponse(&campaignsv1.ListCharactersResponse{Characters: result})
}

// Get implements campaignsv1connect.CharacterServiceHandler.
func (h *CharacterServiceHandler) Get(ctx context.Context, req *connect.Request[campaignsv1.GetCharacterRequest]) (*connect.Response[campaignsv1.GetCharacterResponse], error) {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return nil, err
	}

	character, err := h.visibleCharacter(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&campaignsv1.GetCharacterResponse{Character: toCharacter(jwt, character)}), nil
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
	logger := CharacterLogger.From(ctx, "characterId", character.ID)
	if err := h.characters.Rename(ctx, character.ID, name); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("renaming character %q: %w", character.ID, err))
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
	logger := CharacterLogger.From(ctx, "characterId", character.ID)
	if err := h.characters.Delete(ctx, character.ID); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("deleting character %q: %w", character.ID, err))
	}
	logger.Info("character deleted")

	return connect.NewResponse(&campaignsv1.DeleteCharacterResponse{}), nil
}

// SetToken implements campaignsv1connect.CharacterServiceHandler.
func (h *CharacterServiceHandler) SetToken(ctx context.Context, req *connect.Request[campaignsv1.SetCharacterTokenRequest]) (*connect.Response[campaignsv1.SetCharacterTokenResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	character, err := h.manageableCharacter(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}
	looks := toLooks(req.Msg.GetLooks())
	// A player only uses the images of the character, a GM any shared one
	if err := h.characters.CheckLooks(character, looks, jwt.IsAuthenicatedWithRole(roles.GM)); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	return h.setToken(ctx, jwt, character, looks)
}

// setToken saves the looks, the caller has done the checks.
func (h *CharacterServiceHandler) setToken(ctx context.Context, jwt authentication.JWTContext, character *models.Character, looks []scenes.Look) (*connect.Response[campaignsv1.SetCharacterTokenResponse], error) {
	if err := h.characters.SetLooks(ctx, character.ID, looks); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("setting the token of character %q: %w", character.ID, err))
	}
	character.Looks = looks
	CharacterLogger.From(ctx).Info("character token changed",
		"characterId", character.ID, "userId", jwt.Claims.User.ID, "looks", len(looks))

	return connect.NewResponse(&campaignsv1.SetCharacterTokenResponse{Character: toCharacter(jwt, character)}), nil
}

func toLooks(looks []*campaignsv1.TokenLook) []scenes.Look {
	result := make([]scenes.Look, 0, len(looks))
	for _, l := range looks {
		look := scenes.Look{Name: strings.TrimSpace(l.GetName()), Asset: l.GetAsset()}
		if l.GetWidth() != 0 || l.GetHeight() != 0 {
			look.Size = &vectors.Vector2D{X: l.GetWidth(), Y: l.GetHeight()}
		}
		result = append(result, look)
	}

	return result
}

func fromLooks(looks []scenes.Look) []*campaignsv1.TokenLook {
	result := make([]*campaignsv1.TokenLook, 0, len(looks))
	for _, l := range looks {
		look := &campaignsv1.TokenLook{Name: l.Name, Asset: l.Asset}
		if l.Size != nil {
			look.Width, look.Height = l.Size.X, l.Size.Y
		}
		result = append(result, look)
	}

	return result
}

// ListImages implements campaignsv1connect.CharacterServiceHandler.
func (h *CharacterServiceHandler) ListImages(ctx context.Context, req *connect.Request[campaignsv1.ListCharacterImagesRequest]) (*connect.Response[campaignsv1.ListCharacterImagesResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	character, err := h.manageableCharacter(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}

	return h.listImages(ctx, character)
}

// listImages returns the images of the character, the caller has done the checks.
func (h *CharacterServiceHandler) listImages(ctx context.Context, character *models.Character) (*connect.Response[campaignsv1.ListCharacterImagesResponse], error) {
	list, err := h.images.ListBelow(ctx, "", scenes.CharacterImageFolder(character.OwnerID, character.ID))
	if err != nil {
		CharacterLogger.From(ctx, "characterId", character.ID).Error("could not list the images of a character", "error", err)

		return nil, connect.NewError(connect.CodeInternal, errAssetFailure)
	}

	result := make([]*campaignsv1.CharacterImage, 0, len(list))
	for _, image := range list {
		result = append(result, &campaignsv1.CharacterImage{Name: path.Base(image.Path), Asset: image.Reference, Url: image.URL})
	}

	return connect.NewResponse(&campaignsv1.ListCharacterImagesResponse{Images: result}), nil
}

// DeleteImage implements campaignsv1connect.CharacterServiceHandler.
func (h *CharacterServiceHandler) DeleteImage(ctx context.Context, req *connect.Request[campaignsv1.DeleteCharacterImageRequest]) (*connect.Response[campaignsv1.DeleteCharacterImageResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	character, err := h.manageableCharacter(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}
	p, err := h.access.ImagePath(character, req.Msg.GetName())
	if err != nil {
		return nil, accessError(err)
	}

	return h.deleteImage(ctx, jwt, character, p)
}

// deleteImage removes the image, the caller has done the checks.
func (h *CharacterServiceHandler) deleteImage(ctx context.Context, jwt authentication.JWTContext, character *models.Character, p string) (*connect.Response[campaignsv1.DeleteCharacterImageResponse], error) {
	if err := h.images.Delete(ctx, "", p); err != nil {
		return nil, assetError(ctx, err)
	}
	CharacterLogger.From(ctx).Info("deleted character image", "characterId", character.ID, "userId", jwt.Claims.User.ID, "path", p)

	return connect.NewResponse(&campaignsv1.DeleteCharacterImageResponse{}), nil
}

// manageableCharacter looks up a character the caller may change, see [characters.Access.Manageable].
func (h *CharacterServiceHandler) manageableCharacter(ctx context.Context, jwt authentication.JWTContext, id string) (*models.Character, error) {
	character, err := h.access.Manageable(ctx, callerOf(jwt), id)
	if err != nil {
		return nil, accessError(err)
	}

	return character, nil
}

// visibleCharacter looks up a character the caller may see, see [characters.Access.Visible].
func (h *CharacterServiceHandler) visibleCharacter(ctx context.Context, jwt authentication.JWTContext, id string) (*models.Character, error) {
	character, err := h.access.Visible(ctx, callerOf(jwt), id)
	if err != nil {
		return nil, accessError(err)
	}

	return character, nil
}

func toCharacter(jwt authentication.JWTContext, character *models.Character) *campaignsv1.Character {
	return &campaignsv1.Character{
		Id:         character.ID,
		Name:       character.Name,
		CampaignId: character.CampaignID,
		OwnerId:    character.OwnerID,
		CanManage:  characters.CanManage(callerOf(jwt), character),
		Looks:      fromLooks(character.Looks),
	}
}
