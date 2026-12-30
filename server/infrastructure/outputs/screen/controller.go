package screen

import (
	"context"
	"errors"
	"fmt"

	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
)

var _ screens.SceneController = &Controller{}

// ControllerLogger logs the play actions screens send.
const ControllerLogger logging.Prefixed = "screen-control"

var (
	// ErrNotAllowed is returned when a connection may not perform a play action.
	ErrNotAllowed = errors.New("not allowed")
)

// Controller carries out the play actions screens send on the active scene.
//
// GMs may move every token, other users only the tokens they control and only while the GM hasn't
// locked movement. A paired device follows the touch setting of the room: it may move the camera
// unless it is [devices.TouchNone], and tokens only with [devices.TouchControl], as the configured
// user or role. The GM can lock the touch screens of all devices.
// Every action needs the screen to show a battle map of the active scene.
type Controller struct {
	scenes *appscenes.SceneService
	rooms  appscenes.RoomConfigStore
}

// NewController creates a controller acting on the given scene service, with the touch settings of the room.
func NewController(sceneService *appscenes.SceneService, rooms appscenes.RoomConfigStore) *Controller {
	return &Controller{scenes: sceneService, rooms: rooms}
}

// MoveEntity implements screens.SceneController.
func (c *Controller) MoveEntity(ctx context.Context, conn *access.ConnectionInfo, screenID, entityID string, position vectors.Vector2D) error {
	move, actor, err := c.mover(ctx, conn)
	if err != nil {
		return err
	}

	change, err := move(ctx, screenID, entityID, position)
	if err != nil {
		return refusal(err)
	}
	ControllerLogger.From(ctx, "userId", actor, "entityId", entityID).
		Debug("moved entity", "x", position.X, "y", position.Y, "screenId", screenID, "deviceErrors", change.DeviceError())

	return nil
}

// moveFunc moves a token on a screen, with the rights of whoever it was made for.
type moveFunc func(ctx context.Context, screenID, entityID string, position vectors.Vector2D) (appscenes.Change, error)

// mover returns how the connection may move tokens, and the user or role it acts as.
func (c *Controller) mover(ctx context.Context, conn *access.ConnectionInfo) (moveFunc, string, error) {
	switch {
	case isUser(conn) && conn.IsGM():
		return c.scenes.MoveEntityOn, conn.ID, nil
	case isUser(conn):
		return c.moveAs(conn.ID), conn.ID, nil
	case conn == nil || conn.Type != devices.DeviceTypeDevice:
		return nil, "", screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
			fmt.Errorf("moving tokens: %w, only logged in users can", ErrNotAllowed))
	}

	device, err := c.touchDevice(ctx, conn)
	if err != nil {
		return nil, "", err
	}
	if device.TouchMode() != devices.TouchControl {
		return nil, "", screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
			fmt.Errorf("moving tokens: %w, this device's touch setting is %q", ErrNotAllowed, device.TouchMode()))
	}
	// The rights stay inside this move: the connection itself stays a device, which sees no more than before
	if device.TouchRole == roles.GM {
		return c.scenes.MoveEntityOn, device.TouchRole.String(), nil
	}

	return c.moveAs(device.TouchUser), device.TouchUser, nil
}

func (c *Controller) moveAs(userID string) moveFunc {
	return func(ctx context.Context, screenID, entityID string, position vectors.Vector2D) (appscenes.Change, error) {
		return c.scenes.MoveControlledEntity(ctx, screenID, userID, entityID, position)
	}
}

// touchDevice returns the settings of a connected device that wants to use its touch screen, and refuses while
// the GM locked them or the room ignores its touch screen. A device the room doesn't know has the defaults.
func (c *Controller) touchDevice(ctx context.Context, conn *access.ConnectionInfo) (*devices.Device, error) {
	room, err := c.rooms.CurrentRoom(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading the room: %w", err)
	}
	device, ok := room.Devices[conn.DeviceID]
	if !ok {
		device = &devices.Device{ID: conn.DeviceID}
	}
	if c.scenes.TouchLocked() {
		return nil, screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION,
			fmt.Errorf("%w: touch is locked", ErrNotAllowed))
	}
	if device.TouchMode() == devices.TouchNone {
		return nil, screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
			fmt.Errorf("%w: touch is off for this device", ErrNotAllowed))
	}

	return device, nil
}

// Ping implements screens.SceneController.
func (c *Controller) Ping(ctx context.Context, conn *access.ConnectionInfo, screenID string, position vectors.Vector2D) error {
	name, err := c.pointer(ctx, conn)
	if err != nil {
		return err
	}

	change, err := c.scenes.Ping(ctx, screenID, scenes.Ping{Position: position, InitiatorID: conn.ID, Name: name})

	return c.shown(ctx, screenID, change, err)
}

// Measure implements screens.SceneController.
func (c *Controller) Measure(ctx context.Context, conn *access.ConnectionInfo, screenID string, measurement scenes.Measurement) error {
	name, err := c.pointer(ctx, conn)
	if err != nil {
		return err
	}
	measurement.Name = name

	change, err := c.scenes.Measure(ctx, screenID, measurement)

	return c.shown(ctx, screenID, change, err)
}

// pointer returns the name under which the connection may point things out to others: logged in users, and paired
// devices whose touch screen may be used.
func (c *Controller) pointer(ctx context.Context, conn *access.ConnectionInfo) (string, error) {
	switch {
	case isUser(conn):
		return conn.Name, nil
	case conn == nil || conn.Type != devices.DeviceTypeDevice:
		return "", screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
			fmt.Errorf("pointing at the map: %w, only logged in users and paired screens can", ErrNotAllowed))
	}
	device, err := c.touchDevice(ctx, conn)
	if err != nil {
		return "", err
	}

	return device.Name, nil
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

// SetCamera implements screens.SceneController. A paired screen moves its camera, and so may the GM. Other users
// look around on their own device, which is not sent.
func (c *Controller) SetCamera(ctx context.Context, conn *access.ConnectionInfo, screenID string, camera state.Camera) error {
	if conn != nil && conn.Type == devices.DeviceTypeDevice {
		if _, err := c.touchDevice(ctx, conn); err != nil {
			return err
		}
	} else if conn == nil || !conn.IsGM() {
		return screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
			fmt.Errorf("moving the camera: %w, only the GM can", ErrNotAllowed))
	}

	moved, err := c.scenes.SetCamera(ctx, screenID, scenes.Camera{Center: camera.Center, Zoom: camera.Zoom})
	if err != nil {
		return refusal(err)
	}
	if err := moved.DeviceError(); err != nil {
		ControllerLogger.From(ctx, "screenId", screenID).Warn("camera not sent to every device", "error", err)
	}

	return nil
}

// ChangeFog implements screens.SceneController. Only GMs change the fog of war.
func (c *Controller) ChangeFog(ctx context.Context, conn *access.ConnectionInfo, screenID string, change screens.FogChange) error {
	if conn == nil || !conn.IsGM() {
		return screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED,
			fmt.Errorf("changing the fog: %w, only the GM can", ErrNotAllowed))
	}

	return c.changeFog(ctx, conn, screenID, change)
}

// changeFog carries out the change, the caller has done the checks.
func (c *Controller) changeFog(ctx context.Context, conn *access.ConnectionInfo, screenID string, change screens.FogChange) error {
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
		return screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_INVALID_ARGUMENT, err)
	case errors.Is(err, scenes.ErrNotController):
		return screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED, err)
	case errors.Is(err, scenes.ErrMovementLocked):
		return screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, err)
	case errors.Is(err, scenes.ErrEntityNotFound):
		return screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_NOT_FOUND, err)
	case errors.Is(err, appscenes.ErrNoBattleMap), errors.Is(err, appscenes.ErrNoActiveScene):
		return screens.Refuse(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION, err)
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
