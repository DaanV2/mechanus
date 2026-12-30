package screens

import (
	"context"
	"errors"
	"net"
	"sync"

	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xsync"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"
)

const (
	ScreenLogger logging.Prefixed = "screen"
)

// ScreenHandler manages connections and messages for a single screen.
type ScreenHandler struct {
	id        string
	listeners *xsync.Map[string, *ScreenConn]
	logger    logging.Enriched

	stateLock sync.RWMutex
	state     *state.ScreenState

	controller func() SceneController // Set by the [ScreenManager], nil without one
}

// NewScreenHandler creates a new screen handler with the given ID.
func NewScreenHandler(id string) *ScreenHandler {
	return &ScreenHandler{
		id:        id,
		listeners: xsync.NewMap[string, *ScreenConn](),
		logger:    ScreenLogger.With("screenId", id),
		state:     state.NewScreenState(),
	}
}

// State returns the proto snapshot of the screen's current state.
func (s *ScreenHandler) State() *screensv1.ScreenState {
	s.stateLock.RLock()
	defer s.stateLock.RUnlock()

	return s.state.ToProto()
}

// SetState replaces the screen's state and broadcasts the new snapshot to all listeners.
func (s *ScreenHandler) SetState(ctx context.Context, st *state.ScreenState) {
	// Broadcast under the lock, so listeners get the changes in the order they were made
	s.stateLock.Lock()
	defer s.stateLock.Unlock()

	s.state = st
	s.broadcastByViewer(ctx, func(gm bool) []*screensv1.ServerMessage {
		return []*screensv1.ServerMessage{{
			Action: &screensv1.ServerMessage_ScreenState{ScreenState: viewOf(st, gm)},
		}}
	})
}

// viewOf is the state as a listener gets it: a GM sees through the fog of war.
func viewOf(st *state.ScreenState, gm bool) *screensv1.ScreenState {
	if gm {
		return st.GMProto()
	}

	return st.ToProto()
}

// GetID returns the screen's unique identifier.
func (s *ScreenHandler) GetID() string {
	return s.id
}

// Broadcast queues a message for all listeners of this screen, without waiting for them. Every
// listener gets the messages in the order they were broadcast.
func (s *ScreenHandler) Broadcast(ctx context.Context, msg ...*screensv1.ServerMessage) {
	data, err := proto.Marshal(&screensv1.ServerMessages{
		Action: msg,
	})
	if err != nil {
		s.logger.From(ctx).Error("could not marshal broadcast", "error", err)

		return
	}

	for _, listener := range s.listeners.Items() {
		// Only fails for a closed connection, which is removed once its read loop ends
		_ = listener.enqueue(ctx, data)
	}
}

// RemoveListener removes a listener by ID from this screen.
func (s *ScreenHandler) RemoveListener(id string) {
	s.listeners.Delete(id)
}

// AddListener adds a new listener connection to this screen.
func (s *ScreenHandler) AddListener(ctx context.Context, listener *ScreenConn) {
	old, loaded := s.listeners.Swap(listener.id, listener)
	if loaded && old != nil {
		s.logger.From(ctx).Warn("A connection with this id already exists, closing old connection")
		go old.Close(errors.New("replaced by new connection"))
	}

	s.setupListener(ctx, listener)
}

// setupListener reads the messages of the listener in the background, and forgets the listener once its
// connection ends. Must not block: the caller still has to watch the connection's session.
func (s *ScreenHandler) setupListener(ctx context.Context, listener *ScreenConn) {
	disconnected := countConnection(ctx, listener)

	go func() {
		defer disconnected()
		defer s.listeners.CompareAndDelete(listener.id, listener)

		listener.startReadLoop(s.HandleMessages)
	}()
}

// HandleMessages processes a batch of client messages from a listener.
func (s *ScreenHandler) HandleMessages(ctx context.Context, listener *ScreenConn, msg *screensv1.ClientMessages) error {
	var err error

	for _, v := range msg.GetAction() {
		err = errors.Join(err, s.HandleMessage(ctx, listener, v))
	}

	return err
}

// HandleMessage processes a single client message of a listener and queues the responses for it.
func (s *ScreenHandler) HandleMessage(ctx context.Context, listener *ScreenConn, msg *screensv1.ClientMessage) error {
	// Non block read to see if we need to stop
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	var response []*screensv1.ServerMessage
	var err error

	act := msg.GetAction()
	if act == nil {
		return nil
	}

	ctx, span := s.traceMessage(ctx, listener, msg)
	defer span.End()

	switch v := act.(type) {
	case *screensv1.ClientMessage_Ping:
		response = s.HandlePing(ctx, listener, v.Ping)
	case *screensv1.ClientMessage_Measure:
		response = s.HandleMeasure(ctx, listener, v.Measure)
	case *screensv1.ClientMessage_InitialSetupRequest:
		// The response carries the state: the lock is held until it is queued, so a newer state can't
		// be queued before this older one
		s.stateLock.RLock()
		defer s.stateLock.RUnlock()
		response = initialSetup(viewOf(s.state, listener.info.IsGM()))
	case *screensv1.ClientMessage_MoveEntity:
		response = s.HandleMoveEntity(ctx, listener, v.MoveEntity)
	case *screensv1.ClientMessage_SetCamera:
		response = s.HandleSetCamera(ctx, listener, v.SetCamera)
	case *screensv1.ClientMessage_ChangeFog:
		response = s.HandleChangeFog(ctx, listener, v.ChangeFog)
	}
	if len(response) == 0 {
		return err
	}

	// Message track id
	id := msg.GetId()
	if id != "" {
		for _, resp := range response {
			resp.Id = &id
		}
	}
	// A connection that closed in the meantime doesn't need the response
	if e := listener.Send(ctx, &screensv1.ServerMessages{Action: response}); e != nil && !isClosed(e) {
		xtrace.Fail(span, e)
		err = errors.Join(err, e)
	}

	return err
}

// Close closes all listener connections for this screen.
func (s *ScreenHandler) Close() {
	wg := sync.WaitGroup{}

	for _, list := range s.listeners.Items() {
		wg.Go(func() {
			list.CloseWith(websocket.StatusGoingAway, "server closing")
		})
	}

	wg.Wait()
}

// CloseDevice closes the connections a device opened as itself. Users looking at the screen of the device stay connected.
func (s *ScreenHandler) CloseDevice(deviceID, reason string) {
	for _, list := range s.listeners.Items() {
		if list.info.Type == devices.DeviceTypeDevice && list.info.DeviceID == deviceID {
			list.CloseWith(websocket.StatusPolicyViolation, reason)
		}
	}
}

func isClosed(err error) bool {
	return errors.Is(err, net.ErrClosed)
}

// Connections returns the connection info of every listener of this screen.
func (s *ScreenHandler) Connections() []*access.ConnectionInfo {
	var result []*access.ConnectionInfo
	for _, listener := range s.listeners.Items() {
		result = append(result, listener.info)
	}

	return result
}
