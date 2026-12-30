package screens

import (
	"context"
	"errors"
	"fmt"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	access "github.com/DaanV2/mechanus/server/engine/screens"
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

// errNoFogChange is reported for a fog message that changes nothing.
var errNoFogChange = errors.New("no fog change given")

// MessageHandler handles what screens send: it decodes their messages, hands the play actions to the
// [SceneController] and queues the answers. What screens are told is up to the [ScreenManager].
type MessageHandler struct {
	controller SceneController
}

// NewMessageHandler returns a handler that has the play actions carried out by the controller.
func NewMessageHandler(controller SceneController) *MessageHandler {
	return &MessageHandler{controller: controller}
}

// Connect adds the connection to the screen, and handles what it sends until it ends. It doesn't block.
func (h *MessageHandler) Connect(ctx context.Context, screen *ScreenHandler, conn *ScreenConn) {
	screen.AddListener(ctx, conn, func(ctx context.Context, listener *ScreenConn, msg *screensv1.ClientMessages) error {
		return h.handleMessages(ctx, screen, listener, msg)
	})
}

// handleMessages processes a batch of client messages from a listener.
func (h *MessageHandler) handleMessages(ctx context.Context, screen *ScreenHandler, listener *ScreenConn, msg *screensv1.ClientMessages) error {
	var err error

	for _, v := range msg.GetAction() {
		err = errors.Join(err, h.handleMessage(ctx, screen, listener, v))
	}

	return err
}

// handleMessage processes a single client message of a listener and queues the responses for it.
func (h *MessageHandler) handleMessage(ctx context.Context, screen *ScreenHandler, listener *ScreenConn, msg *screensv1.ClientMessage) error {
	// Non block read to see if we need to stop
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	act := msg.GetAction()
	if act == nil {
		return nil
	}

	ctx, span := traceMessage(ctx, screen.id, listener, msg)
	defer span.End()

	var response []*screensv1.ServerMessage
	var err error
	switch v := act.(type) {
	case *screensv1.ClientMessage_Ping:
		response = h.handlePing(ctx, screen, listener, v.Ping)
	case *screensv1.ClientMessage_Measure:
		response = h.handleMeasure(ctx, screen, listener, v.Measure)
	case *screensv1.ClientMessage_InitialSetupRequest:
		err = screen.SendInitialSetup(ctx, listener, msg.GetId())
	case *screensv1.ClientMessage_MoveEntity:
		response = h.handleMoveEntity(ctx, screen, listener, v.MoveEntity)
	case *screensv1.ClientMessage_SetCamera:
		response = h.handleSetCamera(ctx, screen, listener, v.SetCamera)
	case *screensv1.ClientMessage_ChangeFog:
		response = h.handleChangeFog(ctx, screen, listener, v.ChangeFog)
	}
	if err == nil {
		err = listener.reply(ctx, msg.GetId(), response)
	}
	if err != nil {
		xtrace.Fail(span, err)
	}

	return err
}

// handleMoveEntity hands a token move to the scene controller.
func (h *MessageHandler) handleMoveEntity(ctx context.Context, screen *ScreenHandler, listener *ScreenConn, msg *screensv1.MoveEntity) []*screensv1.ServerMessage {
	pos := msg.GetPosition()
	err := h.controller.MoveEntity(ctx, listener.info, screen.id, msg.GetEntityId(), vectors.Vector2D{X: pos.GetX(), Y: pos.GetY()})

	return actionResult(ctx, screen, "move entity", err)
}

// handleSetCamera hands a camera move to the scene controller.
func (h *MessageHandler) handleSetCamera(ctx context.Context, screen *ScreenHandler, listener *ScreenConn, msg *screensv1.SetCamera) []*screensv1.ServerMessage {
	c := msg.GetCamera()
	camera := state.Camera{
		Center: vectors.Vector2D{X: c.GetCenter().GetX(), Y: c.GetCenter().GetY()},
		Zoom:   c.GetZoom(),
	}
	err := h.controller.SetCamera(ctx, listener.info, screen.id, camera)

	return actionResult(ctx, screen, "set camera", err)
}

// handleChangeFog hands a fog change to the scene controller.
func (h *MessageHandler) handleChangeFog(ctx context.Context, screen *ScreenHandler, listener *ScreenConn, msg *screensv1.ChangeFog) []*screensv1.ServerMessage {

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

	return actionResult(ctx, screen, "change fog", h.controller.ChangeFog(ctx, listener.info, screen.id, change))
}

// handlePing hands a ping to the scene controller. Who pinged is up to the server, not the message.
func (h *MessageHandler) handlePing(ctx context.Context, screen *ScreenHandler, listener *ScreenConn, msg *screensv1.Ping) []*screensv1.ServerMessage {
	err := h.controller.Ping(ctx, listener.info, screen.id, vectors.Vector2D{X: float64(msg.GetX()), Y: float64(msg.GetY())})

	return actionResult(ctx, screen, "ping", err)
}

// handleMeasure hands a ruler to the scene controller.
func (h *MessageHandler) handleMeasure(ctx context.Context, screen *ScreenHandler, listener *ScreenConn, msg *screensv1.Measure) []*screensv1.ServerMessage {
	err := h.controller.Measure(ctx, listener.info, screen.id, scenes.Measurement{
		ID:    msg.GetId(),
		Start: vectors.Vector2D{X: msg.GetStartX(), Y: msg.GetStartY()},
		End:   vectors.Vector2D{X: msg.GetEndX(), Y: msg.GetEndY()},
		Done:  msg.GetDone(),
	})

	return actionResult(ctx, screen, "measure", err)
}

func actionResult(ctx context.Context, screen *ScreenHandler, action string, err error) []*screensv1.ServerMessage {
	if err == nil {
		return nil
	}

	span := trace.SpanFromContext(ctx)
	if refused, ok := errors.AsType[*RefusedError](err); ok {
		span.SetAttributes(attribute.String("screen.action.refused", refused.Code.String()))
		screen.logger.From(ctx).Debug("action refused", "action", action, "error", err)
	} else {
		xtrace.Fail(span, err)
		screen.logger.From(ctx).Error("action failed", "action", action, "error", err)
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
