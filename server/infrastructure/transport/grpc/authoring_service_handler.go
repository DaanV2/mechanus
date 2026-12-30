package grpc

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/authoring"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	"github.com/DaanV2/mechanus/server/proto/scenes/v1/scenesv1connect"
)

var _ scenesv1connect.AuthoringServiceHandler = &AuthoringServiceHandler{}

// AuthoringLogger is the logger prefix of the authoring service.
const AuthoringLogger logging.Prefixed = "grpc-authoring"

// ScreenPreviewer builds what a screen shows for an instruction, without sending it anywhere.
type ScreenPreviewer interface {
	State(scene scenes.Ref, ins *scenes.ScreenInstruction) (*state.ScreenState, error)
}

// AuthoringServiceHandler implements the authoring gRPC service: the GM's editor of the scene and room files.
type AuthoringServiceHandler struct {
	authoring *authoring.Service
	scenes    *appscenes.SceneService
	screens   ScreenPreviewer
}

// NewAuthoringServiceHandler creates a new AuthoringServiceHandler.
func NewAuthoringServiceHandler(authoringService *authoring.Service, sceneService *appscenes.SceneService, screenPreviewer ScreenPreviewer) *AuthoringServiceHandler {
	return &AuthoringServiceHandler{authoring: authoringService, scenes: sceneService, screens: screenPreviewer}
}

// GetSceneConfig implements scenesv1connect.AuthoringServiceHandler.
func (h *AuthoringServiceHandler) GetSceneConfig(ctx context.Context, req *connect.Request[scenesv1.GetSceneConfigRequest]) (*connect.Response[scenesv1.GetSceneConfigResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return h.getSceneConfig(ctx, strings.TrimSpace(req.Msg.GetSceneId()))
}

// getSceneConfig reads the scene file, the caller has done the checks.
func (h *AuthoringServiceHandler) getSceneConfig(ctx context.Context, sceneID string) (*connect.Response[scenesv1.GetSceneConfigResponse], error) {
	cfg, revision, err := h.authoring.Scene(ctx, sceneID)
	if err != nil {
		return nil, h.fail(ctx, "could not read the scene file", err, "sceneId", sceneID)
	}
	pack, _ := resources.SplitID(cfg.ID)

	return connect.NewResponse(&scenesv1.GetSceneConfigResponse{Config: toSceneConfig(cfg), Revision: revision, ReadOnly: pack != ""}), nil
}

// SaveSceneConfig implements scenesv1connect.AuthoringServiceHandler.
func (h *AuthoringServiceHandler) SaveSceneConfig(ctx context.Context, req *connect.Request[scenesv1.SaveSceneConfigRequest]) (*connect.Response[scenesv1.SaveSceneConfigResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}
	if req.Msg.GetConfig() == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, scenes.ErrInvalidConfig)
	}

	return h.saveSceneConfig(ctx, fromSceneConfig(req.Msg.GetConfig()), req.Msg.GetRevision())
}

// saveSceneConfig writes the scene file, the caller has done the checks.
func (h *AuthoringServiceHandler) saveSceneConfig(ctx context.Context, cfg *scenes.Config, revision string) (*connect.Response[scenesv1.SaveSceneConfigResponse], error) {
	next, err := h.authoring.SaveScene(ctx, cfg, revision)
	if err != nil {
		return nil, h.fail(ctx, "could not save the scene file", err, "sceneId", cfg.ID)
	}
	AuthoringLogger.From(ctx).Info("saved scene file", "sceneId", cfg.ID, "created", revision == "")

	return connect.NewResponse(&scenesv1.SaveSceneConfigResponse{Config: toSceneConfig(cfg), Revision: next}), nil
}

// DeleteSceneConfig implements scenesv1connect.AuthoringServiceHandler.
func (h *AuthoringServiceHandler) DeleteSceneConfig(ctx context.Context, req *connect.Request[scenesv1.DeleteSceneConfigRequest]) (*connect.Response[scenesv1.DeleteSceneConfigResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return h.deleteSceneConfig(ctx, strings.TrimSpace(req.Msg.GetSceneId()), req.Msg.GetRevision())
}

// deleteSceneConfig removes the scene file, the caller has done the checks.
func (h *AuthoringServiceHandler) deleteSceneConfig(ctx context.Context, sceneID, revision string) (*connect.Response[scenesv1.DeleteSceneConfigResponse], error) {
	if err := h.authoring.DeleteScene(ctx, sceneID, revision); err != nil {
		return nil, h.fail(ctx, "could not delete the scene", err, "sceneId", sceneID)
	}
	AuthoringLogger.From(ctx).Info("deleted scene", "sceneId", sceneID)

	return connect.NewResponse(&scenesv1.DeleteSceneConfigResponse{}), nil
}

// GetRoomConfig implements scenesv1connect.AuthoringServiceHandler.
func (h *AuthoringServiceHandler) GetRoomConfig(ctx context.Context, _ *connect.Request[scenesv1.GetRoomConfigRequest]) (*connect.Response[scenesv1.GetRoomConfigResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return h.getRoomConfig(ctx)
}

// getRoomConfig reads the room file, the caller has done the checks.
func (h *AuthoringServiceHandler) getRoomConfig(ctx context.Context) (*connect.Response[scenesv1.GetRoomConfigResponse], error) {
	room, revision, err := h.authoring.Room(ctx)
	if err != nil {
		return nil, h.fail(ctx, "could not read the room file", err)
	}

	return connect.NewResponse(&scenesv1.GetRoomConfigResponse{Room: toRoomConfig(room), Revision: revision}), nil
}

// SaveRoomConfig implements scenesv1connect.AuthoringServiceHandler.
func (h *AuthoringServiceHandler) SaveRoomConfig(ctx context.Context, req *connect.Request[scenesv1.SaveRoomConfigRequest]) (*connect.Response[scenesv1.SaveRoomConfigResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}
	if req.Msg.GetRoom() == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, devices.ErrInvalidRoom)
	}

	return h.saveRoomConfig(ctx, fromRoomConfig(req.Msg.GetRoom()), req.Msg.GetRevision())
}

// saveRoomConfig writes the room file, the caller has done the checks.
func (h *AuthoringServiceHandler) saveRoomConfig(ctx context.Context, room *devices.Room, revision string) (*connect.Response[scenesv1.SaveRoomConfigResponse], error) {
	next, err := h.authoring.SaveRoom(ctx, room, revision)
	if err != nil {
		return nil, h.fail(ctx, "could not save the room file", err)
	}
	// The device configuration can hold secrets, only the IDs are logged
	AuthoringLogger.From(ctx).Info("saved room file", "deviceIds", slices.Sorted(maps.Keys(room.Devices)))

	return connect.NewResponse(&scenesv1.SaveRoomConfigResponse{Room: toRoomConfig(room), Revision: next}), nil
}

// PreviewScene implements scenesv1connect.AuthoringServiceHandler.
func (h *AuthoringServiceHandler) PreviewScene(ctx context.Context, req *connect.Request[scenesv1.PreviewSceneRequest]) (*connect.Response[scenesv1.PreviewSceneResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}
	if req.Msg.GetConfig() == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, scenes.ErrInvalidConfig)
	}

	return h.previewScene(ctx, fromSceneConfig(req.Msg.GetConfig()), req.Msg.GetVariantId())
}

// previewScene builds what every target would get, the caller has done the checks.
func (h *AuthoringServiceHandler) previewScene(ctx context.Context, cfg *scenes.Config, variantID string) (*connect.Response[scenesv1.PreviewSceneResponse], error) {
	// The ID names the folder assets are looked up in
	if pack, id := resources.SplitID(cfg.ID); !resources.ValidID(id) || (pack != "" && !resources.ValidID(pack)) {
		return nil, connect.NewError(connect.CodeInvalidArgument, scenestore.ErrInvalidID)
	}

	ref, ins, err := h.scenes.Preview(ctx, cfg, variantID)
	if err != nil {
		return nil, h.fail(ctx, "could not preview the scene", err, "sceneId", cfg.ID, "variantId", variantID)
	}

	result := &scenesv1.PreviewSceneResponse{VariantId: ref.VariantID, Instructions: toInstructionsConfig(ins)}
	for _, target := range slices.Sorted(maps.Keys(ins.Screens)) {
		screen := ins.Screens[target]
		preview := &scenesv1.ScreenPreview{Target: target}
		if built, err := h.screens.State(ref, &screen); err != nil {
			preview.Error = err.Error()
		} else {
			preview.State = built.ToProto()
		}
		result.Screens = append(result.Screens, preview)
	}

	return connect.NewResponse(result), nil
}

// fail logs a failed call and returns it as a connect error.
func (h *AuthoringServiceHandler) fail(ctx context.Context, what string, err error, fields ...any) error {
	failed := authoringError(err)
	AuthoringLogger.From(ctx, fields...).Log(failureLevel(failed), what, "error", err)

	return failed
}

func authoringError(err error) error {
	code := connect.CodeInternal
	switch {
	case errors.Is(err, scenes.ErrInvalidConfig), errors.Is(err, devices.ErrInvalidRoom), errors.Is(err, scenestore.ErrInvalidID):
		code = connect.CodeInvalidArgument
	case errors.Is(err, scenes.ErrSceneNotFound), errors.Is(err, scenes.ErrVariantNotFound):
		code = connect.CodeNotFound
	case errors.Is(err, scenes.ErrConfigChanged):
		code = connect.CodeAborted
	case errors.Is(err, scenes.ErrConfigExists):
		code = connect.CodeAlreadyExists
	case errors.Is(err, scenes.ErrConfigReadOnly), errors.Is(err, scenes.ErrConfigUnreadable), errors.Is(err, scenes.ErrSceneActive):
		code = connect.CodeFailedPrecondition
	}

	return connect.NewError(code, err)
}
