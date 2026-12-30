package screens

import (
	"context"
	"errors"
	"net"
	"sync"

	"github.com/DaanV2/mechanus/server/engine/devices"
	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xsync"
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

// AddListener adds a new listener connection to this screen, and hands what it sends to onMessages.
func (s *ScreenHandler) AddListener(ctx context.Context, listener *ScreenConn, onMessages ReadFunc) {
	old, loaded := s.listeners.Swap(listener.id, listener)
	if loaded && old != nil {
		s.logger.From(ctx).Warn("A connection with this id already exists, closing old connection")
		go old.Close(errors.New("replaced by new connection"))
	}

	s.setupListener(ctx, listener, onMessages)
}

// setupListener reads the messages of the listener in the background, and forgets the listener once its
// connection ends. Must not block: the caller still has to watch the connection's session.
func (s *ScreenHandler) setupListener(ctx context.Context, listener *ScreenConn, onMessages ReadFunc) {
	disconnected := countConnection(ctx, listener)

	go func() {
		defer disconnected()
		defer s.listeners.CompareAndDelete(listener.id, listener)

		listener.startReadLoop(onMessages)
	}()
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

// SendInitialSetup answers the initial setup request with the given ID with the screen's state.
func (s *ScreenHandler) SendInitialSetup(ctx context.Context, listener *ScreenConn, id string) error {
	// The response carries the state: the lock is held until it is queued, so a newer state can't
	// be queued before this older one
	s.stateLock.RLock()
	defer s.stateLock.RUnlock()

	return listener.reply(ctx, id, initialSetup(viewOf(s.state, listener.info.IsGM())))
}
