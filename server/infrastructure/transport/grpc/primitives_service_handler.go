package grpc

import (
	"context"
	"errors"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/primitives"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	"github.com/DaanV2/mechanus/server/proto/scenes/v1/scenesv1connect"
)

var _ scenesv1connect.PrimitiveServiceHandler = &PrimitiveServiceHandler{}

// PrimitiveLogger logs the changes to bars and conditions.
const PrimitiveLogger logging.Prefixed = "grpc-primitives"

var barVisibilities = map[scenesv1.BarVisibility]scenes.BarVisibility{
	scenesv1.BarVisibility_BAR_VISIBILITY_EVERYONE: scenes.BarEveryone,
	scenesv1.BarVisibility_BAR_VISIBILITY_OWNER:    scenes.BarOwner,
	scenesv1.BarVisibility_BAR_VISIBILITY_GM:       scenes.BarGM,
}

// PrimitiveServiceHandler implements the primitives gRPC service.
type PrimitiveServiceHandler struct {
	primitives *primitives.Service
}

// NewPrimitiveServiceHandler creates a new PrimitiveServiceHandler.
func NewPrimitiveServiceHandler(service *primitives.Service) *PrimitiveServiceHandler {
	return &PrimitiveServiceHandler{primitives: service}
}

// GetDefinitions implements scenesv1connect.PrimitiveServiceHandler.
func (s *PrimitiveServiceHandler) GetDefinitions(ctx context.Context, req *connect.Request[scenesv1.GetDefinitionsRequest]) (*connect.Response[scenesv1.GetDefinitionsResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	definitions, err := s.primitives.Definitions(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, primitiveFailed(ctx, "could not read the bars and conditions", err)
	}

	return connect.NewResponse(&scenesv1.GetDefinitionsResponse{Definitions: toDefinitions(definitions)}), nil
}

// SetDefinitions implements scenesv1connect.PrimitiveServiceHandler.
func (s *PrimitiveServiceHandler) SetDefinitions(ctx context.Context, req *connect.Request[scenesv1.SetDefinitionsRequest]) (*connect.Response[scenesv1.SetDefinitionsResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}

	campaignID := req.Msg.GetCampaignId()
	saved, err := s.primitives.SetDefinitions(ctx, campaignID, fromDefinitions(req.Msg.GetDefinitions()))
	if err != nil {
		return nil, primitiveFailed(ctx, "could not save the bars and conditions", err, "campaignId", campaignID)
	}
	PrimitiveLogger.From(ctx, "campaignId", campaignID, "userId", jwt.Claims.User.ID).
		Info("changed the bars and conditions", "bars", len(saved.Bars), "conditions", len(saved.Conditions))

	return connect.NewResponse(&scenesv1.SetDefinitionsResponse{Definitions: toDefinitions(saved)}), nil
}

// ListEntityValues implements scenesv1connect.PrimitiveServiceHandler.
func (s *PrimitiveServiceHandler) ListEntityValues(ctx context.Context, _ *connect.Request[scenesv1.ListEntityValuesRequest]) (*connect.Response[scenesv1.ListEntityValuesResponse], error) {
	jwt, err := requireAuthenticated(ctx)
	if err != nil {
		return nil, err
	}

	entities, definitions, err := s.primitives.Entities(ctx, callerOf(jwt))
	if err != nil {
		return nil, primitiveFailed(ctx, "could not read the values of the entities", err)
	}

	result := make([]*scenesv1.EntityValues, 0, len(entities))
	for i := range entities {
		e := &entities[i]
		pe := &scenesv1.EntityValues{EntityId: e.ID, Name: e.Name, Hidden: e.Hidden, Controlled: e.Controlled}
		for _, b := range e.Shown.Bars {
			pe.Bars = append(pe.Bars, &scenesv1.EntityBar{BarId: b.ID, Value: &scenesv1.BarValue{
				Current: int32(b.Current), //nolint:gosec // G115 values are bounded by scenes.MaxBarValue
				Max:     int32(b.Max),     //nolint:gosec // G115 values are bounded by scenes.MaxBarValue
			}})
		}
		for _, c := range e.Shown.Conditions {
			pe.Conditions = append(pe.Conditions, &scenesv1.EntityCondition{
				ConditionId: c.ID,
				Rounds:      int32(c.Rounds), //nolint:gosec // G115 rounds are bounded by scenes.MaxRounds
			})
		}
		result = append(result, pe)
	}

	return connect.NewResponse(&scenesv1.ListEntityValuesResponse{Entities: result, Definitions: toDefinitions(definitions)}), nil
}

// SetBar implements scenesv1connect.PrimitiveServiceHandler.
func (s *PrimitiveServiceHandler) SetBar(ctx context.Context, req *connect.Request[scenesv1.SetBarRequest]) (*connect.Response[scenesv1.SetBarResponse], error) {
	jwt, err := requireAuthenticated(ctx)
	if err != nil {
		return nil, err
	}

	var value *scenes.BarValue
	if v := req.Msg.GetValue(); v != nil {
		value = &scenes.BarValue{Current: int(v.GetCurrent()), Max: int(v.GetMax())}
	}
	entityID, barID := req.Msg.GetEntityId(), req.Msg.GetBarId()
	fields := []any{"entityId", entityID, "barId", barID, "userId", jwt.Claims.User.ID}
	if err := s.primitives.SetBar(ctx, callerOf(jwt), entityID, barID, value); err != nil {
		return nil, primitiveFailed(ctx, "could not change a bar", err, fields...)
	}
	PrimitiveLogger.From(ctx, fields...).Info("changed a bar", "removed", value == nil)

	return connect.NewResponse(&scenesv1.SetBarResponse{}), nil
}

// SetCondition implements scenesv1connect.PrimitiveServiceHandler.
func (s *PrimitiveServiceHandler) SetCondition(ctx context.Context, req *connect.Request[scenesv1.SetConditionRequest]) (*connect.Response[scenesv1.SetConditionResponse], error) {
	jwt, err := requireAuthenticated(ctx)
	if err != nil {
		return nil, err
	}

	var rounds *int
	if req.Msg.Rounds != nil {
		rounds = new(int(req.Msg.GetRounds()))
	}
	entityID, conditionID := req.Msg.GetEntityId(), req.Msg.GetConditionId()
	fields := []any{"entityId", entityID, "conditionId", conditionID, "userId", jwt.Claims.User.ID}
	if err := s.primitives.SetCondition(ctx, callerOf(jwt), entityID, conditionID, rounds); err != nil {
		return nil, primitiveFailed(ctx, "could not change a condition", err, fields...)
	}
	PrimitiveLogger.From(ctx, fields...).Info("changed a condition", "removed", rounds == nil)

	return connect.NewResponse(&scenesv1.SetConditionResponse{}), nil
}

// NextRound implements scenesv1connect.PrimitiveServiceHandler.
func (s *PrimitiveServiceHandler) NextRound(ctx context.Context, _ *connect.Request[scenesv1.NextRoundRequest]) (*connect.Response[scenesv1.NextRoundResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}

	if err := s.primitives.NextRound(ctx); err != nil {
		return nil, primitiveFailed(ctx, "could not start the next round", err)
	}
	PrimitiveLogger.From(ctx, "userId", jwt.Claims.User.ID).Info("started the next round")

	return connect.NewResponse(&scenesv1.NextRoundResponse{}), nil
}

// primitiveFailed logs why a request failed, and returns the error to answer with.
func primitiveFailed(ctx context.Context, message string, err error, fields ...any) error {
	var failed error
	switch {
	case errors.Is(err, scenes.ErrNotController):
		failed = connect.NewError(connect.CodePermissionDenied, err)
	case errors.Is(err, scenes.ErrBarNotFound), errors.Is(err, scenes.ErrConditionNotFound):
		failed = connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, scenes.ErrInvalidValue), errors.Is(err, scenes.ErrInvalidDefinition):
		failed = connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, appscenes.ErrSceneSwitched), errors.Is(err, scenes.ErrEntityLinked):
		failed = connect.NewError(connect.CodeAborted, err)
	case persistence.IsNotExist(err):
		failed = connect.NewError(connect.CodeNotFound, ErrCampaignNotFound)
	default:
		failed = sceneError(err)
	}
	logger := PrimitiveLogger.From(ctx, fields...)
	logger.Helper()
	logger.Log(failureLevel(failed), strings.TrimSpace(message), "error", err)

	return failed
}

func toDefinitions(d scenes.Definitions) *scenesv1.Definitions {
	result := &scenesv1.Definitions{}
	for _, b := range d.Bars {
		pb := &scenesv1.BarDefinition{Id: b.ID, Name: b.Name}
		for k, v := range barVisibilities {
			if v == b.Visibility {
				pb.Visibility = k
			}
		}
		result.Bars = append(result.Bars, pb)
	}
	for _, c := range d.Conditions {
		result.Conditions = append(result.Conditions, &scenesv1.ConditionDefinition{Id: c.ID, Name: c.Name, Icon: c.Icon})
	}

	return result
}

// fromDefinitions converts the message, an unspecified visibility is refused when the definitions are checked.
func fromDefinitions(d *scenesv1.Definitions) scenes.Definitions {
	result := scenes.Definitions{}
	for _, b := range d.GetBars() {
		result.Bars = append(result.Bars, scenes.BarDefinition{ID: b.GetId(), Name: strings.TrimSpace(b.GetName()), Visibility: barVisibilities[b.GetVisibility()]})
	}
	for _, c := range d.GetConditions() {
		result.Conditions = append(result.Conditions, scenes.ConditionDefinition{ID: c.GetId(), Name: strings.TrimSpace(c.GetName()), Icon: c.GetIcon()})
	}

	return result
}
