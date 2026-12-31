package integrations

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/application/services/integrations")

const logger logging.Prefixed = "integrations"

var (
	_ lifecycle.AfterInitialize = &Service{}
	_ lifecycle.AfterShutDown   = &Service{}
)

// ServerConfig holds the settings the server configuration gives, nil for an integration it says nothing about. Those
// win over what is saved in the web app, which cannot change them.
type ServerConfig struct {
	Hue  *HueSettings
	MQTT *MQTTSettings
}

// Service saves the settings of the integrations and has them connected.
type Service struct {
	server      ServerConfig
	hue         keyvalue.Storage[*HueSettings]
	mqtt        keyvalue.Storage[*MQTTSettings]
	connections Connections
	bridges     Bridges

	// One per integration: makes a save and the connecting that follows it one step, so the connection always
	// matches what was saved last. Closing the old connection can take a while, only changes to the same
	// integration wait for it.
	hueChanges  sync.Mutex
	mqttChanges sync.Mutex
}

// NewService creates the service. It connects nothing until [Service.AfterInitialize].
func NewService(
	server ServerConfig,
	hue keyvalue.Storage[*HueSettings],
	mqtt keyvalue.Storage[*MQTTSettings],
	connections Connections,
	bridges Bridges,
) *Service {
	return &Service{server: server, hue: hue, mqtt: mqtt, connections: connections, bridges: bridges}
}

// AfterInitialize implements [lifecycle.AfterInitialize]: connects what is set up. A connection that fails is
// logged and does not stop the server.
func (s *Service) AfterInitialize(ctx context.Context) error {
	// Before the server listens, so nothing changes them yet

	hue, source, err := s.hueSettings(ctx)
	if err == nil && source != SourceNone && hue.complete() {
		err = s.connections.ConnectHue(ctx, hue)
	}
	if err != nil {
		logger.From(ctx).Error("could not connect the integration", "integration", Hue, "error", err)
	}

	mqtt, source, err := s.mqttSettings(ctx)
	if err == nil && source != SourceNone && mqtt.complete() {
		err = s.connections.ConnectMQTT(ctx, mqtt)
	}
	if err != nil {
		logger.From(ctx).Error("could not connect the integration", "integration", MQTT, "error", err)
	}

	return nil
}

// AfterShutDown implements [lifecycle.AfterShutDown].
func (s *Service) AfterShutDown(ctx context.Context) error {
	s.hueChanges.Lock()
	defer s.hueChanges.Unlock()
	s.mqttChanges.Lock()
	defer s.mqttChanges.Unlock()

	return errors.Join(s.connections.ConnectHue(ctx, nil), s.connections.ConnectMQTT(ctx, nil))
}

// List returns every integration that can be set up.
func (s *Service) List(ctx context.Context) ([]Integration, error) {
	hue, err := s.Get(ctx, Hue)
	if err != nil {
		return nil, err
	}
	mqtt, err := s.Get(ctx, MQTT)
	if err != nil {
		return nil, err
	}

	return []Integration{hue, mqtt}, nil
}

// Get returns one integration.
func (s *Service) Get(ctx context.Context, id string) (Integration, error) {
	result := Integration{ID: id}

	switch id {
	case Hue:
		settings, source, err := s.hueSettings(ctx)
		if err != nil {
			return result, err
		}
		result.Source = source
		if source != SourceNone {
			result.Address, result.HasSecret = settings.Bridge, settings.AppKey != ""
		}
	case MQTT:
		settings, source, err := s.mqttSettings(ctx)
		if err != nil {
			return result, err
		}
		result.Source = source
		if source != SourceNone {
			result.Address, result.Username, result.HasSecret = settings.Broker, settings.Username, settings.Password != ""
		}
	default:
		return result, ErrUnknownIntegration
	}

	state, err := s.connections.State(id)
	result.State = state
	if err != nil {
		result.Error = err.Error()
	}

	return result, nil
}

// SaveHue saves and connects the Hue settings. An empty app key keeps the saved one, for the same bridge only.
func (s *Service) SaveHue(ctx context.Context, by string, settings HueSettings) (Integration, error) {
	ctx, span := startSpan(ctx, "integrations.Save", Hue)
	defer span.End()

	s.hueChanges.Lock()
	defer s.hueChanges.Unlock()

	err := s.saveHue(ctx, &settings)
	if err != nil {
		xtrace.Fail(span, err)

		return Integration{}, err
	}
	logger.From(ctx).Info("integration saved", "integration", Hue, "userId", by, "bridge", settings.Bridge)

	return s.Get(ctx, Hue)
}

// SaveMQTT saves and connects the MQTT settings. An empty password keeps the saved one, for the same broker and
// username only. Without a username there is no password.
func (s *Service) SaveMQTT(ctx context.Context, by string, settings MQTTSettings) (Integration, error) {
	ctx, span := startSpan(ctx, "integrations.Save", MQTT)
	defer span.End()

	s.mqttChanges.Lock()
	defer s.mqttChanges.Unlock()

	err := s.saveMQTT(ctx, &settings)
	if err != nil {
		xtrace.Fail(span, err)

		return Integration{}, err
	}
	logger.From(ctx).Info("integration saved", "integration", MQTT, "userId", by)

	return s.Get(ctx, MQTT)
}

// Remove forgets the saved settings of an integration and disconnects it.
func (s *Service) Remove(ctx context.Context, by, id string) error {
	ctx, span := startSpan(ctx, "integrations.Remove", id)
	defer span.End()

	lock := &s.hueChanges
	if id == MQTT {
		lock = &s.mqttChanges
	}
	lock.Lock()
	defer lock.Unlock()

	err := s.remove(ctx, id)
	if err != nil {
		xtrace.Fail(span, err)

		return err
	}
	logger.From(ctx).Info("integration removed", "integration", id, "userId", by)

	return nil
}

// Discover returns the Hue bridges that can be found.
func (s *Service) Discover(ctx context.Context) ([]Bridge, error) {
	ctx, span := startSpan(ctx, "integrations.Discover", Hue)
	defer span.End()

	bridges, err := s.bridges.Discover(ctx)
	if err != nil {
		xtrace.Fail(span, err)
		logger.From(ctx).Warn("could not search for hue bridges", "error", err)
	}

	return bridges, err
}

// Pair asks the bridge for an application key and saves it with the bridge. It returns [ErrLinkButton] while the
// button of the bridge has not been pressed.
func (s *Service) Pair(ctx context.Context, by, address string) (Integration, error) {
	ctx, span := startSpan(ctx, "integrations.Pair", Hue)
	defer span.End()

	if s.server.Hue != nil {
		return Integration{}, ErrManagedByServer
	}
	if err := s.connections.CheckHue(&HueSettings{Bridge: address}); err != nil {
		return Integration{}, fmt.Errorf("%w: %w", ErrInvalidSettings, err)
	}

	// Outside the lock: the bridge may take its time
	key, err := s.bridges.Pair(ctx, address)
	if err != nil {
		if !errors.Is(err, ErrLinkButton) {
			xtrace.Fail(span, err)
			logger.From(ctx).Warn("could not pair with the hue bridge", "userId", by, "bridge", address, "error", err)
		}

		return Integration{}, err
	}

	// The bridge has handed out the key, so it is saved even when the request ends now
	saved, err := s.SaveHue(context.WithoutCancel(ctx), by, HueSettings{Bridge: address, AppKey: key})
	if err != nil {
		xtrace.Fail(span, err)
	}

	return saved, err
}

func (s *Service) saveHue(ctx context.Context, settings *HueSettings) error {
	if s.server.Hue != nil {
		return ErrManagedByServer
	}
	if err := s.connections.CheckHue(settings); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSettings, err)
	}

	if settings.AppKey == "" {
		current, source, err := s.hueSettings(ctx)
		if err != nil {
			return err
		}
		if source == SourceNone || current.Bridge != settings.Bridge {
			return ErrSecretRequired
		}
		settings.AppKey = current.AppKey
	}

	if err := s.hue.Set(ctx, settings); err != nil {
		return fmt.Errorf("saving the hue settings: %w", err)
	}

	// The connection outlives the request
	return s.connections.ConnectHue(context.WithoutCancel(ctx), settings)
}

func (s *Service) saveMQTT(ctx context.Context, settings *MQTTSettings) error {
	if s.server.MQTT != nil {
		return ErrManagedByServer
	}
	if err := s.connections.CheckMQTT(settings); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSettings, err)
	}

	switch {
	case settings.Username == "" && settings.Password != "":
		return fmt.Errorf("%w: a password needs a username", ErrInvalidSettings)
	case settings.Username != "" && settings.Password == "":
		current, source, err := s.mqttSettings(ctx)
		if err != nil {
			return err
		}
		same := source != SourceNone && current.Broker == settings.Broker && current.Username == settings.Username
		if !same && source != SourceNone && current.Password != "" {
			return ErrSecretRequired
		}
		if same {
			settings.Password = current.Password
		}
	}

	if err := s.mqtt.Set(ctx, settings); err != nil {
		return fmt.Errorf("saving the mqtt settings: %w", err)
	}

	return s.connections.ConnectMQTT(context.WithoutCancel(ctx), settings)
}

func (s *Service) remove(ctx context.Context, id string) error {
	switch id {
	case Hue:
		if s.server.Hue != nil {
			return ErrManagedByServer
		}
		if _, err := s.hue.Delete(ctx, &HueSettings{}); err != nil {
			return fmt.Errorf("removing the hue settings: %w", err)
		}

		return s.connections.ConnectHue(context.WithoutCancel(ctx), nil)
	case MQTT:
		if s.server.MQTT != nil {
			return ErrManagedByServer
		}
		if _, err := s.mqtt.Delete(ctx, &MQTTSettings{}); err != nil {
			return fmt.Errorf("removing the mqtt settings: %w", err)
		}

		return s.connections.ConnectMQTT(context.WithoutCancel(ctx), nil)
	default:
		return ErrUnknownIntegration
	}
}

// hueSettings returns the settings in use, nil with [SourceNone].
func (s *Service) hueSettings(ctx context.Context) (*HueSettings, Source, error) {
	if s.server.Hue != nil {
		return s.server.Hue, SourceServer, nil
	}

	return saved(ctx, s.hue, Hue)
}

// mqttSettings returns the settings in use, nil with [SourceNone].
func (s *Service) mqttSettings(ctx context.Context) (*MQTTSettings, Source, error) {
	if s.server.MQTT != nil {
		return s.server.MQTT, SourceServer, nil
	}

	return saved(ctx, s.mqtt, MQTT)
}

func saved[T keyvalue.Identifiable](ctx context.Context, storage keyvalue.Storage[T], id string) (T, Source, error) {
	var none T
	settings, err := storage.Get(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return none, SourceNone, nil
	}
	if err != nil {
		return none, SourceNone, fmt.Errorf("reading the %s settings: %w", id, err)
	}

	return settings, SourceSaved, nil
}

// complete says whether there is enough to connect, the server configuration may give only part.
func (s *HueSettings) complete() bool { return s.Bridge != "" && s.AppKey != "" }

func (s *MQTTSettings) complete() bool { return s.Broker != "" }

func startSpan(ctx context.Context, name, integration string) (context.Context, trace.Span) {
	return tracer.Start(ctx, name, trace.WithAttributes(attribute.String("integration.id", integration)))
}
