package connections

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/DaanV2/mechanus/server/application/services/integrations"
	applights "github.com/DaanV2/mechanus/server/application/services/lights"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/hue"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/mqtt"
)

const logger logging.Prefixed = "integrations"

// errCredentialsInAddress keeps a password out of the address, which is shown again.
var errCredentialsInAddress = errors.New("put the username and password in their own fields, not in the address")

var _ integrations.Connections = &Manager{}

// Manager connects the Hue and MQTT integrations. Its drivers are registered once, what they connect to changes with
// the settings.
type Manager struct {
	clientID string // Of the MQTT connection
	hue      *driver
	mqtt     *driver
}

type hueLink struct {
	*applights.Driver

	provider *hue.Provider
}

func (l *hueLink) AfterInitialize(ctx context.Context) error { return l.provider.AfterInitialize(ctx) }

func (l *hueLink) AfterShutDown(ctx context.Context) error { return l.provider.AfterShutDown(ctx) }

// NewManager creates a manager without connections.
func NewManager(mqttClientID string) *Manager {
	return &Manager{
		clientID: mqttClientID,
		hue:      &driver{integration: integrations.Hue},
		mqtt:     &driver{integration: integrations.MQTT},
	}
}

// Drivers returns the output drivers of the integrations.
func (m *Manager) Drivers() []appscenes.OutputDriver {
	return []appscenes.OutputDriver{m.hue, m.mqtt}
}

// SceneChanged publishes a scene change over MQTT, when it is connected.
func (m *Manager) SceneChanged(ctx context.Context, transition *scenes.Transition) {
	if current, ok := m.mqtt.link().(*mqtt.Driver); ok {
		current.SceneChanged(ctx, transition)
	}
}

// CheckHue implements [integrations.Connections].
func (m *Manager) CheckHue(settings *integrations.HueSettings) error {
	cfg := hue.Config{Bridge: settings.Bridge}

	return cfg.Validate()
}

// CheckMQTT implements [integrations.Connections].
func (m *Manager) CheckMQTT(settings *integrations.MQTTSettings) error {
	cfg := mqtt.Config{Broker: settings.Broker}
	if err := cfg.Validate(); err != nil {
		return err
	}
	if u, err := url.Parse(settings.Broker); err != nil || u.User != nil {
		return errCredentialsInAddress
	}

	return nil
}

// ConnectHue implements [integrations.Connections].
func (m *Manager) ConnectHue(ctx context.Context, settings *integrations.HueSettings) error {
	if settings == nil {
		return m.hue.replace(ctx, nil)
	}

	provider, err := hue.NewProvider(&hue.Config{Bridge: settings.Bridge, AppKey: settings.AppKey})
	if err != nil {
		return fmt.Errorf("connecting to hue: %w", err)
	}

	return m.hue.replace(ctx, &hueLink{Driver: applights.NewDriver(provider), provider: provider})
}

// ConnectMQTT implements [integrations.Connections].
func (m *Manager) ConnectMQTT(ctx context.Context, settings *integrations.MQTTSettings) error {
	if settings == nil {
		return m.mqtt.replace(ctx, nil)
	}

	next, err := mqtt.NewDriver(&mqtt.Config{
		Broker:   settings.Broker,
		ClientID: m.clientID,
		Username: settings.Username,
		Password: settings.Password,
	})
	if err != nil {
		return fmt.Errorf("connecting to mqtt: %w", err)
	}

	return m.mqtt.replace(ctx, next)
}

// State implements [integrations.Connections].
func (m *Manager) State(id string) (integrations.State, error) {
	var current link
	switch id {
	case integrations.Hue:
		current = m.hue.link()
	case integrations.MQTT:
		current = m.mqtt.link()
	}

	var connected bool
	var err error
	switch l := current.(type) {
	case *hueLink:
		connected, err = l.provider.State()
	case *mqtt.Driver:
		connected, err = l.State()
	default:
		return integrations.StateNotConfigured, nil
	}

	switch {
	case err != nil:
		return integrations.StateUnreachable, err
	case connected:
		return integrations.StateConnected, nil
	default:
		return integrations.StateConnecting, nil
	}
}
