package grpc

import (
	"errors"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xerrors"
)

// callerOf is who the request is from, as the access checks know them.
func callerOf(jwt authentication.JWTContext) campaigns.Caller {
	return campaigns.Caller{UserID: jwt.Claims.User.ID, GM: jwt.IsAuthenicatedWithRole(roles.GM)}
}

// accessError turns an error of the access checks into one of the API.
func accessError(err error) error {
	switch {
	case errors.Is(err, campaigns.ErrMissingID):
		return connect.NewError(connect.CodeInvalidArgument, xerrors.ErrNotExist)
	case errors.Is(err, campaigns.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
	case errors.Is(err, characters.ErrNotOwner):
		return connect.NewError(connect.CodePermissionDenied, err)
	case errors.Is(err, characters.ErrInvalidImageName):
		return connect.NewError(connect.CodeInvalidArgument, err)
	}

	return connect.NewError(connect.CodeInternal, err)
}
