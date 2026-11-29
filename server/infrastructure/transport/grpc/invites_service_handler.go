package grpc

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	usersv1 "github.com/DaanV2/mechanus/server/proto/users/v1"
	"github.com/DaanV2/mechanus/server/proto/users/v1/usersv1connect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ usersv1connect.InviteServiceHandler = &InviteServiceHandler{}

const (
	InviteLogger logging.Prefixed = "grpc-invites"
)

// InviteServiceHandler lets admins hand out invite links, and new players create their account with one.
type InviteServiceHandler struct {
	invites *application.InviteService
}

func NewInviteServiceHandler(invites *application.InviteService) *InviteServiceHandler {
	return &InviteServiceHandler{
		invites: invites,
	}
}

// Create implements usersv1connect.InviteServiceHandler.
func (h *InviteServiceHandler) Create(ctx context.Context, req *connect.Request[usersv1.CreateInviteRequest]) (*connect.Response[usersv1.CreateInviteResponse], error) {
	jwt, err := requireRole(ctx, roles.Admin)
	if err != nil {
		return nil, err
	}

	validFor := time.Duration(req.Msg.GetValidForSeconds()) * time.Second

	return h.create(ctx, jwt.Claims.User.ID, validFor)
}

// create makes an invite on behalf of the admin, the caller has done the checks.
func (h *InviteServiceHandler) create(ctx context.Context, adminID string, validFor time.Duration) (*connect.Response[usersv1.CreateInviteResponse], error) {
	invite, err := h.invites.Create(ctx, adminID, validFor)
	if err != nil {
		InviteLogger.From(ctx).Error("error creating invite", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// Without the invite ID: holding it is enough to create an account
	InviteLogger.From(ctx).Info("invite created", "createdBy", adminID, "expiresAt", invite.ExpiresAt)

	return connect.NewResponse(&usersv1.CreateInviteResponse{Invite: toInvite(invite)}), nil
}

// List implements usersv1connect.InviteServiceHandler.
func (h *InviteServiceHandler) List(ctx context.Context, _ *connect.Request[usersv1.ListInvitesRequest]) (*connect.Response[usersv1.ListInvitesResponse], error) {
	if _, err := requireRole(ctx, roles.Admin); err != nil {
		return nil, err
	}

	return h.list(ctx)
}

// list returns the usable invites, the caller has done the checks.
func (h *InviteServiceHandler) list(ctx context.Context) (*connect.Response[usersv1.ListInvitesResponse], error) {
	invites, err := h.invites.ListUsable(ctx)
	if err != nil {
		InviteLogger.From(ctx).Error("error listing invites", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	result := make([]*usersv1.Invite, 0, len(invites))
	for _, invite := range invites {
		result = append(result, toInvite(invite))
	}

	return connect.NewResponse(&usersv1.ListInvitesResponse{Invites: result}), nil
}

// Revoke implements usersv1connect.InviteServiceHandler.
func (h *InviteServiceHandler) Revoke(ctx context.Context, req *connect.Request[usersv1.RevokeInviteRequest]) (*connect.Response[usersv1.RevokeInviteResponse], error) {
	if _, err := requireRole(ctx, roles.Admin); err != nil {
		return nil, err
	}

	return h.revoke(ctx, req.Msg.GetId())
}

// revoke ends the invite, the caller has done the checks.
func (h *InviteServiceHandler) revoke(ctx context.Context, id string) (*connect.Response[usersv1.RevokeInviteResponse], error) {
	if err := h.invites.Revoke(ctx, id); err != nil {
		if errors.Is(err, application.ErrInviteInvalid) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		InviteLogger.From(ctx).Error("error revoking invite", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	InviteLogger.From(ctx).Info("invite revoked")

	return connect.NewResponse(&usersv1.RevokeInviteResponse{}), nil
}

// Check implements usersv1connect.InviteServiceHandler.
func (h *InviteServiceHandler) Check(ctx context.Context, req *connect.Request[usersv1.CheckInviteRequest]) (*connect.Response[usersv1.CheckInviteResponse], error) {
	invite, err := h.invites.Get(ctx, req.Msg.GetId())
	if err != nil {
		if errors.Is(err, application.ErrInviteInvalid) {
			return connect.NewResponse(&usersv1.CheckInviteResponse{Valid: false}), nil
		}
		InviteLogger.From(ctx).Error("error checking invite", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return connect.NewResponse(&usersv1.CheckInviteResponse{
		Valid:     true,
		ExpiresAt: timestamppb.New(invite.ExpiresAt),
	}), nil
}

// Accept implements usersv1connect.InviteServiceHandler.
func (h *InviteServiceHandler) Accept(ctx context.Context, req *connect.Request[usersv1.AcceptInviteRequest]) (*connect.Response[usersv1.AcceptInviteResponse], error) {
	username, password := req.Msg.GetUsername(), req.Msg.GetPassword()
	if username == "" || password == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidUserPassword)
	}

	return h.accept(ctx, req.Msg.GetId(), username, password)
}

// accept creates an account with the invite, the caller has done the checks.
func (h *InviteServiceHandler) accept(ctx context.Context, inviteID, username, password string) (*connect.Response[usersv1.AcceptInviteResponse], error) {
	user, err := h.invites.Accept(ctx, inviteID, username, []byte(password))
	if err != nil {
		switch {
		case errors.Is(err, application.ErrInviteInvalid):
			return nil, connect.NewError(connect.CodeFailedPrecondition, err)
		case errors.Is(err, application.ErrUserAlreadyExists):
			return nil, connect.NewError(connect.CodeAlreadyExists, application.ErrUserAlreadyExists)
		case user != nil:
			// The account exists, only recording who used the invite failed
			InviteLogger.From(ctx).Warn("account created, but invite use not recorded", "error", err)
		default:
			InviteLogger.From(ctx).Error("error accepting invite", "error", err)

			return nil, connect.NewError(connect.CodeInternal, err)
		}
	}

	InviteLogger.From(ctx).Info("account created with invite", "userId", user.ID)

	return connect.NewResponse(&usersv1.AcceptInviteResponse{User: &usersv1.User{Id: user.ID, Name: user.Username}}), nil
}

func toInvite(invite *models.Invite) *usersv1.Invite {
	return &usersv1.Invite{
		Id:        invite.ID,
		CreatedBy: invite.CreatedBy,
		CreatedAt: timestamppb.New(invite.CreatedAt),
		ExpiresAt: timestamppb.New(invite.ExpiresAt),
	}
}
