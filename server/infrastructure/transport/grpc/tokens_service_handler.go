package grpc

import (
	"context"
	"errors"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/tokens"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	tokensv1 "github.com/DaanV2/mechanus/server/proto/tokens/v1"
	"github.com/DaanV2/mechanus/server/proto/tokens/v1/tokensv1connect"
)

var _ tokensv1connect.TokenServiceHandler = &TokenServiceHandler{}

// TokenLogger is the logger of the token service.
var TokenLogger = logging.Prefixed("tokens")

var errTokenFailure = errors.New("could not change the token, see the server log")

// TokenServiceHandler lets GMs edit the shared tokens.
type TokenServiceHandler struct {
	tokens *tokens.Service
}

// NewTokenServiceHandler creates a new TokenServiceHandler.
func NewTokenServiceHandler(tokenService *tokens.Service) *TokenServiceHandler {
	return &TokenServiceHandler{tokens: tokenService}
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
	list, err := h.tokens.List(ctx)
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

	if err := h.tokens.Save(ctx, token, create); err != nil {
		return nil, tokenError(ctx, err)
	}
	logger.Info("saved shared token", "created", create)

	saved := &scenes.SharedToken{Ref: token.ID, Token: *token}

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
	if err := h.tokens.Delete(ctx, id); err != nil {
		return nil, tokenError(ctx, err)
	}
	TokenLogger.From(ctx).Info("deleted shared token", "token", id, "userId", jwt.Claims.User.ID)

	return connect.NewResponse(&tokensv1.DeleteTokenResponse{}), nil
}

// tokenError turns an error of the token store into one of the API, logging the failures of the server.
func tokenError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, scenes.ErrInvalidToken), errors.Is(err, scenes.ErrInvalidTokenImage):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, scenes.ErrTokenNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, scenes.ErrTokenExists):
		return connect.NewError(connect.CodeAlreadyExists, err)
	case errors.Is(err, resources.ErrDuplicateID):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	TokenLogger.From(ctx).Error("could not change a shared token", "error", err)

	return connect.NewError(connect.CodeInternal, errTokenFailure)
}

func toSharedToken(t *scenes.SharedToken) *tokensv1.SharedToken {
	return &tokensv1.SharedToken{
		Id:       t.Ref,
		Name:     t.Token.Name,
		Looks:    fromLooks(t.Token.Looks),
		Editable: t.Pack == "",
	}
}
