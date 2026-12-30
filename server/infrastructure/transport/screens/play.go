package screens

import (
	"context"
	"errors"
	"fmt"

	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// SceneController carries out the play actions screens send, such as moving a token or the camera.
// The screen ID is the device ID of the screen the connection looks at. A refused action returns a
// [RefusedError], which is sent back to the client; any other error is reported as an internal error.
// Neither closes the connection.
type SceneController interface {
	MoveEntity(ctx context.Context, conn *access.ConnectionInfo, screenID, entityID string, position vectors.Vector2D) error
	SetCamera(ctx context.Context, conn *access.ConnectionInfo, screenID string, camera state.Camera) error
	ChangeFog(ctx context.Context, conn *access.ConnectionInfo, screenID string, change FogChange) error
	Ping(ctx context.Context, conn *access.ConnectionInfo, screenID string, position vectors.Vector2D) error
	Measure(ctx context.Context, conn *access.ConnectionInfo, screenID string, measurement scenes.Measurement) error
}

// RefusedError is an action that was refused, with the reason the client is told.
type RefusedError struct {
	Code screensv1.ActionErrorCode
	Err  error
}

// Refuse returns a [RefusedError].
func Refuse(code screensv1.ActionErrorCode, err error) error {
	return &RefusedError{Code: code, Err: err}
}

func (e *RefusedError) Error() string {
	return fmt.Sprintf("refused (%s): %v", e.Code, e.Err)
}

func (e *RefusedError) Unwrap() error {
	return e.Err
}

// errNoController is reported when a play action arrives on a server without a scene controller.
var errNoController = errors.New("play actions are not available")

// errNoFogChange is reported for a fog message that changes nothing.
var errNoFogChange = errors.New("no fog change given")

// HandleMoveEntity hands a token move to the scene controller.
func (s *ScreenHandler) HandleMoveEntity(ctx context.Context, listener *ScreenConn, msg *screensv1.MoveEntity) []*screensv1.ServerMessage {
	ctrl := s.control()
	if ctrl == nil {
		return actionError(Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, errNoController))
	}
	pos := msg.GetPosition()
	err := ctrl.MoveEntity(ctx, listener.info, s.id, msg.GetEntityId(), vectors.Vector2D{X: pos.GetX(), Y: pos.GetY()})

	return s.actionResult(ctx, "move entity", err)
}

// HandleSetCamera hands a camera move to the scene controller.
func (s *ScreenHandler) HandleSetCamera(ctx context.Context, listener *ScreenConn, msg *screensv1.SetCamera) []*screensv1.ServerMessage {
	ctrl := s.control()
	if ctrl == nil {
		return actionError(Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, errNoController))
	}
	c := msg.GetCamera()
	camera := state.Camera{
		Center: vectors.Vector2D{X: c.GetCenter().GetX(), Y: c.GetCenter().GetY()},
		Zoom:   c.GetZoom(),
	}
	err := ctrl.SetCamera(ctx, listener.info, s.id, camera)

	return s.actionResult(ctx, "set camera", err)
}

// HandleChangeFog hands a fog change to the scene controller.
func (s *ScreenHandler) HandleChangeFog(ctx context.Context, listener *ScreenConn, msg *screensv1.ChangeFog) []*screensv1.ServerMessage {
	ctrl := s.control()
	if ctrl == nil {
		return actionError(Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, errNoController))
	}

	var change FogChange
	switch v := msg.GetChange().(type) {
	case *screensv1.ChangeFog_Enabled:
		change.Enabled = &v.Enabled
	case *screensv1.ChangeFog_Shape:
		shape := scenes.FogShape{Reveal: v.Shape.GetReveal()}
		for _, p := range v.Shape.GetPoint() {
			shape.Points = append(shape.Points, vectors.Vector2D{X: p.GetX(), Y: p.GetY()})
		}
		change.Shape = &shape
	case *screensv1.ChangeFog_Reset_:
		change.Reset = v.Reset_
	}
	if change == (FogChange{}) {
		return actionError(Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_INVALID_ARGUMENT, errNoFogChange))
	}

	return s.actionResult(ctx, "change fog", ctrl.ChangeFog(ctx, listener.info, s.id, change))
}

// HandlePing hands a ping to the scene controller. Who pinged is up to the server, not the message.
func (s *ScreenHandler) HandlePing(ctx context.Context, listener *ScreenConn, msg *screensv1.Ping) []*screensv1.ServerMessage {
	ctrl := s.control()
	if ctrl == nil {
		return actionError(Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, errNoController))
	}
	err := ctrl.Ping(ctx, listener.info, s.id, vectors.Vector2D{X: float64(msg.GetX()), Y: float64(msg.GetY())})

	return s.actionResult(ctx, "ping", err)
}

// HandleMeasure hands a ruler to the scene controller.
func (s *ScreenHandler) HandleMeasure(ctx context.Context, listener *ScreenConn, msg *screensv1.Measure) []*screensv1.ServerMessage {
	ctrl := s.control()
	if ctrl == nil {
		return actionError(Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, errNoController))
	}
	err := ctrl.Measure(ctx, listener.info, s.id, scenes.Measurement{
		ID:    msg.GetId(),
		Start: vectors.Vector2D{X: msg.GetStartX(), Y: msg.GetStartY()},
		End:   vectors.Vector2D{X: msg.GetEndX(), Y: msg.GetEndY()},
		Done:  msg.GetDone(),
	})

	return s.actionResult(ctx, "measure", err)
}

func (s *ScreenHandler) actionResult(ctx context.Context, action string, err error) []*screensv1.ServerMessage {
	if err == nil {
		return nil
	}

	span := trace.SpanFromContext(ctx)
	if refused, ok := errors.AsType[*RefusedError](err); ok {
		span.SetAttributes(attribute.String("screen.action.refused", refused.Code.String()))
		s.logger.From(ctx).Debug("action refused", "action", action, "error", err)
	} else {
		xtrace.Fail(span, err)
		s.logger.From(ctx).Error("action failed", "action", action, "error", err)
	}

	return actionError(err)
}

func actionError(err error) []*screensv1.ServerMessage {
	code := screensv1.ActionErrorCode_ACTION_ERROR_CODE_INTERNAL
	message := "internal error"
	if refused, ok := errors.AsType[*RefusedError](err); ok {
		code = refused.Code
		message = refused.Err.Error()
	}

	return []*screensv1.ServerMessage{{
		Action: &screensv1.ServerMessage_ActionError{
			ActionError: &screensv1.ActionError{Code: code, Message: message},
		},
	}}
}

// MoveEntity moves an entity's token on the screen and sends it to every listener that may see it. A token that moves
// into the fog is removed for everyone but GMs. Returns false, and sends nothing, when the screen doesn't draw the
// entity.
func (s *ScreenHandler) MoveEntity(ctx context.Context, entityID string, position vectors.Vector2D) bool {
	s.stateLock.Lock()
	defer s.stateLock.Unlock()

	for _, layer := range s.state.Layers {
		e, ok := layer.Entities[entityID]
		if !ok {
			continue
		}
		wasFogged := s.state.Fogged(e)
		e.Position = position

		s.broadcastByViewer(ctx, func(gm bool) []*screensv1.ServerMessage {
			switch {
			case gm || !s.state.Fogged(e):
				return []*screensv1.ServerMessage{updateMessage(layer.ID, e)}
			case !wasFogged:
				return []*screensv1.ServerMessage{removeMessage(layer.ID, e.ID)}
			default:
				return nil // It stays in the fog, its position is nobody else's business
			}
		})

		return true
	}

	return false
}

// SetCamera moves the part of the view
func (s *ScreenHandler) SetCamera(ctx context.Context, camera state.Camera) {
	s.stateLock.Lock()
	defer s.stateLock.Unlock()

	s.state.Camera = &camera
	s.Broadcast(ctx, &screensv1.ServerMessage{
		Action: &screensv1.ServerMessage_CameraUpdate{CameraUpdate: camera.ToProto()},
	})
}

func (s *ScreenHandler) control() SceneController {
	if s.controller == nil {
		return nil
	}

	return s.controller()
}
