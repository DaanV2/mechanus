package hue_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/DaanV2/mechanus/server/application/services/integrations"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/hue"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Setup", func() {
	finds := func(bridges []integrations.Bridge, err error) hue.SetupOption {
		return hue.WithSearch(func(context.Context) ([]integrations.Bridge, error) { return bridges, err })
	}
	discovery := func(status int, body string) (hue.SetupOption, *int) {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls++
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}))
		DeferCleanup(server.Close)

		return hue.WithDiscovery(server.URL, server.Client()), &calls
	}

	It("does not ask online when the network has a bridge", func(ctx SpecContext) {
		online, calls := discovery(http.StatusOK, `[]`)
		local := []integrations.Bridge{{ID: "a", Address: "192.168.1.20"}}

		found, err := hue.NewSetup(finds(local, nil), online).Discover(ctx)

		Expect(err).ToNot(HaveOccurred())
		Expect(found).To(Equal(local))
		Expect(*calls).To(BeZero())
	})

	It("asks online when the network has none, keeping local addresses", func(ctx SpecContext) {
		online, _ := discovery(http.StatusOK, `[
			{"id":"a","internalipaddress":"192.168.1.20"},
			{"id":"b","internalipaddress":"8.8.8.8"},
			{"id":"c","internalipaddress":"evil.example"}
		]`)

		found, err := hue.NewSetup(finds(nil, errors.New("no multicast")), online).Discover(ctx)

		Expect(err).ToNot(HaveOccurred())
		Expect(found).To(Equal([]integrations.Bridge{{ID: "a", Address: "192.168.1.20"}}))
	})

	It("fails when neither can be searched", func(ctx SpecContext) {
		online, _ := discovery(http.StatusTooManyRequests, ``)

		_, err := hue.NewSetup(finds(nil, nil), online).Discover(ctx)

		Expect(err).To(MatchError(integrations.ErrBridge))
	})

	DescribeTable("pairing",
		func(ctx SpecContext, body string, key string, expected error) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				Expect(r.Method + " " + r.URL.Path).To(Equal("POST /api"))
				// A real bridge refuses generateclientkey being false, so it is not sent
				Expect(io.ReadAll(r.Body)).To(MatchJSON(`{"devicetype":"mechanus#server"}`))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			}))
			DeferCleanup(server.Close)
			setup := hue.NewSetup(hue.WithBridgeClient(server.Client()))

			got, err := setup.Pair(ctx, server.Listener.Addr().String())

			Expect(got).To(Equal(key))
			if expected == nil {
				Expect(err).ToNot(HaveOccurred())
			} else {
				Expect(err).To(MatchError(expected))
				Expect(err.Error()).ToNot(ContainSubstring("secret"))
			}
		},
		Entry("gets the key", `[{"success":{"username":"secret"}}]`, "secret", nil),
		Entry("waits for the button", `[{"error":{"type":101,"description":"link button not pressed"}}]`, "", integrations.ErrLinkButton),
		Entry("reports a refusal", `[{"error":{"type":7,"description":"invalid value"}}]`, "", integrations.ErrBridge),
		Entry("reports an empty answer", `[]`, "", integrations.ErrBridge),
	)

	It("refuses an address it cannot use", func(ctx SpecContext) {
		_, err := hue.NewSetup().Pair(ctx, "http://bridge/path")

		Expect(err).To(MatchError(hue.ErrInvalidBridge))
	})

	It("only trusts a bridge with a Hue certificate", func(ctx SpecContext) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			Fail("must not be reached")
		}))
		DeferCleanup(server.Close)

		_, err := hue.NewSetup().Pair(ctx, server.Listener.Addr().String())

		Expect(err).To(MatchError(integrations.ErrBridge))
	})
})
