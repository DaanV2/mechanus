package hue_test

import (
	"net"
	"time"

	"github.com/DaanV2/mechanus/server/application/services/integrations"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/hue"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/net/dns/dnsmessage"
)

var _ = Describe("Searching the network", func() {
	loopback := net.IPv4(127, 0, 0, 1)

	// responder answers every query with a PTR record of the service, as a bridge does
	responder := func(service string) *net.UDPAddr {
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: loopback})
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(conn.Close)

		go func() {
			defer GinkgoRecover()
			buf := make([]byte, 1500)
			for {
				_, from, err := conn.ReadFromUDP(buf)
				if err != nil {
					return
				}
				instance := dnsmessage.MustNewName("Hue Bridge - ABC." + service)
				answer := dnsmessage.Message{
					Header: dnsmessage.Header{Response: true},
					Answers: []dnsmessage.Resource{{
						Header: dnsmessage.ResourceHeader{Name: dnsmessage.MustNewName(service), Class: dnsmessage.ClassINET},
						Body:   &dnsmessage.PTRResource{PTR: instance},
					}},
					Additionals: []dnsmessage.Resource{{
						Header: dnsmessage.ResourceHeader{Name: instance, Class: dnsmessage.ClassINET},
						Body:   &dnsmessage.TXTResource{TXT: []string{"bridgeid=abc123"}},
					}},
				}
				packet, err := answer.Pack()
				Expect(err).ToNot(HaveOccurred())
				_, err = conn.WriteToUDP(packet, from)
				Expect(err).ToNot(HaveOccurred())
			}
		}()

		return conn.LocalAddr().(*net.UDPAddr)
	}

	It("finds a bridge that answers, at the address it answers from", func(ctx SpecContext) {
		found, err := hue.Search(ctx, []net.IP{loopback}, responder("_hue._tcp.local."), time.Millisecond*200)

		Expect(err).ToNot(HaveOccurred())
		Expect(found).To(Equal([]integrations.Bridge{{ID: "abc123", Name: "Hue Bridge - ABC", Address: "127.0.0.1"}}))
	})

	It("ignores other services", func(ctx SpecContext) {
		found, err := hue.Search(ctx, []net.IP{loopback}, responder("_printer._tcp.local."), time.Millisecond*200)

		Expect(err).ToNot(HaveOccurred())
		Expect(found).To(BeEmpty())
	})
})
