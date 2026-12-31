package hue

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"

	applights "github.com/DaanV2/mechanus/server/application/services/lights"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/lights"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"github.com/openhue/openhue-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/time/rate"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/infrastructure/outputs/hue")

const (
	logger logging.Prefixed = "hue"

	// refreshInterval is how often the lights are read from the bridge, retryInterval after a failure.
	refreshInterval = time.Second * 10
	retryInterval   = time.Second * 5

	// How many commands are sent to the bridge at most, newer bridges take this locally.
	lightsPerSecond = 20
	groupsPerSecond = 20
)

var (
	_ applights.Provider        = &Provider{}
	_ lifecycle.AfterInitialize = &Provider{}
	_ lifecycle.AfterShutDown   = &Provider{}
)

// Provider is the lights of a Philips Hue bridge. It reads them in the background and answers from memory. A bridge
// that cannot be reached does not stop the server.
type Provider struct {
	client   *openhue.ClientWithResponses
	interval time.Duration
	lights   *rate.Limiter
	groups   *rate.Limiter

	ready     chan struct{} // Closed after the first read, successful or not
	readyOnce sync.Once
	cancel    context.CancelFunc
	done      chan struct{}

	lock      sync.Mutex
	inventory *inventory
	err       error // Why the last read failed
	described []string
}

// Option changes how a [Provider] talks to its bridge.
type Option func(*options)

type options struct {
	client   *http.Client
	interval time.Duration
}

// WithHTTPClient replaces the client that trusts the Hue certificates, for a pretend bridge in tests.
func WithHTTPClient(client *http.Client) Option {
	return func(o *options) { o.client = client }
}

// WithRefreshInterval changes how often the lights are read, also after a failure.
func WithRefreshInterval(interval time.Duration) Option {
	return func(o *options) { o.interval = interval }
}

// NewProvider creates the provider. It does not connect until [Provider.AfterInitialize].
func NewProvider(cfg *Config, opts ...Option) (*Provider, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	o := options{}
	for _, opt := range opts {
		opt(&o)
	}
	if o.client == nil {
		client, err := newHTTPClient()
		if err != nil {
			return nil, err
		}
		o.client = client
	}
	client, err := newClient(cfg, o.client)
	if err != nil {
		return nil, fmt.Errorf("creating hue client: %w", err)
	}

	return &Provider{
		client:   client,
		interval: o.interval,
		lights:   rate.NewLimiter(lightsPerSecond, lightsPerSecond),
		groups:   rate.NewLimiter(groupsPerSecond, groupsPerSecond),
		ready:    make(chan struct{}),
	}, nil
}

// AfterInitialize implements [lifecycle.AfterInitialize]: starts reading the lights in the background.
func (p *Provider) AfterInitialize(ctx context.Context) error {
	ctx, p.cancel = context.WithCancel(context.WithoutCancel(ctx))
	p.done = make(chan struct{})
	go p.run(ctx)

	return nil
}

// AfterShutDown implements [lifecycle.AfterShutDown].
func (p *Provider) AfterShutDown(ctx context.Context) error {
	if p.cancel == nil {
		return nil
	}
	p.cancel()

	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Integration implements [applights.Provider].
func (p *Provider) Integration() string {
	return devices.IntegrationHue
}

// Lights implements [applights.Provider]: the lights, rooms, zones and entertainment areas of the bridge.
func (p *Provider) Lights(ctx context.Context) ([]lights.Light, error) {
	select {
	case <-p.ready:
	case <-ctx.Done():
		return nil, fmt.Errorf("%w: %w", ErrNotConnected, ctx.Err())
	}

	p.lock.Lock()
	defer p.lock.Unlock()

	if p.inventory == nil && p.err == nil {
		return nil, ErrNotConnected
	}
	if p.err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotConnected, p.err)
	}
	all := make([]lights.Light, 0, len(p.inventory.targets))
	for _, t := range p.inventory.targets {
		all = append(all, t.light)
	}

	return all, nil
}

// Set implements [applights.Provider].
func (p *Provider) Set(ctx context.Context, lightID string, action lights.Action) error {
	t, members, err := p.target(lightID)
	if err != nil {
		return err
	}

	ctx, span := tracer.Start(ctx, "hue.SetLight", trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(
		attribute.String("hue.resource.id", lightID),
		attribute.String("hue.resource.type", string(t.kind)),
	))
	defer span.End()

	logger.From(ctx).Debug("setting hue light", "lightId", lightID, "kind", t.kind, "on", action.On)

	if t.grouped != "" {
		err = p.setGroup(ctx, &t, members, &action)
	} else {
		errs := make([]error, 0, len(members))
		for i := range members {
			errs = append(errs, p.setLight(ctx, &members[i], new(lightCommand(&members[i], &action))))
		}
		err = errors.Join(errs...)
	}
	if err != nil {
		xtrace.Fail(span, err)
	}

	return err
}

// target returns a copy of a light, room, zone or area and of its lights.
func (p *Provider) target(id string) (target, []member, error) {
	p.lock.Lock()
	defer p.lock.Unlock()

	if p.inventory == nil {
		return target{}, nil, ErrNotConnected
	}
	t, ok := p.inventory.targets[id]
	if !ok {
		return target{}, nil, fmt.Errorf("%q: %w", id, applights.ErrLightNotFound)
	}
	members := make([]member, 0, len(t.members))
	for _, memberID := range t.members {
		members = append(members, *p.inventory.members[memberID])
	}

	return *t, members, nil
}

// setGroup tells a room or zone what to do in one command.
func (p *Provider) setGroup(ctx context.Context, t *target, members []member, action *lights.Action) error {
	// A grouped light has no effects, so running ones have to be stopped per light first. A light that fails to does
	// not hold back the rest of the group.
	var errs []error
	for i := range members {
		if members[i].effects {
			errs = append(errs, p.setLight(ctx, &members[i], new(stopEffectCommand(&members[i]))))
		}
	}

	if err := p.groups.Wait(ctx); err != nil {
		return errors.Join(append(errs, fmt.Errorf("waiting for the rate limit: %w", err))...)
	}
	resp, err := p.client.UpdateGroupedLightWithResponse(ctx, t.grouped, groupCommand(&t.light, action))
	if err != nil {
		return errors.Join(append(errs, fmt.Errorf("updating grouped light: %w", err))...)
	}

	return errors.Join(append(errs, p.check(ctx, t.light.ID, resp.StatusCode(), resp.Body))...)
}

// setLight sends a command to one light and remembers whether an effect is running on it.
func (p *Provider) setLight(ctx context.Context, m *member, body *openhue.LightPut) error {
	if err := p.lights.Wait(ctx); err != nil {
		return fmt.Errorf("waiting for the rate limit: %w", err)
	}
	resp, err := p.client.UpdateLightWithResponse(ctx, m.id, *body)
	if err != nil {
		return fmt.Errorf("updating light %q: %w", m.id, err)
	}
	if err := p.check(ctx, m.id, resp.StatusCode(), resp.Body); err != nil {
		return fmt.Errorf("updating light %q: %w", m.id, err)
	}

	running, told := effectOf(body)
	if told {
		p.lock.Lock()
		if current, ok := p.inventory.members[m.id]; ok {
			current.effects = running
		}
		p.lock.Unlock()
	}

	return nil
}

// check turns the answer to a command into an error. Warnings are only logged.
func (p *Provider) check(ctx context.Context, id string, status int, body []byte) error {
	warnings, err := checkResponse(status, body)
	if len(warnings) > 0 {
		logger.From(ctx).Warn("the hue bridge could not do all of a command", "lightId", id, "warnings", warnings)
	}

	return err
}

// effectOf returns whether a command starts an effect (true) or stops one (false), told is false when it does neither.
func effectOf(body *openhue.LightPut) (running, told bool) {
	switch {
	case body.EffectsV2 != nil && body.EffectsV2.Action != nil && body.EffectsV2.Action.Effect != nil:
		return *body.EffectsV2.Action.Effect != openhue.NoEffect, true
	case body.Effects != nil && body.Effects.Effect != nil:
		return *body.Effects.Effect != openhue.NoEffect, true
	default:
		return false, false
	}
}

// run reads the lights until ctx is done.
func (p *Provider) run(ctx context.Context) {
	defer close(p.done)

	for {
		delay := refreshInterval
		if err := p.refresh(ctx); err != nil {
			delay = retryInterval
		}
		if p.interval > 0 {
			delay = p.interval
		}
		p.readyOnce.Do(func() { close(p.ready) })

		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

// refresh reads the lights of the bridge. It only logs when something changed.
func (p *Provider) refresh(ctx context.Context) error {
	// No request causes this, so it is a trace of its own
	ctx, span := tracer.Start(ctx, "hue.Refresh", trace.WithNewRoot(), trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()

	inv, err := fetch(ctx, p.client)
	if ctx.Err() != nil {
		return ctx.Err() // Shutting down
	}

	p.lock.Lock()
	defer p.lock.Unlock()

	if err != nil {
		xtrace.Fail(span, err)
		// Retried for as long as it fails, so only tell when the reason changes
		if p.err == nil || p.err.Error() != err.Error() {
			logger.From(ctx).Warn("could not reach the hue bridge, retrying", "error", err)
		}
		p.err = err

		return err
	}

	recovered := p.inventory == nil || p.err != nil
	p.inventory, p.err = inv, nil
	if recovered {
		logger.From(ctx).Info("connected to the hue bridge")
	}
	// The IDs are what room files have to name
	if described := inv.describe(); !slices.Equal(described, p.described) {
		p.described = described
		for id, t := range inv.targets {
			logger.From(ctx).Info("found hue light", "lightId", id, "kind", t.kind, "name", t.light.Name)
		}
	}

	return nil
}

// State returns whether the bridge was read, and why it could not be. Neither means it is still connecting.
func (p *Provider) State() (connected bool, err error) {
	p.lock.Lock()
	defer p.lock.Unlock()

	return p.err == nil && p.inventory != nil, p.err
}
