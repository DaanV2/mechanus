package grpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xerrors"
	usersv1 "github.com/DaanV2/mechanus/server/proto/users/v1"
	"github.com/DaanV2/mechanus/server/proto/users/v1/usersv1connect"
)

var _ usersv1connect.UserServiceHandler = &UserServiceHandler{}

const (
	UserLogger logging.Prefixed = "grpc-users"
)

// UserServiceOptions contains the configuration of the [UserServiceHandler].
type UserServiceOptions struct {
	// Whenever or not anyone can create an account, when false only admins can create accounts.
	SignupEnabled bool
}

type UserServiceHandler struct {
	users   *users.Service
	options UserServiceOptions
}

func NewUserServiceHandler(userService *users.Service, options UserServiceOptions) *UserServiceHandler {
	return &UserServiceHandler{
		users:   userService,
		options: options,
	}
}

// Create implements usersv1connect.UserServiceClient.
func (u *UserServiceHandler) Create(ctx context.Context, req *connect.Request[usersv1.CreateAccountRequest]) (*connect.Response[usersv1.CreateAccountResponse], error) {
	if !u.options.SignupEnabled {
		if _, err := requireRole(ctx, roles.Admin); err != nil {
			return nil, err
		}
	}

	username, password := req.Msg.GetUsername(), req.Msg.GetPassword()
	if username == "" || password == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidUserPassword)
	}

	return u.create(ctx, username, password)
}

// create makes the account, the caller has done the checks.
func (u *UserServiceHandler) create(ctx context.Context, username, password string) (*connect.Response[usersv1.CreateAccountResponse], error) {
	user := models.User{
		Username:  username,
		Roles:     []string{roles.User.String()},
		Campaigns: []*models.Campaign{},
	}

	err := u.users.Create(ctx, &user, []byte(password))
	if err != nil {
		if errors.Is(err, users.ErrUserAlreadyExists) {
			return nil, connect.NewError(connect.CodeAlreadyExists, err)
		}

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	UserLogger.From(ctx).Info("account created", "accountId", user.ID)

	return connect.NewResponse(&usersv1.CreateAccountResponse{User: &usersv1.User{Id: user.ID}}), nil
}

// Get implements usersv1connect.UserServiceClient.
func (u *UserServiceHandler) Get(ctx context.Context, req *connect.Request[usersv1.GetUserRequest]) (*connect.Response[usersv1.GetUserResponse], error) {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return nil, err
	}

	id := req.Msg.GetId()
	if id == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, xerrors.ErrNotExist)
	}

	// Only admins and the user themselves get to see everything
	full := jwt.IsAuthenicatedWithRole(roles.Admin) || jwt.Claims.User.ID == id

	return u.get(ctx, id, full)
}

// get returns the user, with all or only the public information. The caller has done the checks.
func (u *UserServiceHandler) get(ctx context.Context, id string, full bool) (*connect.Response[usersv1.GetUserResponse], error) {
	retrieve := u.getReducedInfo
	if full {
		retrieve = u.getFullInfo
	}

	user, err := retrieve(ctx, id)
	if err != nil {
		// Asking for a user that doesn't exist is the caller's mistake, which is logged with the failed call
		if !persistence.IsNotExist(err) {
			UserLogger.With("accountId", id).From(ctx).Error("error during retrieve of user", "error", err)
		}

		return nil, connect.NewError(connect.CodeInvalidArgument, xerrors.ErrNotExist)
	}

	return connect.NewResponse(&usersv1.GetUserResponse{User: user}), nil
}

// List implements usersv1connect.UserServiceClient.
func (u *UserServiceHandler) List(ctx context.Context, _ *connect.Request[usersv1.ListUsersRequest]) (*connect.Response[usersv1.ListUsersResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}
	resp, err := u.list(ctx)
	if err != nil || jwt.IsAuthenicatedWithRole(roles.Admin) {
		return resp, err
	}

	// GMs pick users to control tokens with, roles are only for admins
	for _, user := range resp.Msg.GetUsers() {
		user.Roles = nil
	}

	return resp, nil
}

// list returns every user, the caller has done the checks.
func (u *UserServiceHandler) list(ctx context.Context) (*connect.Response[usersv1.ListUsersResponse], error) {
	found, err := u.users.Find(ctx, &models.User{})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	result := make([]*usersv1.User, 0, len(found))
	for _, user := range found {
		result = append(result, toFullUser(user))
	}

	return connect.NewResponse(&usersv1.ListUsersResponse{Users: result}), nil
}

// ResetPassword implements usersv1connect.UserServiceClient.
func (u *UserServiceHandler) ResetPassword(ctx context.Context, req *connect.Request[usersv1.ResetPasswordRequest]) (*connect.Response[usersv1.ResetPasswordResponse], error) {
	if _, err := requireRole(ctx, roles.Admin); err != nil {
		return nil, err
	}

	id, password := req.Msg.GetId(), req.Msg.GetNewPassword()
	if id == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, xerrors.ErrNotExist)
	}
	if password == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, users.ErrEmptyPassword)
	}

	return u.resetPassword(ctx, id, password)
}

// resetPassword replaces the password of the user and signs them out, the caller has done the checks.
func (u *UserServiceHandler) resetPassword(ctx context.Context, id, password string) (*connect.Response[usersv1.ResetPasswordResponse], error) {
	logger := UserLogger.With("accountId", id)

	revoked, err := u.users.ResetPassword(ctx, id, password)
	if err != nil {
		var revokeErr *users.SessionRevokeError
		switch {
		case errors.As(err, &revokeErr):
			logger.From(ctx).Error("error revoking sessions after password reset", "error", err)
		case persistence.IsNotExist(err):
			return nil, connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
		default:
			logger.From(ctx).Error("error during password reset", "error", err)
		}

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	logger.From(ctx).Info("password reset by admin", "revokedSessions", revoked)

	return connect.NewResponse(&usersv1.ResetPasswordResponse{}), nil
}

// ChangePassword implements usersv1connect.UserServiceHandler.
func (u *UserServiceHandler) ChangePassword(ctx context.Context, req *connect.Request[usersv1.ChangePasswordRequest]) (*connect.Response[usersv1.ChangePasswordResponse], error) {
	jwt, err := requireAuthenticated(ctx)
	if err != nil {
		return nil, err
	}

	current, password := req.Msg.GetCurrentPassword(), req.Msg.GetNewPassword()
	if password == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, users.ErrEmptyPassword)
	}

	id := jwt.Claims.User.ID

	if err := u.users.CheckPassword(ctx, id, current); err != nil {
		if errors.Is(err, users.ErrWrongPassword) {
			return nil, connect.NewError(connect.CodePermissionDenied, err)
		}
		// The caller is told the user doesn't exist, so this is the only trace of any other failure
		if !persistence.IsNotExist(err) {
			UserLogger.From(ctx).Error("error during retrieve of user", "error", err)
		}

		return nil, connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
	}

	return u.changePassword(ctx, id, jwt.Claims.ID, password)
}

// changePassword replaces the password of the user and signs them out of every session but keepSession,
// the caller has done the checks.
func (u *UserServiceHandler) changePassword(ctx context.Context, id, keepSession, password string) (*connect.Response[usersv1.ChangePasswordResponse], error) {
	revoked, err := u.users.ChangePassword(ctx, id, keepSession, password)
	if err != nil {
		if _, ok := errors.AsType[*users.SessionRevokeError](err); ok {
			UserLogger.From(ctx).Error("error revoking sessions after password change", "error", err)
		}

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	UserLogger.From(ctx).Info("password changed", "revokedSessions", revoked)

	return connect.NewResponse(&usersv1.ChangePasswordResponse{}), nil
}

// SetRoles implements usersv1connect.UserServiceHandler.
func (u *UserServiceHandler) SetRoles(ctx context.Context, req *connect.Request[usersv1.SetRolesRequest]) (*connect.Response[usersv1.SetRolesResponse], error) {
	jwt, err := requireRole(ctx, roles.Admin)
	if err != nil {
		return nil, err
	}

	id := req.Msg.GetId()
	if id == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, xerrors.ErrNotExist)
	}

	newRoles, err := users.CheckRoles(jwt.Claims.User.ID, id, req.Msg.GetRoles())
	if errors.Is(err, users.ErrRemoveOwnAdmin) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	if _, err := u.users.Get(ctx, id); err != nil {
		if persistence.IsNotExist(err) {
			return nil, connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
		}

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return u.setRoles(ctx, id, newRoles)
}

// setRoles replaces the roles of the user, the caller has done the checks.
func (u *UserServiceHandler) setRoles(ctx context.Context, id string, newRoles []string) (*connect.Response[usersv1.SetRolesResponse], error) {
	logger := UserLogger.With("accountId", id)

	if err := u.users.Update(ctx, &models.User{ID: id, Roles: newRoles}); err != nil {
		logger.From(ctx).Error("error updating roles", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	user, err := u.getFullInfo(ctx, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	logger.From(ctx).Info("roles changed by admin", "roles", newRoles)

	return connect.NewResponse(&usersv1.SetRolesResponse{User: user}), nil
}

func toFullUser(user *models.User) *usersv1.User {
	return &usersv1.User{
		Id:    user.ID,
		Name:  user.Username,
		Roles: user.Roles,
	}
}

func (u *UserServiceHandler) getFullInfo(ctx context.Context, id string) (*usersv1.User, error) {
	user, err := u.users.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return toFullUser(user), nil
}

func (u *UserServiceHandler) getReducedInfo(ctx context.Context, id string) (*usersv1.User, error) {
	user, err := u.users.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return &usersv1.User{
		Id:   user.ID,
		Name: user.Username,
	}, nil

}
