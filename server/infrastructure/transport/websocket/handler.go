package websocket

import (
	"context"
	"errors"
	"net/http"
	"time"

	cwebsocket "github.com/coder/websocket"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	mhttp "github.com/DaanV2/mechanus/server/infrastructure/transport/http"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/infrastructure/transport/websocket")

var (
	// ErrWebsocketNotFound is returned when a websocket connection could not be found.
	ErrWebsocketNotFound = errors.New("websocket: connection not found")
)

var (
	_ http.Handler = &WebsocketHandler{}
)

const (
	WebsocketLogger logging.Prefixed = "websocket"
)

type WebsocketHandler struct {
	config WebsocketConfig

	screenManager     *screens.ScreenManager
	jwt_authenticator *authentication.JWTService
	identities        *authentication.IdentityResolver
	rooms             RoomStore
}

// RoomStore reads the room, which says what screens are open to players.
type RoomStore interface {
	CurrentRoom(ctx context.Context) (*devices.Room, error)
}

func NewWebsocketHandler(handler *screens.ScreenManager, jwt_authenticator *authentication.JWTService, rooms RoomStore, config WebsocketConfig) *WebsocketHandler {
	return &WebsocketHandler{
		config:            config,
		screenManager:     handler,
		jwt_authenticator: jwt_authenticator,
		identities:        authentication.NewIdentityResolver(jwt_authenticator),
		rooms:             rooms,
	}
}

// Route returns the handler guarded by the policy, the route's identity ends up on the request's context.
func (handler *WebsocketHandler) Route(policy authentication.Policy) http.Handler {
	return mhttp.RequirePolicy(handler.identities, policy, handler)
}

func (handler *WebsocketHandler) acceptOptions() *cwebsocket.AcceptOptions {
	// TODO: Fill in options connected via config.
	return &cwebsocket.AcceptOptions{
		// A browser that offers subprotocols (to pass its token) fails the connection unless the server selects one.
		Subprotocols: []string{authentication.WebsocketSubprotocol},
	}
}

// ServeHTTP implements http.Handler.
func (handler *WebsocketHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	screenid := r.PathValue("screenid")
	if id == "" || screenid == "" {
		http.Error(w, "Missing id or type in path", http.StatusBadRequest)

		return
	}

	identity := authentication.IdentityFromContext(r.Context())
	deviceID, hardware := deviceIdentity(r)
	// For a paired device the ID in its token is authoritative
	if identity.Kind == authentication.IdentityDevice {
		if deviceID != "" && deviceID != identity.ID {
			http.Error(w, "Device ID doesn't match the device token", http.StatusUnauthorized)

			return
		}
		deviceID = identity.ID
	}

	// The span comes from the HTTP tracing middleware and lasts as long as the connection.
	trace.SpanFromContext(r.Context()).SetAttributes(
		attribute.String("device.id", deviceID),
		attribute.String("device.type", string(hardware)),
		attribute.String("screen.id", screenid),
	)
	logger, connCtx := WebsocketLogger.
		With("connectionId", id, "screenId", screenid, "deviceId", deviceID, "deviceType", hardware).
		FromUpdate(r.Context())
	r = r.WithContext(connCtx)

	auth := connectionInfo(identity)
	auth.DeviceID, auth.Hardware = deviceID, hardware

	// Only users without the gm role depend on what the room says
	openToPlayers := false
	if auth.Type == devices.DeviceTypeUser && !auth.IsGM() {
		room, err := handler.rooms.CurrentRoom(connCtx)
		if err != nil {
			logger.Error("could not load the room to check screen access", "error", err)
			http.Error(w, "Could not check access to this screen", http.StatusInternalServerError)

			return
		}
		device, ok := room.Devices[screenid]
		openToPlayers = ok && device.Kind == devices.KindScreen && device.PlayerAccess
	}

	if !auth.CanAccess(screenid, openToPlayers) {
		logger.Warn("screen access denied", "connectionType", auth.Type)
		http.Error(w, "Not allowed to access this screen", http.StatusForbidden)

		return
	}

	conn, err := cwebsocket.Accept(w, r, handler.acceptOptions())
	if err != nil {
		logger.Warn("Could not open websocket", "error", err)

		return
	}
	logger.Info("screen connected", "connectionType", auth.Type)

	// One screen per screen device: the screen ID is the device ID. Only created once the connection is
	// accepted, so failed or unauthenticated requests don't leave screens behind.
	screenHandler := handler.screenManager.GetOrCreate(screenid)
	h := screens.NewScreenConn(id, screenid, connCtx, conn, auth)
	screenHandler.AddListener(connCtx, h)
	if auth.Token != "" {
		go handler.watchSession(h, auth) //nolint:contextcheck // It watches the connection, and takes its context from h
	}

	// Wait until closed
	<-h.Context().Done()
}

// watchSession closes a connection once its token expires, or its session (JTI) gets revoked,
// so a long lived connection doesn't outlive the credential it was opened with.
func (handler *WebsocketHandler) watchSession(h *screens.ScreenConn, auth *screens.ConnectionInfo) {
	ctx := h.Context()

	var expired <-chan time.Time
	if !auth.ExpiresAt.IsZero() {
		timer := time.NewTimer(time.Until(auth.ExpiresAt))
		defer timer.Stop()
		expired = timer.C
	}

	var check <-chan time.Time
	if handler.config.SessionCheckInterval > 0 {
		ticker := time.NewTicker(handler.config.SessionCheckInterval)
		defer ticker.Stop()
		check = ticker.C
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-expired:
			h.CloseWith(cwebsocket.StatusPolicyViolation, "token expired")

			return
		case <-check:
			if err := handler.checkSession(ctx, auth.Token); err != nil {
				h.CloseWith(cwebsocket.StatusPolicyViolation, "session no longer valid")

				return
			}
		}
	}
}

// checkSession validates the token of a connection again. A trace of its own, linked to the connection: the
// connection's trace would otherwise grow for as long as it lasts.
// A session that expired or was revoked is how a connection is meant to end, so the span doesn't fail over it.
func (handler *WebsocketHandler) checkSession(ctx context.Context, token string) error {
	ctx, span := tracer.Start(ctx, "websocket.CheckSession", trace.WithNewRoot(), trace.WithLinks(trace.LinkFromContext(ctx)))
	defer span.End()

	_, err := handler.jwt_authenticator.Validate(ctx, token)
	if err != nil {
		span.SetAttributes(attribute.Bool("session.valid", false))
		WebsocketLogger.From(ctx).Info("closing websocket, session no longer valid", "error", err)
	}

	return err
}

// connectionInfo describes the connection of the identity.
func connectionInfo(identity *authentication.Identity) *screens.ConnectionInfo {
	info := &screens.ConnectionInfo{
		Token:     identity.Token,
		ID:        identity.ID,
		ExpiresAt: identity.ExpiresAt,
	}

	switch identity.Kind {
	case authentication.IdentityUser:
		info.Type = devices.DeviceTypeUser
		info.Roles = identity.Claims.User.Roles
		info.Name = identity.Claims.User.Name
	case authentication.IdentityDevice:
		info.Type = devices.DeviceTypeDevice
		info.Roles = []string{roles.Device.String()}
	case authentication.IdentityAnonymous:
		info.Type = devices.DeviceTypeUnknown
	}

	return info
}

// Device identity headers, with query parameter fallbacks for browsers (which can't set headers on a WebSocket).
const (
	DeviceIDHeader   = authentication.DeviceIDHeader
	DeviceTypeHeader = authentication.DeviceTypeHeader
	DeviceIDQuery    = "deviceId"
	DeviceTypeQuery  = "deviceType"
)

// deviceIdentity reads the device ID and hardware type a client reports. Both are optional.
func deviceIdentity(r *http.Request) (string, devices.HardwareType) {
	id := r.Header.Get(DeviceIDHeader)
	if id == "" {
		id = r.URL.Query().Get(DeviceIDQuery)
	}
	hardware := r.Header.Get(DeviceTypeHeader)
	if hardware == "" {
		hardware = r.URL.Query().Get(DeviceTypeQuery)
	}

	return id, devices.ParseHardwareType(hardware)
}
