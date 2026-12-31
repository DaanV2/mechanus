// Package integrations manages the settings of the integrations that are set up in the web app: it keeps them in
// secret storage and has them connected.
package integrations

import (
	"context"
	"errors"

	"github.com/DaanV2/mechanus/server/engine/devices"
)

const (
	// Hue is the Philips Hue integration.
	Hue = devices.IntegrationHue
	// MQTT is the MQTT integration.
	MQTT = devices.IntegrationMQTT
)

var (
	// ErrUnknownIntegration is returned for an integration that cannot be set up.
	ErrUnknownIntegration = errors.New("unknown integration")
	// ErrManagedByServer is returned when changing an integration the server configuration sets.
	ErrManagedByServer = errors.New("this integration is set by the server configuration")
	// ErrInvalidSettings is returned for settings that cannot be used.
	ErrInvalidSettings = errors.New("invalid integration settings")
	// ErrSecretRequired is returned when the stored secret may not be kept and none is given.
	ErrSecretRequired = errors.New("enter the secret again, a stored one is only kept for the same address")
	// ErrLinkButton is returned by pairing while the button of the bridge has not been pressed.
	ErrLinkButton = errors.New("press the button of the bridge first")
	// ErrBridge is returned when a bridge cannot be found or paired with.
	ErrBridge = errors.New("could not talk to the hue bridge")
)

// HueSettings are the settings of the Philips Hue integration.
type HueSettings struct {
	Bridge string `json:"bridge"`
	AppKey string `json:"appKey"` //nolint:gosec // kept in secret storage
}

// GetID implements the identifier of secret storage.
func (s *HueSettings) GetID() string { return Hue }

// MQTTSettings are the settings of the MQTT integration.
type MQTTSettings struct {
	Broker   string `json:"broker"`
	Username string `json:"username"`
	Password string `json:"password"` //nolint:gosec // kept in secret storage
}

// GetID implements the identifier of secret storage.
func (s *MQTTSettings) GetID() string { return MQTT }

// Source says where the settings of an integration come from.
type Source int

// The sources of settings.
const (
	SourceNone   Source = iota // Not set up
	SourceSaved                // Saved in the web app
	SourceServer               // Flags, environment variables or the config file
)

// State is how the connection of an integration is doing.
type State int

// The states of a connection.
const (
	StateNotConfigured State = iota
	StateConnecting
	StateConnected
	StateUnreachable
)

// Integration is an integration as it may be shown: without its secret.
type Integration struct {
	ID        string
	Source    Source
	State     State
	Error     string // Why it is unreachable
	Address   string // Of the bridge or broker
	Username  string
	HasSecret bool
}

// Bridge is a Hue bridge that was found on the network.
type Bridge struct {
	ID      string
	Name    string
	Address string
}

// Connections connects the integrations to their devices.
type Connections interface {
	// CheckHue returns why the settings cannot be used, without connecting.
	CheckHue(settings *HueSettings) error
	// CheckMQTT returns why the settings cannot be used, without connecting.
	CheckMQTT(settings *MQTTSettings) error
	// ConnectHue replaces the Hue connection, nil only disconnects. It does not wait until it is connected.
	ConnectHue(ctx context.Context, settings *HueSettings) error
	// ConnectMQTT replaces the MQTT connection, nil only disconnects. It does not wait until it is connected.
	ConnectMQTT(ctx context.Context, settings *MQTTSettings) error
	// State returns how the connection of an integration is doing, and why it is unreachable.
	State(id string) (State, error)
}

// Bridges finds Hue bridges and gets application keys from them.
type Bridges interface {
	// Discover returns the bridges that can be found.
	Discover(ctx context.Context) ([]Bridge, error)
	// Pair asks the bridge for an application key once, [ErrLinkButton] while its button has not been pressed.
	Pair(ctx context.Context, address string) (string, error)
}
