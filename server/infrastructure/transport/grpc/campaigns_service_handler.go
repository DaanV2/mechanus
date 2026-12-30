package grpc

import (
	"context"
	"errors"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xerrors"
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
	"github.com/DaanV2/mechanus/server/proto/campaigns/v1/campaignsv1connect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ campaignsv1connect.CampaignServiceHandler = &CampaignServiceHandler{}

var (
	// ErrInvalidCampaignName is returned when a campaign is created without a name.
	ErrInvalidCampaignName = errors.New("campaign name cannot be empty")
)

const (
	CampaignLogger logging.Prefixed = "grpc-campaigns"
)

// CampaignServiceHandler implements the campaigns gRPC service.
type CampaignServiceHandler struct {
	campaigns *campaigns.Service
	users     *users.Service
}

// NewCampaignServiceHandler creates a new CampaignServiceHandler.
func NewCampaignServiceHandler(camps *campaigns.Service, userService *users.Service) *CampaignServiceHandler {
	return &CampaignServiceHandler{
		campaigns: camps,
		users:     userService,
	}
}

// Create implements campaignsv1connect.CampaignServiceHandler.
func (c *CampaignServiceHandler) Create(ctx context.Context, req *connect.Request[campaignsv1.CreateCampaignRequest]) (*connect.Response[campaignsv1.CreateCampaignResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Msg.GetName())
	if name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidCampaignName)
	}

	user, err := c.users.Get(ctx, jwt.Claims.User.ID)
	if err != nil {
		// The caller is told something else, so this is the only trace of a failure to look them up
		if !persistence.IsNotExist(err) {
			CampaignLogger.From(ctx).Error("error during retrieve of user", "error", err)
		}

		return nil, connect.NewError(connect.CodePermissionDenied, xerrors.ErrNotExist)
	}

	return c.create(ctx, jwt, user, name, strings.TrimSpace(req.Msg.GetDescription()))
}

// create makes a campaign owned by the user, the caller has done the checks.
func (c *CampaignServiceHandler) create(ctx context.Context, jwt authentication.JWTContext, user *models.User, name, description string) (*connect.Response[campaignsv1.CreateCampaignResponse], error) {
	campaign := &models.Campaign{Name: name, Description: description}
	if err := c.campaigns.CreateWithUser(ctx, campaign, user); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	CampaignLogger.From(ctx, "campaignId", campaign.ID).Info("campaign created")

	return connect.NewResponse(&campaignsv1.CreateCampaignResponse{Campaign: toCampaign(jwt, campaign)}), nil
}

// Get implements campaignsv1connect.CampaignServiceHandler.
func (c *CampaignServiceHandler) Get(ctx context.Context, req *connect.Request[campaignsv1.GetCampaignRequest]) (*connect.Response[campaignsv1.GetCampaignResponse], error) {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return nil, err
	}

	// Non-members get the same answer as for a missing campaign, so ids can't be probed
	campaign, err := c.visibleCampaign(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&campaignsv1.GetCampaignResponse{Campaign: toCampaign(jwt, campaign)}), nil
}

// List implements campaignsv1connect.CampaignServiceHandler.
func (c *CampaignServiceHandler) List(ctx context.Context, _ *connect.Request[campaignsv1.ListCampaignsRequest]) (*connect.Response[campaignsv1.ListCampaignsResponse], error) {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return nil, err
	}

	return c.list(ctx, jwt)
}

// list returns the campaigns the caller can see, the caller has done the checks.
func (c *CampaignServiceHandler) list(ctx context.Context, jwt authentication.JWTContext) (*connect.Response[campaignsv1.ListCampaignsResponse], error) {
	var (
		camps []*models.Campaign
		err   error
	)
	if jwt.IsAuthenicatedWithRole(roles.GM) {
		camps, err = c.campaigns.List(ctx)
	} else {
		camps, err = c.campaigns.ListForUser(ctx, jwt.Claims.User.ID)
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	result := make([]*campaignsv1.Campaign, 0, len(camps))
	for _, campaign := range camps {
		result = append(result, toCampaign(jwt, campaign))
	}

	return connect.NewResponse(&campaignsv1.ListCampaignsResponse{Campaigns: result}), nil
}

func isMember(campaign *models.Campaign, userId string) bool {
	return slices.ContainsFunc(campaign.Users, func(u *models.User) bool {
		return u.ID == userId
	})
}

func toMember(user *models.User) *campaignsv1.CampaignMember {
	return &campaignsv1.CampaignMember{
		Id:   user.ID,
		Name: user.Username,
	}
}

func toMembers(list []*models.User) []*campaignsv1.CampaignMember {
	members := make([]*campaignsv1.CampaignMember, 0, len(list))
	for _, user := range list {
		members = append(members, toMember(user))
	}

	return members
}

func toCampaign(jwt authentication.JWTContext, campaign *models.Campaign) *campaignsv1.Campaign {
	ruler := scenes.NewRuler(scenes.DiagonalRule(campaign.DiagonalRule), campaign.FeetPerSquare)

	return &campaignsv1.Campaign{
		DiagonalRule:  state.DiagonalRuleProto(ruler.Diagonal),
		FeetPerSquare: ruler.FeetPerSquare,
		Id:            campaign.ID,
		Name:          campaign.Name,
		Description:   campaign.Description,
		OwnerId:       campaign.OwnerID,
		CanManage:     canManage(jwt, campaign),
		CanDelete:     canDelete(jwt, campaign),
		CreatedAt:     timestamppb.New(campaign.CreatedAt),
		Members:       toMembers(campaign.Users),
	}
}
