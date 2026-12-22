package screens

import (
	"context"
	"errors"
	"net"
	"slices"
	"time"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"
)

// ScreenConn represents a WebSocket connection to a screen.
type ScreenConn struct {
	id       string // user / device id
	screenid string // screen id
	connctx  context.Context
	cancelfn func()
	conn     *websocket.Conn
	logger   logging.Enriched
	info     *ConnectionInfo
	outbox   outbox
}

// NewScreenConn creates a new screen connection with the provided parameters.
func NewScreenConn(id, screenid string, connctx context.Context, conn *websocket.Conn, info *ConnectionInfo) *ScreenConn {
	wctx, cancelfn := context.WithCancel(connctx)

	return &ScreenConn{
		id:       id,
		screenid: screenid,
		connctx:  wctx,
		cancelfn: cancelfn,
		conn:     conn,
		info:     info,
		logger: logging.Enriched{}.
			With("connectionId", id, "screenId", screenid, "deviceId", info.DeviceID, "deviceType", info.Hardware),
	}
}

// ConnectionInfo contains authentication and identification information for a connection.
type ConnectionInfo struct {
	Token    string
	ID       string
	Name     string // Name of the user, shown with their pings and rulers
	Roles    []string
	Type     devices.DeviceType
	DeviceID string               // Stable device ID reported by the client (X-Device-ID), empty when not given
	Hardware devices.HardwareType // Hardware reported by the client (X-Device-Type), metadata only
	// When the credential of the connection expires, zero if it doesn't.
	ExpiresAt time.Time
}

// Context returns the connection's context.
func (sconn *ScreenConn) Context() context.Context {
	return sconn.connctx
}

// Send queues a server message for the client. Messages are written in the background, in the order
// they were queued, so Send never waits for the client. A connection that falls too far behind, or
// whose write fails, is closed.
//
// Returns [net.ErrClosed] when the connection takes no more messages.
func (sconn *ScreenConn) Send(ctx context.Context, msg *screensv1.ServerMessages) error {
	data, err := proto.Marshal(msg)
	if err != nil {
		return err
	}

	return sconn.enqueue(ctx, data)
}

// Close handles the shutdown and message around closing connection,
// if the error is not nil it is reported to the listener with an [websocket.StatusInternalError]
// Or if passed as a [websocket.CloseError] then it grabs the code from the error
// The caller logs why it closes the connection.
func (connh *ScreenConn) Close(err error) {
	connh.logger.Debug(connh.connctx, "Closing connection...", "error", err)

	// Close the connection with the appropriate status code or normal closure.
	if err != nil {
		code := websocket.CloseStatus(err)
		if code < 0 {
			code = websocket.StatusInternalError
		}

		connh.CloseWith(code, "connection closed by server due to error: "+err.Error())

		return
	}

	connh.CloseWith(websocket.StatusNormalClosure, "connection closed by server")
}

func (connh *ScreenConn) startReadLoop(handleMessage func(ctx context.Context, connh *ScreenConn, msg *screensv1.ClientMessages) error) {
	// However the loop ends, the connection is over: release whoever waits on its context
	defer connh.cancelfn()

	logger := connh.logger.From(connh.connctx)

	for {
		// Read
		messageType, message, err := connh.conn.Read(connh.connctx)
		if err != nil {
			logger = logger.With("error", err)
			if errors.Is(err, net.ErrClosed) || errors.Is(err, context.Canceled) {
				logger.Info("Websocket connection closed")

				return
			}
			code := websocket.CloseStatus(err)
			if code == websocket.StatusNormalClosure || code == websocket.StatusGoingAway {
				logger.Info("Websocket connection closed normally", "code", code)
				connh.Close(nil)

				return
			}
			if code > 0 {
				logger.Info("Websocket connection closed by client", "code", code)
			}

			// A screen that dropped off the network or sleeps: the client's side, it reconnects
			logger.Warn("Could not read websocket message")
			connh.Close(err)

			return
		}

		if messageType != websocket.MessageBinary {
			logger.Warn("Unsupported websocket message type", "type", messageType)
			connh.CloseWith(websocket.StatusUnsupportedData, "only binary messages are supported")

			return
		}

		// Parse
		var messageProto screensv1.ClientMessages
		err = proto.Unmarshal(message, &messageProto)
		if err != nil {
			logger.Warn("Could not parse websocket message", "error", err)
			connh.Close(err)

			return
		}

		// Handle
		err = handleMessage(connh.connctx, connh, &messageProto)
		if err != nil {
			logger.Error("Could not handle websocket message", "error", err)
			connh.Close(err)

			return
		}
	}
}

// CloseWith closes the WebSocket connection with the specified status code and reason.
func (connh *ScreenConn) CloseWith(code websocket.StatusCode, reason string) {
	defer connh.cancelfn()

	crr := connh.conn.Close(code, reason)
	if errors.Is(crr, net.ErrClosed) { // Already closed, ignore.
		return
	}
	if crr != nil {
		connh.logger.From(connh.connctx).Error("Could not close websocket connection", "error", crr)
	}
}

// IsGM reports whether the connection is a user with at least the gm role.
func (info *ConnectionInfo) IsGM() bool {
	return info.Type == devices.DeviceTypeUser && slices.ContainsFunc(info.Roles, func(r string) bool {
		return roles.Role(r).Inherits(roles.GM)
	})
}

// CanAccess reports whether the connection may open the screen with the given ID. Screens belong to the room:
// GMs and admins may open every screen, other users only the ones openToPlayers, a device only its own screen,
// whose ID is its device ID.
func (info *ConnectionInfo) CanAccess(screenID string, openToPlayers bool) bool {
	switch info.Type {
	case devices.DeviceTypeUser:
		return openToPlayers || info.IsGM()
	case devices.DeviceTypeDevice:
		return info.DeviceID != "" && info.DeviceID == screenID
	case devices.DeviceTypeUnknown:
	}

	return false
}
