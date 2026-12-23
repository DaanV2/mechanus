package servers_test

import (
	"net"
	"net/http"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/infrastructure/transport/http/servers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Server", func() {
	// takenPort returns a port something else is already listening on
	takenPort := func() uint16 {
		l, err := (&net.ListenConfig{}).Listen(GinkgoT().Context(), "tcp", "127.0.0.1:0")
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(l.Close)

		return uint16(l.Addr().(*net.TCPAddr).Port) //nolint:gosec // a TCP port fits
	}

	It("returns an error when the port is taken", func() {
		server := servers.NewServer("second", http.NotFoundHandler(), servers.Config{Host: "127.0.0.1", Port: takenPort()})

		Expect(server.Listen()).To(MatchError(ContainSubstring("error listening for server second")))
	})

	It("returns an error when the certificate can't be read", func() {
		missing := filepath.Join(GinkgoT().TempDir(), "missing.pem")
		server := servers.NewServer("tls", http.NotFoundHandler(), servers.Config{
			Host:        "127.0.0.1",
			TLSCertFile: missing,
			TLSKeyFile:  missing,
		})

		Expect(server.Listen()).To(MatchError(ContainSubstring("missing.pem")))
	})

	It("returns nil after being shut down", func(ctx SpecContext) {
		server := servers.NewServer("closed", http.NotFoundHandler(), servers.Config{Host: "127.0.0.1"})
		server.Shutdown(ctx)

		Expect(server.Listen()).To(Succeed())
	})
})
