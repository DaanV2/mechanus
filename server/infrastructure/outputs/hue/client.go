package hue

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/openhue/openhue-go"
)

// requestTimeout limits a single request to the bridge.
const requestTimeout = time.Second * 10

var (
	// ErrBridge is returned when the bridge refuses a request, or carries out only part of it.
	ErrBridge = errors.New("the hue bridge reported an error")
	// ErrNotConnected is returned when the bridge cannot be reached.
	ErrNotConnected = errors.New("not connected to the hue bridge")

	errNoCertificate = errors.New("the bridge presented no certificate")
	errRootCAs       = errors.New("parsing the hue root certificates")
)

// newHTTPClient returns a client that only trusts certificates signed by the Hue root CAs.
func newHTTPClient() (*http.Client, error) {
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(openhue.HueBridgeRootCAs)) {
		return nil, errRootCAs
	}

	transport, ok := http.DefaultTransport.(*http.Transport)
	if ok {
		transport = transport.Clone()
	} else {
		transport = &http.Transport{}
	}
	transport.Proxy = nil // The bridge is on the local network
	transport.TLSClientConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		// The certificate of a bridge names its ID, not its address, so the default check cannot succeed. The chain is
		// verified against the Hue root CAs in VerifyConnection instead.
		InsecureSkipVerify: true, //nolint:gosec // verified below
		VerifyConnection: func(state tls.ConnectionState) error {
			if len(state.PeerCertificates) == 0 {
				return errNoCertificate
			}
			intermediates := x509.NewCertPool()
			for _, cert := range state.PeerCertificates[1:] {
				intermediates.AddCert(cert)
			}
			_, err := state.PeerCertificates[0].Verify(x509.VerifyOptions{Roots: roots, Intermediates: intermediates})

			return err
		},
	}

	return &http.Client{Transport: transport, Timeout: requestTimeout}, nil
}

// newClient creates the API client of a bridge.
func newClient(cfg *Config, httpClient *http.Client) (*openhue.ClientWithResponses, error) {
	return openhue.NewClientWithResponses(
		"https://"+cfg.Bridge,
		openhue.WithHTTPClient(httpClient),
		openhue.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
			req.Header.Set("Hue-Application-Key", cfg.AppKey)

			return nil
		}),
	)
}

// harmless is part of what the bridge says when it took a command that a light may not follow, such as one that is
// powered off at the wall. Whether a light can be reached is what its status says.
const harmless = "may not have effect"

// checkResponse turns what the bridge answered into warnings and an error. It answers 200 or 207 with a list of errors
// when only part of a request was carried out.
func checkResponse(status int, body []byte) (warnings []string, err error) {
	var answer openhue.ErrorResponse
	// Not every refusal has a JSON body, the status says enough then
	_ = json.Unmarshal(body, &answer)

	var failures []string
	for _, e := range answer.Errors {
		if strings.Contains(e.Description, harmless) {
			warnings = append(warnings, e.Description)
		} else {
			failures = append(failures, e.Description)
		}
	}

	accepted := status == http.StatusOK || status == http.StatusMultiStatus
	switch {
	case len(failures) > 0:
		return warnings, fmt.Errorf("%w: %d %s", ErrBridge, status, strings.Join(failures, "; "))
	case accepted && (status == http.StatusOK || len(warnings) > 0):
		return warnings, nil
	default:
		return warnings, fmt.Errorf("%w: %d %s", ErrBridge, status, http.StatusText(status))
	}
}
