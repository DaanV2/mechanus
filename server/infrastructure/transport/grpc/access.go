package grpc

import (
	"errors"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xerrors"
)

// callerOf is who the request is from, as the access checks know them. Only for a jwt that is known to be valid, see [requireRole].
func callerOf(jwt authentication.JWTContext) campaigns.Caller {
	return campaigns.NewCaller(jwt.Claims.User.ID, jwt.Claims)
}

// accessError turns an error of the access checks into one of the API.
func accessError(err error) error {
	switch {
	case errors.Is(err, campaigns.ErrMissingID):
		return connect.NewError(connect.CodeInvalidArgument, xerrors.ErrNotExist)
	case errors.Is(err, campaigns.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
	case errors.Is(err, campaigns.ErrPlayerNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, campaigns.ErrNotOwner), errors.Is(err, campaigns.ErrNotDeleter),
		errors.Is(err, characters.ErrNotOwner), errors.Is(err, journals.ErrNotNoteAuthor):
		return connect.NewError(connect.CodePermissionDenied, err)
	case errors.Is(err, characters.ErrOwnerNotPlayer):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, characters.ErrInvalidImageName):
		return connect.NewError(connect.CodeInvalidArgument, err)
	}

	return connect.NewError(connect.CodeInternal, err)
}
