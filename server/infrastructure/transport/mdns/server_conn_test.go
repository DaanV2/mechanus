package mdns_test

import (
	"net"
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/transport/mdns"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Connection", func() {
	It("stops announcing when it is shut down", func(ctx SpecContext) {
		loopback := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}

		// Stands in for the multicast group
		listener, err := net.ListenUDP("udp4", loopback)
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(listener.Close)
		group, ok := listener.LocalAddr().(*net.UDPAddr)
		Expect(ok).To(BeTrue())

		udp, err := net.ListenUDP("udp4", loopback)
		Expect(err).ToNot(HaveOccurred())
		service, err := mdns.NewService(mdns.ServerConfig{HostName: "mechanus", ServiceType: "_http._tcp.local", Port: 8080})
		Expect(err).ToNot(HaveOccurred())

		conn := mdns.NewServerConn(service, mdns.ServerLogger.With(), udp, group)
		stopped := make(chan struct{})
		go func() {
			defer close(stopped)
			conn.AnnounceLoop()
		}()

		// After the first announcement the loop waits for the next one, far longer than this test
		Expect(listener.SetReadDeadline(time.Now().Add(5 * time.Second))).To(Succeed())
		_, _, err = listener.ReadFromUDP(make([]byte, 9000))
		Expect(err).ToNot(HaveOccurred())
		Consistently(stopped, "50ms").ShouldNot(BeClosed())

		conn.Shutdown(ctx)
		Eventually(stopped).Should(BeClosed())

		conn.Shutdown(ctx) // A second time does no harm
	})
})
