package scenes

import (
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel/trace"
)

// Delivery is work that was queued for one or more devices.
type Delivery struct {
	span trace.Span // Ended when every device is done, nil without one of its own
	done chan struct{}

	lock sync.Mutex
	left int
	errs []error // Per device, in the order they were queued
}

// newDelivery creates the delivery to a number of devices. It is done at once for none.
func newDelivery(devices int, span trace.Span) *Delivery {
	d := &Delivery{span: span, done: make(chan struct{}), left: devices, errs: make([]error, devices)}
	if devices == 0 {
		d.finish()
	}

	return d
}

// Wait returns when every device is done, with the errors of those that failed.
func (d *Delivery) Wait() []error {
	<-d.done

	return slices.DeleteFunc(slices.Clone(d.errs), func(err error) bool { return err == nil })
}

// report stores what came of the device at index i.
func (d *Delivery) report(i int, err error) {
	d.lock.Lock()
	defer d.lock.Unlock()

	d.errs[i] = err
	d.left--
	if d.left == 0 {
		d.finish()
	}
}

func (d *Delivery) finish() {
	if d.span != nil {
		// Only this span fails, not the one of the change: the change happened, see [Change]
		xtrace.Fail(d.span, errors.Join(d.errs...))
		d.span.End()
	}
	close(d.done)
}

// deviceWork holds work per device, by device ID. Work of one device is done one by one in the order it was added,
// without waiting for other devices. The zero value is ready to use.
type deviceWork struct {
	lock   sync.Mutex
	queues map[string][]func() // Has an entry for every device that is busy
	idle   chan struct{}       // Closed when no device is busy anymore, nil while none is
}

// add queues work for a device, and returns without waiting for it.
func (w *deviceWork) add(deviceID string, work func()) {
	w.lock.Lock()
	defer w.lock.Unlock()

	if w.idle == nil {
		w.queues = map[string][]func(){}
		w.idle = make(chan struct{})
	}
	queue, busy := w.queues[deviceID]
	w.queues[deviceID] = append(queue, work)
	if !busy {
		go w.run(deviceID)
	}
}

// run does the work of a device until there is none left.
func (w *deviceWork) run(deviceID string) {
	for work := w.next(deviceID); work != nil; work = w.next(deviceID) {
		work()
	}
}

// next takes the next work of a device, nil when there is none: the device is then no longer busy.
func (w *deviceWork) next(deviceID string) func() {
	w.lock.Lock()
	defer w.lock.Unlock()

	queue := w.queues[deviceID]
	if len(queue) > 0 {
		w.queues[deviceID] = queue[1:]

		return queue[0]
	}
	delete(w.queues, deviceID)
	if len(w.queues) == 0 {
		close(w.idle)
		w.idle = nil
	}

	return nil
}

// wait returns when no device is busy, or with the error of ctx when that ends first.
func (w *deviceWork) wait(ctx context.Context) error {
	w.lock.Lock()
	idle := w.idle
	w.lock.Unlock()

	if idle == nil {
		return nil
	}
	select {
	case <-idle:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
