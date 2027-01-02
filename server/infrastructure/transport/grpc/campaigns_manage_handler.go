package grpc

import (
	"context"
	"errors"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xerrors"
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
)

// Who may do what with a campaign is decided by [campaigns.Service.Visible] and the checks next to it.

var (
	// ErrInvalidPlayerUsername is returned when a player is added without a username.
	ErrInvalidPlayerUsername = errors.New("username cannot be empty")
	// ErrAlreadyPlayer is returned when the user to add is already a player of the campaign.
	ErrAlreadyPlayer = errors.New("user is already a player of the campaign")
)

// Update implements campaignsv1connect.CampaignServiceHandler.
func (c *CampaignServiceHandler) Update(ctx context.Context, req *connect.Request[campaignsv1.UpdateCampaignRequest]) (*connect.Response[campaignsv1.UpdateCampaignResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Msg.GetName())
	if name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidCampaignName)
	}

	campaign, err := c.manageableCampaign(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}

	campaign.Name = name
	campaign.Description = strings.TrimSpace(req.Msg.GetDescription())
	if err := applyRuler(campaign, req.Msg); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	return c.update(ctx, jwt, campaign)
}

// applyRuler sets the distance settings the request gives, the others stay as they are.
func applyRuler(campaign *models.Campaign, req *campaignsv1.UpdateCampaignRequest) error {
	ruler := scenes.NewRuler(scenes.DiagonalRule(campaign.DiagonalRule), campaign.FeetPerSquare)
	if req.DiagonalRule != nil {
		ruler.Diagonal = state.DiagonalRule(req.GetDiagonalRule())
	}
	if req.FeetPerSquare != nil {
		ruler.FeetPerSquare = req.GetFeetPerSquare()
	}
	if err := ruler.Validate(); err != nil {
		return err
	}
	campaign.DiagonalRule, campaign.FeetPerSquare = string(ruler.Diagonal), ruler.FeetPerSquare

	return nil
}

// update saves the campaign, the caller has done the checks.
func (c *CampaignServiceHandler) update(ctx context.Context, jwt authentication.JWTContext, campaign *models.Campaign) (*connect.Response[campaignsv1.UpdateCampaignResponse], error) {
	if err := c.campaigns.Update(ctx, campaign); err != nil {
		if persistence.IsNotExist(err) {
			return nil, connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
		}
		CampaignLogger.From(ctx, "campaignId", campaign.ID).Error("error during update of campaign", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	CampaignLogger.From(ctx, "campaignId", campaign.ID).Info("campaign updated")

	return connect.NewResponse(&campaignsv1.UpdateCampaignResponse{Campaign: toCampaign(jwt, campaign)}), nil
}

// Delete implements campaignsv1connect.CampaignServiceHandler.
func (c *CampaignServiceHandler) Delete(ctx context.Context, req *connect.Request[campaignsv1.DeleteCampaignRequest]) (*connect.Response[campaignsv1.DeleteCampaignResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	campaign, err := c.campaigns.Deletable(ctx, callerOf(jwt), req.Msg.GetId())
	if err != nil {
		return nil, accessError(err)
	}

	return c.delete(ctx, campaign)
}

// delete soft deletes the campaign, the caller has done the checks.
func (c *CampaignServiceHandler) delete(ctx context.Context, campaign *models.Campaign) (*connect.Response[campaignsv1.DeleteCampaignResponse], error) {
	logger := CampaignLogger.From(ctx, "campaignId", campaign.ID)

	if err := c.campaigns.Delete(ctx, campaign.ID); err != nil {
		if persistence.IsNotExist(err) {
			return nil, connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
		}
		logger.Error("error during delete of campaign", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	logger.Info("campaign deleted")

	return connect.NewResponse(&campaignsv1.DeleteCampaignResponse{}), nil
}

// ListPlayers implements campaignsv1connect.CampaignServiceHandler.
func (c *CampaignServiceHandler) ListPlayers(ctx context.Context, req *connect.Request[campaignsv1.ListPlayersRequest]) (*connect.Response[campaignsv1.ListPlayersResponse], error) {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return nil, err
	}

	campaign, err := c.visibleCampaign(ctx, jwt, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&campaignsv1.ListPlayersResponse{Players: toMembers(campaign.Users)}), nil
}

// AddPlayer implements campaignsv1connect.CampaignServiceHandler.
func (c *CampaignServiceHandler) AddPlayer(ctx context.Context, req *connect.Request[campaignsv1.AddPlayerRequest]) (*connect.Response[campaignsv1.AddPlayerResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	username := strings.TrimSpace(req.Msg.GetUsername())
	if username == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidPlayerUsername)
	}

	campaign, err := c.manageableCampaign(ctx, jwt, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}

	user, err := c.users.FindByUsername(ctx, username)
	if err != nil {
		if persistence.IsNotExist(err) {
			return nil, connect.NewError(connect.CodeNotFound, campaigns.ErrPlayerNotFound)
		}
		CampaignLogger.From(ctx, "campaignId", campaign.ID).Error("error during retrieve of user", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if campaigns.IsMember(campaign, user.ID) {
		return nil, connect.NewError(connect.CodeAlreadyExists, ErrAlreadyPlayer)
	}

	return c.addPlayer(ctx, campaign, user)
}

// addPlayer links the user to the campaign, the caller has done the checks.
func (c *CampaignServiceHandler) addPlayer(ctx context.Context, campaign *models.Campaign, user *models.User) (*connect.Response[campaignsv1.AddPlayerResponse], error) {
	logger := CampaignLogger.From(ctx, "campaignId", campaign.ID, "playerId", user.ID)

	if err := c.campaigns.AddUsers(ctx, campaign, user); err != nil {
		logger.Error("error during adding of player", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	logger.Info("player added to campaign")

	return connect.NewResponse(&campaignsv1.AddPlayerResponse{Player: toMember(user)}), nil
}

// RemovePlayer implements campaignsv1connect.CampaignServiceHandler.
func (c *CampaignServiceHandler) RemovePlayer(ctx context.Context, req *connect.Request[campaignsv1.RemovePlayerRequest]) (*connect.Response[campaignsv1.RemovePlayerResponse], error) {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return nil, err
	}

	campaign, player, err := c.campaigns.RemovablePlayer(ctx, callerOf(jwt), req.Msg.GetCampaignId(), req.Msg.GetUserId())
	if err != nil {
		return nil, accessError(err)
	}

	return c.removePlayer(ctx, campaign, player)
}

// removePlayer unlinks the user from the campaign, the caller has done the checks.
func (c *CampaignServiceHandler) removePlayer(ctx context.Context, campaign *models.Campaign, user *models.User) (*connect.Response[campaignsv1.RemovePlayerResponse], error) {
	logger := CampaignLogger.From(ctx, "campaignId", campaign.ID, "playerId", user.ID)

	if err := c.campaigns.RemoveUser(ctx, campaign, user); err != nil {
		if errors.Is(err, campaigns.ErrCannotRemoveOwner) {
			return nil, connect.NewError(connect.CodeFailedPrecondition, err)
		}
		logger.Error("error during removal of player", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	logger.Info("player removed from campaign")

	return connect.NewResponse(&campaignsv1.RemovePlayerResponse{}), nil
}

// visibleCampaign looks up a campaign the caller may see, see [campaigns.Service.Visible].
func (c *CampaignServiceHandler) visibleCampaign(ctx context.Context, jwt authentication.JWTContext, id string) (*models.Campaign, error) {
	campaign, err := c.campaigns.Visible(ctx, callerOf(jwt), id)
	if err != nil {
		return nil, accessError(err)
	}

	return campaign, nil
}

// CheckVisible returns the error of [CampaignServiceHandler.visibleCampaign], for what isn't an RPC.
func (c *CampaignServiceHandler) CheckVisible(ctx context.Context, jwt authentication.JWTContext, id string) error {
	_, err := c.visibleCampaign(ctx, jwt, id)

	return err
}

// manageableCampaign looks up a campaign the caller may manage, see [campaigns.Service.Manageable].
func (c *CampaignServiceHandler) manageableCampaign(ctx context.Context, jwt authentication.JWTContext, id string) (*models.Campaign, error) {
	campaign, err := c.campaigns.Manageable(ctx, callerOf(jwt), id)
	if err != nil {
		return nil, accessError(err)
	}

	return campaign, nil
}
