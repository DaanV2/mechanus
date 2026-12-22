package grpc

import (
	"context"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
)

// SetHandout implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SetHandout(ctx context.Context, req *connect.Request[scenesv1.SetHandoutRequest]) (*connect.Response[scenesv1.SetHandoutResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}

	return s.setHandout(ctx, jwt, strings.TrimSpace(req.Msg.GetEntryId()))
}

// setHandout shows the entry on the info boards, the caller has done the checks.
func (s *SceneServiceHandler) setHandout(ctx context.Context, jwt authentication.JWTContext, entryID string) (*connect.Response[scenesv1.SetHandoutResponse], error) {
	logger := SceneLogger.From(ctx, "userId", jwt.Claims.User.ID, "entryId", entryID)

	t, err := s.scenes.ShowHandout(ctx, entryID)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not set the handout", "error", err)

		return nil, failed
	}
	what := "showing handout"
	if entryID == "" {
		what = "cleared handout"
	}
	logger.Info(what, "sceneId", t.To.SceneID, "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SetHandoutResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}
