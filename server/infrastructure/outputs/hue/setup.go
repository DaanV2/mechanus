package hue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"

	"github.com/DaanV2/mechanus/server/application/services/integrations"
	"github.com/openhue/openhue-go"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
)

const (
	// discoveryURL lists the bridges that were last seen behind the public IPv4 address of the caller.
	discoveryURL = "https://discovery.meethue.com"
	maxDiscovery = 1 << 20
	// deviceType is how the bridge lists this server among its applications.
	deviceType = "mechanus#server"
	// linkButtonError is what a bridge answers while its button has not been pressed.
	linkButtonError = 101
)

var _ integrations.Bridges = &Setup{}

// Setup finds Hue bridges and gets application keys from them.
type Setup struct {
	search func(ctx context.Context) ([]integrations.Bridge, error)
	online string
	web    *http.Client // For the online discovery
	bridge *http.Client // For a bridge, nil trusts the Hue certificates
}

// SetupOption changes how a [Setup] looks for bridges and talks to them.
type SetupOption func(*Setup)

// WithSearch replaces the search of the local network.
func WithSearch(search func(ctx context.Context) ([]integrations.Bridge, error)) SetupOption {
	return func(s *Setup) { s.search = search }
}

// WithDiscovery replaces the online discovery service.
func WithDiscovery(url string, client *http.Client) SetupOption {
	return func(s *Setup) { s.online, s.web = url, client }
}

// WithBridgeClient replaces the client that trusts the Hue certificates, for a pretend bridge in tests.
func WithBridgeClient(client *http.Client) SetupOption {
	return func(s *Setup) { s.bridge = client }
}

// NewSetup creates a Setup.
func NewSetup(opts ...SetupOption) *Setup {
	s := &Setup{search: searchNetwork, online: discoveryURL, web: &http.Client{Timeout: requestTimeout}}
	for _, opt := range opts {
		opt(s)
	}

	return s
}

// Discover implements [integrations.Bridges]: it searches the local network, and asks the online discovery service
// when that finds nothing.
func (s *Setup) Discover(ctx context.Context) ([]integrations.Bridge, error) {
	ctx, span := tracer.Start(ctx, "hue.Discover", trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()

	found, searchErr := s.search(ctx)
	if searchErr != nil {
		logger.From(ctx).Warn("could not search the local network for hue bridges", "error", searchErr)
	}
	source := "lan"
	if len(found) == 0 {
		source = "online"
		var err error
		if found, err = s.ask(ctx); err != nil {
			err = fmt.Errorf("%w: %w", integrations.ErrBridge, errors.Join(searchErr, err))
			xtrace.Fail(span, err)

			return nil, err
		}
	}
	span.SetAttributes(attribute.String("hue.discovery.source", source), attribute.Int("hue.bridge.count", len(found)))
	logger.From(ctx).Debug("searched for hue bridges", "source", source, "count", len(found))

	return found, nil
}

// Pair implements [integrations.Bridges]. The answer holds the key, so it is kept out of errors and logs.
func (s *Setup) Pair(ctx context.Context, address string) (string, error) {
	ctx, span := tracer.Start(ctx, "hue.Pair", trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()

	key, err := s.pair(ctx, address)
	if err != nil && !errors.Is(err, integrations.ErrLinkButton) {
		xtrace.Fail(span, err)
	}

	return key, err
}

func (s *Setup) pair(ctx context.Context, address string) (string, error) {
	cfg := Config{Bridge: address}
	if err := cfg.Validate(); err != nil {
		return "", err
	}

	httpClient := s.bridge
	if httpClient == nil {
		var err error
		if httpClient, err = newHTTPClient(); err != nil {
			return "", err
		}
	}
	client, err := openhue.NewClientWithResponses("https://"+address, openhue.WithHTTPClient(httpClient))
	if err != nil {
		return "", fmt.Errorf("creating hue client: %w", err)
	}

	name := deviceType
	// generateclientkey is left out: a bridge refuses it being false
	resp, err := client.AuthenticateWithResponse(ctx, openhue.AuthenticateJSONRequestBody{Devicetype: &name})
	if err != nil {
		return "", fmt.Errorf("%w: %w", integrations.ErrBridge, err)
	}
	if resp.JSON200 == nil || len(*resp.JSON200) == 0 {
		return "", fmt.Errorf("%w: it answered %s", integrations.ErrBridge, strconv.Itoa(resp.StatusCode()))
	}

	answer := (*resp.JSON200)[0]
	switch {
	case answer.Error != nil && answer.Error.Type != nil && *answer.Error.Type == linkButtonError:
		return "", integrations.ErrLinkButton
	case answer.Error != nil && answer.Error.Description != nil:
		return "", fmt.Errorf("%w: %s", integrations.ErrBridge, *answer.Error.Description)
	case answer.Success == nil || answer.Success.Username == nil || *answer.Success.Username == "":
		return "", fmt.Errorf("%w: it gave no application key", integrations.ErrBridge)
	}

	return *answer.Success.Username, nil
}

// ask returns the bridges the online discovery service knows of.
func (s *Setup) ask(ctx context.Context) ([]integrations.Bridge, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.online, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("asking the discovery service: %w", err)
	}
	resp, err := s.web.Do(req)
	if err != nil {
		return nil, fmt.Errorf("asking the discovery service: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the discovery service answered %s", resp.Status)
	}

	var answer []struct {
		ID      string `json:"id"`
		Address string `json:"internalipaddress"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxDiscovery)).Decode(&answer); err != nil {
		return nil, fmt.Errorf("reading the discovery service: %w", err)
	}

	found := make([]integrations.Bridge, 0, len(answer))
	for _, b := range answer {
		// Only an address on a local network is a bridge we can reach
		if ip := net.ParseIP(b.Address); ip != nil && ip.IsPrivate() {
			found = append(found, integrations.Bridge{ID: b.ID, Address: b.Address})
		}
	}

	return found, nil
}
