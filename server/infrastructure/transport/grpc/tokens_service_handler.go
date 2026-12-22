package grpc

import (
	"context"
	"errors"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	tokensv1 "github.com/DaanV2/mechanus/server/proto/tokens/v1"
	"github.com/DaanV2/mechanus/server/proto/tokens/v1/tokensv1connect"
)

var _ tokensv1connect.TokenServiceHandler = &TokenServiceHandler{}

// TokenLogger is the logger of the token service.
var TokenLogger = logging.Prefixed("tokens")

var errTokenFailure = errors.New("could not change the token, see the server log")

// SharedTokenStore reads and writes the shared tokens, see [scenestore.ConfigStore].
type SharedTokenStore interface {
	ListTokens(ctx context.Context) ([]scenestore.SharedToken, error)
	SaveToken(ctx context.Context, token *scenes.Token, create bool) error
	DeleteToken(ctx context.Context, id string) error
}

// TokenServiceHandler lets GMs edit the shared tokens.
type TokenServiceHandler struct {
	tokens SharedTokenStore
	assets AssetReferences
}

// NewTokenServiceHandler creates a new TokenServiceHandler, assetReferences checks the art of tokens.
func NewTokenServiceHandler(tokens SharedTokenStore, assetReferences AssetReferences) *TokenServiceHandler {
	return &TokenServiceHandler{tokens: tokens, assets: assetReferences}
}

// List implements tokensv1connect.TokenServiceHandler.
func (h *TokenServiceHandler) List(ctx context.Context, _ *connect.Request[tokensv1.ListTokensRequest]) (*connect.Response[tokensv1.ListTokensResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return h.list(ctx)
}

// list returns every shared token, the caller has done the checks.
func (h *TokenServiceHandler) list(ctx context.Context) (*connect.Response[tokensv1.ListTokensResponse], error) {
	list, err := h.tokens.ListTokens(ctx)
	if err != nil {
		TokenLogger.From(ctx).Error("could not list the tokens", "error", err)

		return nil, connect.NewError(connect.CodeInternal, errTokenFailure)
	}

	result := make([]*tokensv1.SharedToken, 0, len(list))
	for i := range list {
		result = append(result, toSharedToken(&list[i]))
	}

	return connect.NewResponse(&tokensv1.ListTokensResponse{Tokens: result}), nil
}

// Save implements tokensv1connect.TokenServiceHandler.
func (h *TokenServiceHandler) Save(ctx context.Context, req *connect.Request[tokensv1.SaveTokenRequest]) (*connect.Response[tokensv1.SaveTokenResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}

	token := &scenes.Token{
		ID:    strings.TrimSpace(req.Msg.GetId()),
		Name:  strings.TrimSpace(req.Msg.GetName()),
		Looks: toLooks(req.Msg.GetLooks()),
	}

	return h.save(ctx, jwt, token, req.Msg.GetCreate())
}

// save writes the token, the caller has done the checks of who may.
func (h *TokenServiceHandler) save(ctx context.Context, jwt authentication.JWTContext, token *scenes.Token, create bool) (*connect.Response[tokensv1.SaveTokenResponse], error) {
	logger := TokenLogger.From(ctx, "token", token.ID, "userId", jwt.Claims.User.ID)

	// Art the token has already may have been removed from the assets since
	list, err := h.tokens.ListTokens(ctx)
	if err != nil {
		return nil, tokenError(ctx, err)
	}
	var current []scenes.Look
	if i := slices.IndexFunc(list, func(t scenestore.SharedToken) bool { return t.Ref == token.ID }); i >= 0 && !create {
		current = list[i].Token.Looks
	}
	if err := checkLooks(h.assets, token.Looks, current, ""); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	if err := h.tokens.SaveToken(ctx, token, create); err != nil {
		return nil, tokenError(ctx, err)
	}
	logger.Info("saved shared token", "created", create)

	saved := &scenestore.SharedToken{Ref: token.ID, Token: *token}

	return connect.NewResponse(&tokensv1.SaveTokenResponse{Token: toSharedToken(saved)}), nil
}

// Delete implements tokensv1connect.TokenServiceHandler.
func (h *TokenServiceHandler) Delete(ctx context.Context, req *connect.Request[tokensv1.DeleteTokenRequest]) (*connect.Response[tokensv1.DeleteTokenResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}

	return h.delete(ctx, jwt, req.Msg.GetId())
}

// delete removes the token, the caller has done the checks of who may.
func (h *TokenServiceHandler) delete(ctx context.Context, jwt authentication.JWTContext, id string) (*connect.Response[tokensv1.DeleteTokenResponse], error) {
	if err := h.tokens.DeleteToken(ctx, id); err != nil {
		return nil, tokenError(ctx, err)
	}
	TokenLogger.From(ctx).Info("deleted shared token", "token", id, "userId", jwt.Claims.User.ID)

	return connect.NewResponse(&tokensv1.DeleteTokenResponse{}), nil
}

// tokenError turns an error of the token store into one of the API, logging the failures of the server.
func tokenError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, scenes.ErrInvalidToken):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, scenestore.ErrTokenNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, scenestore.ErrTokenExists):
		return connect.NewError(connect.CodeAlreadyExists, err)
	case errors.Is(err, scenestore.ErrDuplicateID):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	TokenLogger.From(ctx).Error("could not change a shared token", "error", err)

	return connect.NewError(connect.CodeInternal, errTokenFailure)
}

func toSharedToken(t *scenestore.SharedToken) *tokensv1.SharedToken {
	return &tokensv1.SharedToken{
		Id:       t.Ref,
		Name:     t.Token.Name,
		Looks:    fromLooks(t.Token.Looks),
		Editable: t.Pack == "",
	}
}
