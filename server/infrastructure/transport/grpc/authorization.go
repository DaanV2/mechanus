package grpc

import (
	"context"
	"errors"
	"net/http"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
)

var (
	// ErrNotAuthenticated is returned when a request needs a user, but has no valid access token.
	// Clients should refresh their token or log in again.
	ErrNotAuthenticated = errors.New("missing, invalid or expired access token")
)

// requireAuthenticated returns the jwt of the request, or an Unauthenticated connect error when the request
// has no valid access token (none, malformed, expired, revoked or refresh-only).
func requireAuthenticated(ctx context.Context) (authentication.JWTContext, error) {
	jwt, err := authentication.JWTFromContext(ctx)
	if err != nil || !jwt.IsAuthenicated() {
		return jwt, connect.NewError(connect.CodeUnauthenticated, ErrNotAuthenticated)
	}

	return jwt, nil
}

// requireRole returns the jwt of the request, or a connect error:
// Unauthenticated when the request has no valid access token, PermissionDenied when the user lacks the role.
func requireRole(ctx context.Context, role roles.Role) (authentication.JWTContext, error) {
	jwt, err := requireAuthenticated(ctx)
	if err != nil {
		return jwt, err
	}

	if !jwt.IsAuthenicatedWithRole(role) {
		return jwt, connect.NewError(connect.CodePermissionDenied, errors.New("expecting atleast a "+role.String()+" role"))
	}

	return jwt, nil
}

// requirePolicy is the check of handlers that devices or anonymous callers may call too. It resolves who is calling
// from the headers, so it doesn't depend on the [Authenticator], and returns a connect error: Unauthenticated when the
// credential isn't accepted (also when the policy needs none) or when the policy needs an identity and there is none,
// PermissionDenied when the policy doesn't allow the identity.
func requirePolicy(ctx context.Context, identities *authentication.IdentityResolver, headers http.Header, policy authentication.Policy) (*authentication.Identity, error) {
	identity, err := identities.Resolve(ctx, headers)
	if err != nil {
		logging.From(ctx).Info("rejected credential", "error", err)

		return nil, connect.NewError(connect.CodeUnauthenticated, authentication.ErrInvalidCredential)
	}

	if err := policy.Authorize(identity); err != nil {
		logging.From(ctx).Info("route policy denied", "policy", policy, "identity", identity.Kind)
		if errors.Is(err, authentication.ErrIdentityRequired) {
			return nil, connect.NewError(connect.CodeUnauthenticated, err)
		}

		return nil, connect.NewError(connect.CodePermissionDenied, err)
	}

	return identity, nil
}
