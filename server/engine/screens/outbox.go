package screens

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	// writeTimeout limits how long a connection that stopped reading can hold up its queue.
	writeTimeout = 10 * time.Second
	// maxQueued is how many messages can wait for a connection before it counts as too far behind.
	maxQueued = 256
)

// outbox holds the messages waiting to be written to a connection. One goroutine at a time writes
// them, so they arrive in the order they were queued. It runs only while there is something to write.
type outbox struct {
	lock    sync.Mutex
	queue   []outgoing
	writing bool
	closed  bool // Takes no more messages
}

type outgoing struct {
	ctx  context.Context
	data []byte
}

// next takes the oldest message of the queue. Returns false when there is none, the writer then has to stop.
func (o *outbox) next() (outgoing, bool) {
	o.lock.Lock()
	defer o.lock.Unlock()

	if len(o.queue) == 0 {
		o.writing = false

		return outgoing{}, false
	}
	msg := o.queue[0]
	o.queue[0] = outgoing{} // Release the data, the backing array lives on
	o.queue = o.queue[1:]

	return msg, true
}

// close drops the waiting messages and refuses new ones.
func (o *outbox) close() {
	o.lock.Lock()
	defer o.lock.Unlock()

	o.closed = true
	o.queue = nil
}

// enqueue adds a marshalled message to the outbox of the connection, without waiting for the client.
func (sconn *ScreenConn) enqueue(ctx context.Context, data []byte) error {
	o := &sconn.outbox
	o.lock.Lock()
	defer o.lock.Unlock()

	if o.closed || sconn.connctx.Err() != nil {
		return net.ErrClosed
	}
	if len(o.queue) >= maxQueued {
		// Skipping messages would leave the screen wrong, reconnecting gets it the current state
		o.closed = true
		o.queue = nil
		sconn.logger.From(ctx).Warn("closing websocket, the client is too far behind", "queued", maxQueued)
		go sconn.CloseWith(websocket.StatusTryAgainLater, "too far behind")

		return net.ErrClosed
	}

	// The write outlives the caller, which is often a request that ends before the write happens: its
	// cancellation would drop the message, leaving the screen on an old state.
	o.queue = append(o.queue, outgoing{ctx: context.WithoutCancel(ctx), data: data})
	if !o.writing {
		o.writing = true
		go sconn.writeQueued() //nolint:contextcheck // Every message carries the context it was queued with
	}

	return nil
}

// writeQueued writes the messages of the outbox until it is empty. A failed write ends the
// connection, as the client would miss that message.
func (sconn *ScreenConn) writeQueued() {
	for {
		msg, ok := sconn.outbox.next()
		if !ok {
			return
		}
		if err := sconn.write(msg); err != nil {
			sconn.outbox.close()
			if !isClosed(err) {
				sconn.logger.From(msg.ctx).Warn("closing websocket, could not write a message", "error", err)
				_ = sconn.conn.CloseNow()
				sconn.cancelfn()
			}
		}
	}
}

func (sconn *ScreenConn) write(msg outgoing) error {
	ctx, cancel := context.WithTimeout(msg.ctx, writeTimeout)
	defer cancel()

	return sconn.conn.Write(ctx, websocket.MessageBinary, msg.data)
}
