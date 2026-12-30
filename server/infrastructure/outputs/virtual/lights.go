package virtual

import (
	"context"
	"fmt"
	"slices"
	"sync"

	applights "github.com/DaanV2/mechanus/server/application/services/lights"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/lights"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
)

var (
	_ applights.Provider        = &Lights{}
	_ lifecycle.AfterInitialize = &Lights{}
)

// Lights is a [applights.Provider] of pretend lights, that remembers the last action of each.
type Lights struct {
	lock    sync.Mutex
	actions map[string]lights.Action // Light ID -> last action
}

// NewLights creates the pretend lights.
func NewLights() *Lights {
	return &Lights{actions: map[string]lights.Action{}}
}

// AfterInitialize implements [lifecycle.AfterInitialize], it tells that the lights are pretend.
func (l *Lights) AfterInitialize(ctx context.Context) error {
	logging.From(ctx).Info("virtual lights enabled")

	return nil
}

// Integration implements [applights.Provider].
func (l *Lights) Integration() string {
	return devices.IntegrationVirtual
}

// Lights implements [applights.Provider]: one light per kind of real light worth trying.
func (l *Lights) Lights(_ context.Context) ([]lights.Light, error) {
	return []lights.Light{
		{
			ID: "color", Name: "Virtual colour light", Reachable: true,
			Capabilities: []lights.Capability{
				lights.CapabilityBrightness, lights.CapabilityColor, lights.CapabilityColorTemperature,
				lights.CapabilityFade, lights.CapabilityEffects,
			},
			Effects: []string{"candle", "fire"},
		},
		{
			ID: "white", Name: "Virtual white light", Reachable: true,
			Capabilities: []lights.Capability{
				lights.CapabilityBrightness, lights.CapabilityColorTemperature, lights.CapabilityFade,
			},
		},
		{
			ID: "dimmable", Name: "Virtual dimmable light", Reachable: true,
			Capabilities: []lights.Capability{lights.CapabilityBrightness, lights.CapabilityFade},
		},
		{ID: "switch", Name: "Virtual switch", Reachable: true},
	}, nil
}

// Set implements [applights.Provider].
func (l *Lights) Set(ctx context.Context, lightID string, action lights.Action) error {
	all, err := l.Lights(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(all, func(light lights.Light) bool { return light.ID == lightID }) {
		return fmt.Errorf("%q: %w", lightID, applights.ErrLightNotFound)
	}

	l.lock.Lock()
	l.actions[lightID] = action
	l.lock.Unlock()

	fields := []any{"lightId", lightID, "on", action.On, "effect", action.Effect, "fade", action.Fade}
	if action.Brightness != nil {
		fields = append(fields, "brightness", *action.Brightness)
	}
	if action.Color != nil {
		fields = append(fields, "color", fmt.Sprintf("#%02x%02x%02x", action.Color.R, action.Color.G, action.Color.B))
	}
	if action.Temperature != nil {
		fields = append(fields, "kelvin", *action.Temperature)
	}
	logging.From(ctx).Info("virtual light set", fields...)

	return nil
}

// Action returns the last action of a light, false when it was never set.
func (l *Lights) Action(lightID string) (lights.Action, bool) {
	l.lock.Lock()
	defer l.lock.Unlock()

	action, ok := l.actions[lightID]

	return action, ok
}
