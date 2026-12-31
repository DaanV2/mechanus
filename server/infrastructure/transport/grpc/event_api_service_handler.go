package grpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	eventsv1 "github.com/DaanV2/mechanus/server/proto/events/v1"
	"github.com/DaanV2/mechanus/server/proto/events/v1/eventsv1connect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ eventsv1connect.EventApiServiceHandler = &EventAPIServiceHandler{}

// EventAPILogger logs the management of the event API.
const EventAPILogger logging.Prefixed = "grpc-event-api"

// EventAPIServiceHandler lets admins manage the API tokens, and GMs read the messages of external clients.
type EventAPIServiceHandler struct {
	tokens   *eventapi.Tokens
	messages *eventapi.Messages
}

// NewEventAPIServiceHandler creates a new EventAPIServiceHandler.
func NewEventAPIServiceHandler(tokens *eventapi.Tokens, messages *eventapi.Messages) *EventAPIServiceHandler {
	return &EventAPIServiceHandler{tokens: tokens, messages: messages}
}

// CreateToken implements eventsv1connect.EventApiServiceHandler, for admins.
func (h *EventAPIServiceHandler) CreateToken(ctx context.Context, req *connect.Request[eventsv1.CreateTokenRequest]) (*connect.Response[eventsv1.CreateTokenResponse], error) {
	jwt, err := requireRole(ctx, roles.Admin)
	if err != nil {
		return nil, err
	}

	return h.createToken(ctx, req.Msg, jwt.Claims.User.ID)
}

// createToken creates the token on behalf of the admin, the caller has done the checks.
func (h *EventAPIServiceHandler) createToken(ctx context.Context, req *eventsv1.CreateTokenRequest, adminID string) (*connect.Response[eventsv1.CreateTokenResponse], error) {
	if req.GetExpiresAt() == nil {
		return nil, h.toError(ctx, eventapi.ErrExpiryInvalid)
	}
	token, credential, err := h.tokens.Create(ctx, req.GetName(), fromScopes(req.GetScopes()), req.GetExpiresAt().AsTime(), adminID)
	if err != nil {
		return nil, h.toError(ctx, err)
	}

	return connect.NewResponse(&eventsv1.CreateTokenResponse{ApiToken: toAPIToken(&token), Token: credential}), nil
}

// ListTokens implements eventsv1connect.EventApiServiceHandler, for admins.
func (h *EventAPIServiceHandler) ListTokens(ctx context.Context, _ *connect.Request[eventsv1.ListTokensRequest]) (*connect.Response[eventsv1.ListTokensResponse], error) {
	if _, err := requireRole(ctx, roles.Admin); err != nil {
		return nil, err
	}

	return h.listTokens(ctx)
}

// listTokens returns every token, the caller has done the checks.
func (h *EventAPIServiceHandler) listTokens(ctx context.Context) (*connect.Response[eventsv1.ListTokensResponse], error) {
	tokens, err := h.tokens.List(ctx)
	if err != nil {
		return nil, h.toError(ctx, err)
	}
	result := make([]*eventsv1.ApiToken, 0, len(tokens))
	for i := range tokens {
		result = append(result, toAPIToken(&tokens[i]))
	}

	return connect.NewResponse(&eventsv1.ListTokensResponse{Tokens: result}), nil
}

// RevokeToken implements eventsv1connect.EventApiServiceHandler, for admins.
func (h *EventAPIServiceHandler) RevokeToken(ctx context.Context, req *connect.Request[eventsv1.RevokeTokenRequest]) (*connect.Response[eventsv1.RevokeTokenResponse], error) {
	jwt, err := requireRole(ctx, roles.Admin)
	if err != nil {
		return nil, err
	}

	return h.revokeToken(ctx, req.Msg.GetId(), jwt.Claims.User.ID)
}

// revokeToken revokes the token, the caller has done the checks.
func (h *EventAPIServiceHandler) revokeToken(ctx context.Context, id, adminID string) (*connect.Response[eventsv1.RevokeTokenResponse], error) {
	if err := h.tokens.Revoke(ctx, id, adminID); err != nil {
		return nil, h.toError(ctx, err)
	}

	return connect.NewResponse(&eventsv1.RevokeTokenResponse{}), nil
}

// ListMessages implements eventsv1connect.EventApiServiceHandler, for GMs.
func (h *EventAPIServiceHandler) ListMessages(ctx context.Context, _ *connect.Request[eventsv1.ListMessagesRequest]) (*connect.Response[eventsv1.ListMessagesResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	messages := h.messages.List()
	result := make([]*eventsv1.ExternalMessage, 0, len(messages))
	for _, m := range messages {
		result = append(result, &eventsv1.ExternalMessage{Id: m.ID, Sender: m.Sender, Text: m.Text, SentAt: timestamppb.New(m.SentAt)})
	}

	return connect.NewResponse(&eventsv1.ListMessagesResponse{Messages: result}), nil
}

func (h *EventAPIServiceHandler) toError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, eventapi.ErrNameInvalid), errors.Is(err, eventapi.ErrScopeInvalid), errors.Is(err, eventapi.ErrExpiryInvalid):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, eventapi.ErrTokenNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	}
	EventAPILogger.From(ctx).Error("could not manage the api tokens", "error", err)

	return connect.NewError(connect.CodeInternal, errors.New("could not manage the api tokens"))
}

func toAPIToken(token *eventapi.Token) *eventsv1.ApiToken {
	return &eventsv1.ApiToken{
		Id: token.ID, Name: token.Name, Scopes: toScopes(token.Scopes),
		CreatedAt: timestamppb.New(token.CreatedAt), ExpiresAt: timestamppb.New(token.ExpiresAt),
	}
}

// scopeNames is how each scope of the proto is named everywhere else.
var scopeNames = map[eventsv1.Scope]string{
	eventsv1.Scope_SCOPE_ALL_EVENTS:        eventapi.ScopeAllEvents,
	eventsv1.Scope_SCOPE_SCENES_EVENTS:     eventapi.EventScope(eventapi.ResourceScenes),
	eventsv1.Scope_SCOPE_CAMPAIGNS_EVENTS:  eventapi.EventScope(eventapi.ResourceCampaigns),
	eventsv1.Scope_SCOPE_CHARACTERS_EVENTS: eventapi.EventScope(eventapi.ResourceCharacters),
	eventsv1.Scope_SCOPE_JOURNALS_EVENTS:   eventapi.EventScope(eventapi.ResourceJournals),
	eventsv1.Scope_SCOPE_SESSIONS_EVENTS:   eventapi.EventScope(eventapi.ResourceSessions),
	eventsv1.Scope_SCOPE_MESSAGES_EVENTS:   eventapi.EventScope(eventapi.ResourceMessages),
	eventsv1.Scope_SCOPE_SCENES_EXECUTE:    eventapi.ScopeScenesExecute,
	eventsv1.Scope_SCOPE_MESSAGES_EXECUTE:  eventapi.ScopeMessagesExecute,
}

// fromScopes returns the names of the scopes. An unknown one becomes empty, which is refused as any unknown scope.
func fromScopes(scopes []eventsv1.Scope) []string {
	result := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		result = append(result, scopeNames[scope])
	}

	return result
}

func toScopes(names eventapi.Scopes) []eventsv1.Scope {
	result := make([]eventsv1.Scope, 0, len(names))
	for scope := eventsv1.Scope(1); int(scope) < len(eventsv1.Scope_name); scope++ {
		if names.Has(scopeNames[scope]) {
			result = append(result, scope)
		}
	}

	return result
}
