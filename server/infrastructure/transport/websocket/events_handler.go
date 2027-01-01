package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	cwebsocket "github.com/coder/websocket"

	"github.com/DaanV2/mechanus/server/application/services/audit"
	"github.com/DaanV2/mechanus/server/application/services/eventapi"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
)

// EventsLogger logs the connections of the event API.
const EventsLogger logging.Prefixed = "websocket-events"

var _ http.Handler = &EventsHandler{}

// SceneControl changes the scene being played, see [appscenes.SceneService].
type SceneControl interface {
	Activate(ctx context.Context, sceneID, variantID string) (appscenes.Change, error)
	SetVariant(ctx context.Context, variantID string) (appscenes.Change, error)
	ApplyAdjustment(ctx context.Context, adjustment scenes.Adjustment) (appscenes.Change, error)
	ClearAdjustment(ctx context.Context, kind devices.Kind, target string) (appscenes.Change, error)
}

// EventsHandler accepts the WebSocket of third party software: it sends the events the API token may receive, and does
// what the token may ask for. The messages are JSON, see docs/api/events.md.
type EventsHandler struct {
	tokens    *eventapi.Tokens
	hub       *eventapi.Hub
	sessions  *authentication.SessionWatcher
	scenes    SceneControl
	messages  *eventapi.Messages
	keepAlive time.Duration
}

// NewEventsHandler creates a new EventsHandler, that is never silent for longer than keepAlive.
func NewEventsHandler(tokens *eventapi.Tokens, hub *eventapi.Hub, sessions *authentication.SessionWatcher, sceneControl SceneControl, messages *eventapi.Messages, keepAlive time.Duration) *EventsHandler {
	return &EventsHandler{tokens: tokens, hub: hub, sessions: sessions, scenes: sceneControl, messages: messages, keepAlive: keepAlive}
}

// ServeHTTP implements http.Handler. It returns when the connection ended.
func (h *EventsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Never the cookie: any origin may connect, and a browser would send it along
	headers := r.Header.Clone()
	headers.Del("Cookie")
	credential := authentication.BearerFromHeaders(headers)
	if credential == "" {
		http.Error(w, "an api token is required", http.StatusUnauthorized)

		return
	}
	token, err := h.tokens.Authenticate(r.Context(), credential)
	if err != nil {
		h.refuse(w, r, err)

		return
	}
	logger, ctx := EventsLogger.With("connectionId", r.PathValue("id"), "tokenId", token.ID, "tokenName", token.Name).FromUpdate(r.Context())

	conn, err := cwebsocket.Accept(w, r, &cwebsocket.AcceptOptions{
		Subprotocols: []string{authentication.WebsocketSubprotocol},
		// Overlays and tools are served from elsewhere. The token has to be passed explicitly, so no origin can use
		// what a browser holds
		InsecureSkipVerify: true,
	})
	if err != nil {
		logger.Warn("could not open websocket", "error", err)

		return
	}
	defer func() { _ = conn.CloseNow() }()

	// The token is who makes the changes of this connection
	ctx, cancel := context.WithCancel(audit.ContextWithActor(ctx, audit.Actor{ID: token.ID, Name: token.Name}))
	defer cancel()
	client := &eventClient{EventsHandler: h, conn: conn, token: token}

	client.sub, err = h.hub.Subscribe(&token)
	if err != nil {
		client.close(ctx, cwebsocket.StatusGoingAway, err.Error())

		return
	}
	defer client.sub.Close()
	// Again, now that a revoke reaches the subscription: it can have happened in between
	if _, err := h.tokens.Authenticate(ctx, credential); err != nil {
		client.close(ctx, cwebsocket.StatusPolicyViolation, eventapi.ErrTokenInvalid.Error())

		return
	}
	logger.Info("event api client connected")
	defer logger.Info("event api client disconnected")
	defer countEventClient(ctx)()

	go func() {
		if err := h.sessions.Watch(ctx, credential, token.ExpiresAt); err != nil {
			client.close(ctx, cwebsocket.StatusPolicyViolation, err.Error())
		}
	}()

	if err := client.send(ctx, eventapi.Event{Type: "ready", Data: map[string]any{"scopes": token.Scopes}}); err != nil {
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		client.write(ctx)
	}()
	defer func() { <-done }()
	defer cancel()

	client.read(ctx)
}

func (h *EventsHandler) refuse(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, eventapi.ErrTokenInvalid) {
		EventsLogger.From(r.Context()).Info("rejected credential", "error", err)
		http.Error(w, eventapi.ErrTokenInvalid.Error(), http.StatusUnauthorized)

		return
	}
	EventsLogger.From(r.Context()).Error("could not check an api token", "error", err)
	http.Error(w, "could not check the api token", http.StatusInternalServerError)
}

// eventClient is the connection of one client.
type eventClient struct {
	*EventsHandler
	conn  *cwebsocket.Conn
	token eventapi.Token
	sub   *eventapi.Subscription
}

// write sends the events until ctx or the subscription ends.
func (c *eventClient) write(ctx context.Context) {
	quiet := time.NewTicker(c.keepAlive)
	defer quiet.Stop()

	for {
		var err error
		select {
		case <-ctx.Done():
			return
		case <-c.sub.Ended():
			code := cwebsocket.StatusPolicyViolation
			switch {
			case errors.Is(c.sub.Err(), eventapi.ErrShuttingDown):
				code = cwebsocket.StatusGoingAway
			case errors.Is(c.sub.Err(), eventapi.ErrTooSlow):
				code = cwebsocket.StatusTryAgainLater
			}
			c.close(ctx, code, c.sub.Err().Error())

			return
		case body := <-c.sub.Events():
			err = c.writeText(ctx, body)
		case <-quiet.C:
			err = c.send(ctx, eventapi.Event{Type: "still-there", Data: struct{}{}})
		}
		if err != nil {
			EventsLogger.From(ctx).Debug("could not write to the client, it is gone", "error", err)
			_ = c.conn.CloseNow()

			return
		}
	}
}

func (c *eventClient) send(ctx context.Context, msg any) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return c.writeText(ctx, body)
}

// writeText writes one message. It doesn't end with ctx, as a message that is written halfway ends the connection.
func (c *eventClient) writeText(ctx context.Context, body []byte) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), pageWriteTimeout)
	defer cancel()

	return c.conn.Write(ctx, cwebsocket.MessageText, body)
}

// close ends the connection, which ends read.
func (c *eventClient) close(ctx context.Context, code cwebsocket.StatusCode, reason string) {
	if err := c.conn.Close(code, reason); err != nil {
		EventsLogger.From(ctx).Debug("could not close the websocket properly", "error", err)
	}
}
