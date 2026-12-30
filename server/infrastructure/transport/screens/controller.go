package screens

import (
	"context"
	"errors"
	"fmt"

	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
)

var _ SceneController = &Controller{}

// ControllerLogger logs the play actions screens send.
const ControllerLogger logging.Prefixed = "screen-control"

// Controller carries out the play actions screens send on the active scene. It decides which scene use case a
// connection gets: GMs move every token and the camera, other users only the tokens they control, and a paired device
// acts through its touch screen, whose rights the use case decides.
// Every action needs the screen to show a battle map of the active scene.
type Controller struct {
	scenes *appscenes.SceneService
}

// NewController creates a controller acting on the given scene service.
func NewController(sceneService *appscenes.SceneService) *Controller {
	return &Controller{scenes: sceneService}
}

// MoveEntity implements [SceneController].
func (c *Controller) MoveEntity(ctx context.Context, conn *access.ConnectionInfo, screenID, entityID string, position vectors.Vector2D) error {
	var change appscenes.Change
	var actor string
	var err error
	switch {
	case isUser(conn) && conn.IsGM():
		actor = conn.ID
		change, err = c.scenes.MoveEntityOn(ctx, screenID, entityID, position)
	case isUser(conn):
		actor = conn.ID
		change, err = c.scenes.MoveControlledEntity(ctx, screenID, conn.ID, entityID, position)
	case isDevice(conn):
		change, actor, err = c.scenes.MoveEntityByTouch(ctx, screenID, conn.DeviceID, entityID, position)
	default:
		return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
			fmt.Errorf("moving tokens: %w, only logged in users can", appscenes.ErrNotAllowed))
	}
	if err != nil {
		return refusal(err)
	}
	ControllerLogger.From(ctx, "userId", actor, "entityId", entityID).
		Debug("moved entity", "x", position.X, "y", position.Y, "screenId", screenID, "deviceErrors", change.DeviceError())

	return nil
}

// Ping implements [SceneController]. Logged in users and paired devices may point things out to others.
func (c *Controller) Ping(ctx context.Context, conn *access.ConnectionInfo, screenID string, position vectors.Vector2D) error {
	var change appscenes.Change
	var err error
	switch {
	case isUser(conn):
		change, err = c.scenes.Ping(ctx, screenID, scenes.Ping{Position: position, InitiatorID: conn.ID, Name: conn.Name})
	case isDevice(conn):
		change, err = c.scenes.PingByTouch(ctx, screenID, conn.DeviceID, scenes.Ping{Position: position, InitiatorID: conn.ID})
	default:
		return mayNotPoint()
	}

	return c.shown(ctx, screenID, change, err)
}

// Measure implements [SceneController].
func (c *Controller) Measure(ctx context.Context, conn *access.ConnectionInfo, screenID string, measurement scenes.Measurement) error {
	var change appscenes.Change
	var err error
	switch {
	case isUser(conn):
		measurement.Name = conn.Name
		change, err = c.scenes.Measure(ctx, screenID, measurement)
	case isDevice(conn):
		change, err = c.scenes.MeasureByTouch(ctx, screenID, conn.DeviceID, measurement)
	default:
		return mayNotPoint()
	}

	return c.shown(ctx, screenID, change, err)
}

func mayNotPoint() error {
	return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
		fmt.Errorf("pointing at the map: %w, only logged in users and paired screens can", appscenes.ErrNotAllowed))
}

// shown is the result of showing something on the screens: a screen that could not be told is only logged.
func (c *Controller) shown(ctx context.Context, screenID string, change appscenes.Change, err error) error {
	if err != nil {
		return refusal(err)
	}
	if err := change.DeviceError(); err != nil {
		ControllerLogger.From(ctx, "screenId", screenID).Warn("not shown on every screen", "error", err)
	}

	return nil
}

// SetCamera implements [SceneController]. A paired screen moves its camera, and so may the GM. Other users
// look around on their own device, which is not sent.
func (c *Controller) SetCamera(ctx context.Context, conn *access.ConnectionInfo, screenID string, camera state.Camera) error {
	var moved appscenes.Change
	var err error
	sent := scenes.Camera{Center: camera.Center, Zoom: camera.Zoom}
	switch {
	case isDevice(conn):
		moved, err = c.scenes.SetCameraByTouch(ctx, screenID, conn.DeviceID, sent)
	case conn != nil && conn.IsGM():
		moved, err = c.scenes.SetCamera(ctx, screenID, sent)
	default:
		return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
			fmt.Errorf("moving the camera: %w, only the GM can", appscenes.ErrNotAllowed))
	}
	if err != nil {
		return refusal(err)
	}
	if err := moved.DeviceError(); err != nil {
		ControllerLogger.From(ctx, "screenId", screenID).Warn("camera not sent to every device", "error", err)
	}

	return nil
}

// ChangeFog implements SceneController. Only GMs change the fog of war.
func (c *Controller) ChangeFog(ctx context.Context, conn *access.ConnectionInfo, screenID string, change FogChange) error {
	if conn == nil || !conn.IsGM() {
		return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
			fmt.Errorf("changing the fog: %w, only the GM can", appscenes.ErrNotAllowed))
	}

	return c.changeFog(ctx, conn, screenID, change)
}

// changeFog carries out the change, the caller has done the checks.
func (c *Controller) changeFog(ctx context.Context, conn *access.ConnectionInfo, screenID string, change FogChange) error {
	var made appscenes.Change
	var err error
	var what string
	switch {
	case change.Enabled != nil:
		what = "disabled"
		made, err = c.scenes.SetFogEnabled(ctx, screenID, *change.Enabled)
		if *change.Enabled {
			what = "enabled"
		}
	case change.Shape != nil:
		what = "hid an area"
		made, err = c.scenes.AddFogShape(ctx, screenID, *change.Shape)
		if change.Shape.Reveal {
			what = "revealed an area"
		}
	default:
		what = "reset"
		made, err = c.scenes.ResetFog(ctx, screenID)
	}
	if err != nil {
		return refusal(err)
	}

	logger := ControllerLogger.From(ctx, "userId", conn.ID, "sceneId", c.scenes.Active().SceneID)
	if err := made.DeviceError(); err != nil {
		logger.Warn("fog not sent to every device", "error", err)
	}
	logger.Info("changed the fog of war", "change", what)

	return nil
}

// refusal turns the errors of an invalid action into a refusal, any other error stays internal.
func refusal(err error) error {
	switch {
	case errors.Is(err, scenes.ErrInvalidPosition), errors.Is(err, scenes.ErrInvalidCamera), errors.Is(err, scenes.ErrInvalidFog), errors.Is(err, scenes.ErrInvalidRuler):
		return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_INVALID_ARGUMENT, err)
	case errors.Is(err, appscenes.ErrTouchLocked):
		return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, err)
	case errors.Is(err, scenes.ErrNotController), errors.Is(err, appscenes.ErrNotAllowed):
		return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED, err)
	case errors.Is(err, scenes.ErrMovementLocked):
		return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, err)
	case errors.Is(err, scenes.ErrEntityNotFound):
		return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_NOT_FOUND, err)
	case errors.Is(err, appscenes.ErrNoBattleMap), errors.Is(err, appscenes.ErrNoActiveScene):
		return Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, err)
	default:
		return err
	}
}

func isUser(conn *access.ConnectionInfo) bool {
	if conn == nil || conn.Type != devices.DeviceTypeUser {
		return false
	}
	for _, r := range conn.Roles {
		if roles.Role(r).Inherits(roles.User) {
			return true
		}
	}

	return false
}

func isDevice(conn *access.ConnectionInfo) bool {
	return conn != nil && conn.Type == devices.DeviceTypeDevice
}
