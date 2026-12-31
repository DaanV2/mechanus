package components

import (
	"fmt"

	"github.com/DaanV2/mechanus/server/application/services/integrations"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/connections"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/hue"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/mqtt"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
)

// createIntegrations sets up the service that connects Hue and MQTT, from the server configuration or from what is
// saved in secret storage. A server configuration that cannot be used stops the server.
func createIntegrations(db *persistence.DB, box *secrets.Box, links *connections.Manager) (*integrations.Service, error) {
	server, err := integrationServerConfig(links)
	if err != nil {
		return nil, err
	}

	hueStore, err := keyvalue.SecretDBStorage[*integrations.HueSettings](db, box).AppStorage()
	if err != nil {
		return nil, fmt.Errorf("storage of the hue settings: %w", err)
	}
	mqttStore, err := keyvalue.SecretDBStorage[*integrations.MQTTSettings](db, box).AppStorage()
	if err != nil {
		return nil, fmt.Errorf("storage of the mqtt settings: %w", err)
	}

	return integrations.NewService(server, hueStore, mqttStore, links, hue.NewSetup()), nil
}

// integrationServerConfig reads what flags, environment variables and the config file set. An integration they say
// anything about is theirs, so a saved secret is never combined with one of their addresses.
func integrationServerConfig(links *connections.Manager) (integrations.ServerConfig, error) {
	result := integrations.ServerConfig{}

	if cfg := hue.GetConfig(); cfg.Bridge != "" || cfg.AppKey != "" {
		result.Hue = &integrations.HueSettings{Bridge: cfg.Bridge, AppKey: cfg.AppKey}
		if cfg.Enabled() {
			if err := cfg.Validate(); err != nil {
				return result, err
			}
		}
	}
	if cfg := mqtt.GetConfig(); cfg.Broker != "" || cfg.Username != "" || cfg.Password != "" {
		result.MQTT = &integrations.MQTTSettings{Broker: cfg.Broker, Username: cfg.Username, Password: cfg.Password}
		if cfg.Enabled() {
			if err := cfg.Validate(); err != nil {
				return result, err
			}
		}
	}

	return result, nil
}
