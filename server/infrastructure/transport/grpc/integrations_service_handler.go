package grpc

import (
	"context"
	"errors"
	"net/url"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/integrations"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	integrationsv1 "github.com/DaanV2/mechanus/server/proto/integrations/v1"
	"github.com/DaanV2/mechanus/server/proto/integrations/v1/integrationsv1connect"
)

var _ integrationsv1connect.IntegrationServiceHandler = &IntegrationServiceHandler{}

// IntegrationServiceHandler lets operators set up the integrations. No response holds a secret.
type IntegrationServiceHandler struct {
	integrations *integrations.Service
}

// NewIntegrationServiceHandler creates a new IntegrationServiceHandler.
func NewIntegrationServiceHandler(service *integrations.Service) *IntegrationServiceHandler {
	return &IntegrationServiceHandler{integrations: service}
}

// List implements integrationsv1connect.IntegrationServiceHandler.
func (h *IntegrationServiceHandler) List(ctx context.Context, _ *connect.Request[integrationsv1.ListIntegrationsRequest]) (*connect.Response[integrationsv1.ListIntegrationsResponse], error) {
	if _, err := requireRole(ctx, roles.Operator); err != nil {
		return nil, err
	}

	list, err := h.integrations.List(ctx)
	if err != nil {
		return nil, h.toError(ctx, err)
	}
	result := &integrationsv1.ListIntegrationsResponse{}
	for i := range list {
		result.Integrations = append(result.Integrations, toIntegration(&list[i]))
	}

	return connect.NewResponse(result), nil
}

// SaveHue implements integrationsv1connect.IntegrationServiceHandler.
func (h *IntegrationServiceHandler) SaveHue(ctx context.Context, req *connect.Request[integrationsv1.SaveHueRequest]) (*connect.Response[integrationsv1.SaveHueResponse], error) {
	user, err := requireRole(ctx, roles.Operator)
	if err != nil {
		return nil, err
	}

	saved, err := h.integrations.SaveHue(ctx, user.Claims.ID, integrations.HueSettings{
		Bridge: req.Msg.GetBridge(),
		AppKey: req.Msg.GetAppKey(),
	})
	if err != nil {
		return nil, h.toError(ctx, err)
	}

	return connect.NewResponse(&integrationsv1.SaveHueResponse{Integration: toIntegration(&saved)}), nil
}

// SaveMqtt implements integrationsv1connect.IntegrationServiceHandler.
func (h *IntegrationServiceHandler) SaveMqtt(ctx context.Context, req *connect.Request[integrationsv1.SaveMqttRequest]) (*connect.Response[integrationsv1.SaveMqttResponse], error) {
	user, err := requireRole(ctx, roles.Operator)
	if err != nil {
		return nil, err
	}

	saved, err := h.integrations.SaveMQTT(ctx, user.Claims.ID, integrations.MQTTSettings{
		Broker:   req.Msg.GetBroker(),
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
	})
	if err != nil {
		return nil, h.toError(ctx, err)
	}

	return connect.NewResponse(&integrationsv1.SaveMqttResponse{Integration: toIntegration(&saved)}), nil
}

// Remove implements integrationsv1connect.IntegrationServiceHandler.
func (h *IntegrationServiceHandler) Remove(ctx context.Context, req *connect.Request[integrationsv1.RemoveIntegrationRequest]) (*connect.Response[integrationsv1.RemoveIntegrationResponse], error) {
	user, err := requireRole(ctx, roles.Operator)
	if err != nil {
		return nil, err
	}

	if err := h.integrations.Remove(ctx, user.Claims.ID, req.Msg.GetId()); err != nil {
		return nil, h.toError(ctx, err)
	}

	return connect.NewResponse(&integrationsv1.RemoveIntegrationResponse{}), nil
}

// DiscoverHueBridges implements integrationsv1connect.IntegrationServiceHandler.
func (h *IntegrationServiceHandler) DiscoverHueBridges(ctx context.Context, _ *connect.Request[integrationsv1.DiscoverHueBridgesRequest]) (*connect.Response[integrationsv1.DiscoverHueBridgesResponse], error) {
	if _, err := requireRole(ctx, roles.Operator); err != nil {
		return nil, err
	}

	bridges, err := h.integrations.Discover(ctx)
	if err != nil {
		return nil, h.toError(ctx, err)
	}
	result := &integrationsv1.DiscoverHueBridgesResponse{}
	for _, b := range bridges {
		result.Bridges = append(result.Bridges, &integrationsv1.HueBridge{Id: b.ID, Name: b.Name, Address: b.Address})
	}

	return connect.NewResponse(result), nil
}

// PairHue implements integrationsv1connect.IntegrationServiceHandler.
func (h *IntegrationServiceHandler) PairHue(ctx context.Context, req *connect.Request[integrationsv1.PairHueRequest]) (*connect.Response[integrationsv1.PairHueResponse], error) {
	user, err := requireRole(ctx, roles.Operator)
	if err != nil {
		return nil, err
	}

	paired, err := h.integrations.Pair(ctx, user.Claims.ID, req.Msg.GetBridge())
	if errors.Is(err, integrations.ErrLinkButton) {
		return connect.NewResponse(&integrationsv1.PairHueResponse{ButtonNotPressed: true}), nil
	}
	if err != nil {
		return nil, h.toError(ctx, err)
	}

	return connect.NewResponse(&integrationsv1.PairHueResponse{Integration: toIntegration(&paired)}), nil
}

func (h *IntegrationServiceHandler) toError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, integrations.ErrUnknownIntegration):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, integrations.ErrInvalidSettings), errors.Is(err, integrations.ErrSecretRequired):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, integrations.ErrManagedByServer):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, integrations.ErrBridge):
		return connect.NewError(connect.CodeUnavailable, err)
	default:
		logging.From(ctx).Error("integration request failed", "error", err)

		return connect.NewError(connect.CodeInternal, errors.New("the integration request failed"))
	}
}

func toIntegration(i *integrations.Integration) *integrationsv1.Integration {
	sources := map[integrations.Source]integrationsv1.IntegrationSource{
		integrations.SourceNone:   integrationsv1.IntegrationSource_INTEGRATION_SOURCE_NONE,
		integrations.SourceSaved:  integrationsv1.IntegrationSource_INTEGRATION_SOURCE_SAVED,
		integrations.SourceServer: integrationsv1.IntegrationSource_INTEGRATION_SOURCE_SERVER,
	}
	states := map[integrations.State]integrationsv1.IntegrationState{
		integrations.StateNotConfigured: integrationsv1.IntegrationState_INTEGRATION_STATE_NOT_CONFIGURED,
		integrations.StateConnecting:    integrationsv1.IntegrationState_INTEGRATION_STATE_CONNECTING,
		integrations.StateConnected:     integrationsv1.IntegrationState_INTEGRATION_STATE_CONNECTED,
		integrations.StateUnreachable:   integrationsv1.IntegrationState_INTEGRATION_STATE_UNREACHABLE,
	}

	return &integrationsv1.Integration{
		Id:        i.ID,
		Source:    sources[i.Source],
		State:     states[i.State],
		Error:     i.Error,
		Address:   withoutCredentials(i.Address),
		Username:  i.Username,
		HasSecret: i.HasSecret,
	}
}

// withoutCredentials removes a login from an address, the server configuration may hold one in the broker address.
func withoutCredentials(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.User == nil {
		return address
	}
	u.User = nil

	return u.String()
}
