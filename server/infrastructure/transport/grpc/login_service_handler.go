package grpc

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	usersv1 "github.com/DaanV2/mechanus/server/proto/users/v1"
	"github.com/DaanV2/mechanus/server/proto/users/v1/usersv1connect"
)

var _ usersv1connect.LoginServiceHandler = &LoginServiceHandler{}

var (
	// ErrInvalidUserPassword is returned for missing, unknown or wrong credentials.
	ErrInvalidUserPassword = users.ErrInvalidCredentials
)

const (
	LoginLogger logging.Prefixed = "grpc-login"
)

type LoginServiceHandler struct {
	authenticator *users.Authenticator
	users         *users.Service
	jwts          *authentication.JWTService
	jtis          *authentication.JTIService
}

func NewLoginServiceHandler(authenticator *users.Authenticator, userService *users.Service, jwts *authentication.JWTService, jtis *authentication.JTIService) *LoginServiceHandler {
	return &LoginServiceHandler{
		authenticator: authenticator,
		users:         userService,
		jwts:          jwts,
		jtis:          jtis,
	}
}

// Login implements usersv1connect.LoginServiceHandler.
func (l *LoginServiceHandler) Login(ctx context.Context, req *connect.Request[usersv1.LoginRequest]) (*connect.Response[usersv1.LoginResponse], error) {
	// Check user
	username, password := req.Msg.GetUsername(), req.Msg.GetPassword()
	if username == "" || password == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, ErrInvalidUserPassword)
	}

	u, err := l.authenticator.Authenticate(ctx, username, password)
	if errors.Is(err, users.ErrTooManyLoginAttempts) {
		LoginLogger.From(ctx).Warn("login rejected, too many failed attempts", "username", username)
		countLoginFailure(ctx, loginLockedOut)

		return nil, connect.NewError(connect.CodeResourceExhausted, err)
	}
	if err != nil {
		reason := loginInvalidCredentials
		if lookup, ok := errors.AsType[*users.LookupError](err); ok {
			// The caller is told the same as for a wrong password, so this is the only trace of it
			reason = loginServerError
			LoginLogger.From(ctx).Error("could not look up the user", "username", username, "error", lookup.Err)
		}
		LoginLogger.From(ctx).Warn("login failed", "username", username)
		countLoginFailure(ctx, reason)

		return nil, connect.NewError(connect.CodeUnauthenticated, ErrInvalidUserPassword)
	}

	return l.login(ctx, u)
}

// login starts a new session for the user, the caller has verified who they are.
func (l *LoginServiceHandler) login(ctx context.Context, u *models.User) (*connect.Response[usersv1.LoginResponse], error) {
	tokens, err := l.jwts.CreateSession(ctx, u, authentication.GrantPassword)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("cannot create token: %w", err))
	}

	LoginLogger.From(ctx).Info("user logged in", "accountId", u.ID)

	resp := connect.NewResponse(&usersv1.LoginResponse{Token: tokens.Access, Type: "Bearer", RefreshToken: tokens.Refresh})

	return resp, nil
}

// Refresh implements usersv1connect.LoginServiceHandler.
func (l *LoginServiceHandler) Refresh(ctx context.Context, req *connect.Request[usersv1.RefreshTokenRequest]) (*connect.Response[usersv1.RefreshTokenResponse], error) {
	token := req.Msg.GetToken()
	if token == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("missing token"))
	}

	t, err := l.jwts.Validate(ctx, token)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	// Get the user to update the info in th token
	claims, ok := authentication.GetClaims(t.Claims)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("token not provided by mechanus"))
	}
	// Only refresh tokens can be refreshed, otherwise a leaked access token could be renewed forever
	if claims.Scope != authentication.ScopeRefresh {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("only a refresh token can be refreshed"))
	}

	u, err := l.users.Get(ctx, claims.User.ID)
	if err != nil {
		// The caller is told the user is gone, so this is the only trace of any other failure
		if !persistence.IsNotExist(err) {
			LoginLogger.From(ctx).Error("could not look up the user", "accountId", claims.User.ID, "error", err)
		}

		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("user no longer exists"))
	}

	return l.refresh(ctx, u, claims.ID)
}

// refresh signs new tokens for the session of the user, the caller has done the checks.
func (l *LoginServiceHandler) refresh(ctx context.Context, u *models.User, session string) (*connect.Response[usersv1.RefreshTokenResponse], error) {
	tokens, err := l.jwts.RefreshSession(ctx, u, session)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	result := &usersv1.RefreshTokenResponse{Token: tokens.Access, Type: "Bearer", RefreshToken: tokens.Refresh}
	resp := connect.NewResponse(result)

	return resp, nil
}

// Logout implements usersv1connect.LoginServiceHandler.
func (l *LoginServiceHandler) Logout(ctx context.Context, req *connect.Request[usersv1.LogoutRequest]) (*connect.Response[usersv1.LogoutResponse], error) {
	var claims *authentication.JWTClaims

	if token := req.Msg.GetToken(); token != "" {
		t, err := l.jwts.Validate(ctx, token)
		if err != nil {
			return nil, connect.NewError(connect.CodeUnauthenticated, err)
		}

		c, ok := authentication.GetClaims(t.Claims)
		if !ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("token not provided by mechanus"))
		}
		claims = c
	} else {
		jwt, err := requireAuthenticated(ctx)
		if err != nil {
			return nil, err
		}
		claims = jwt.Claims
	}

	return l.logout(ctx, claims)
}

// logout revokes the session of the claims, the caller has verified them.
func (l *LoginServiceHandler) logout(ctx context.Context, claims *authentication.JWTClaims) (*connect.Response[usersv1.LogoutResponse], error) {
	if _, err := l.jtis.Revoke(ctx, claims.ID); err != nil {
		LoginLogger.From(ctx).Error("error revoking session", "error", err, "jti", claims.ID)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	LoginLogger.From(ctx).Info("user logged out", "accountId", claims.User.ID)

	return connect.NewResponse(&usersv1.LogoutResponse{}), nil
}
