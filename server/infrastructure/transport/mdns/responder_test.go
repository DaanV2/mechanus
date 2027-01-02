package mdns_test

import (
	"net"
	"strings"

	"github.com/DaanV2/mechanus/server/infrastructure/transport/mdns"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/net/dns/dnsmessage"
)

var _ = Describe("Responder", func() {
	const unicastBit dnsmessage.Class = 1 << 15

	var (
		conf       = mdns.ServerConfig{HostName: "mechanus", ServiceType: "_http._tcp.local", Port: 8080}
		ip         = net.IPv4(192, 168, 1, 20)
		mdnsSource = &net.UDPAddr{IP: net.IPv4(192, 168, 1, 30), Port: mdns.MDNS_PORT}
		dnsSource  = &net.UDPAddr{IP: net.IPv4(192, 168, 1, 30), Port: 50000}

		service *mdns.Service
	)

	BeforeEach(func() {
		var err error
		service, err = mdns.NewService(conf)
		Expect(err).ToNot(HaveOccurred())
	})

	query := func(name string, t dnsmessage.Type, class dnsmessage.Class) *dnsmessage.Message {
		return &dnsmessage.Message{
			ID:        42,
			Questions: []dnsmessage.Question{{Name: dnsmessage.MustNewName(name), Type: t, Class: class}},
		}
	}

	DescribeTable("names the host under .local",
		func(configured string) {
			Expect(mdns.ServerConfig{HostName: configured}.Host()).To(Equal("mechanus.local"))
		},
		Entry("bare", "mechanus"),
		Entry("with a trailing dot", "mechanus."),
		Entry("with the domain", "mechanus.local"),
		Entry("fully qualified", "mechanus.LOCAL."),
	)

	DescribeTable("answers the address of the host",
		func(name string, t dnsmessage.Type) {
			resp, _ := service.Respond(query(name, t, dnsmessage.ClassINET), mdnsSource, ip)
			Expect(resp.Answers).To(HaveLen(1))
			Expect(resp.Answers[0].Body).To(Equal(&dnsmessage.AResource{A: [4]byte{192, 168, 1, 20}}))
		},
		Entry("A", "mechanus.local.", dnsmessage.TypeA),
		Entry("any type", "mechanus.local.", dnsmessage.TypeALL),
		Entry("other case", "Mechanus.Local.", dnsmessage.TypeA),
	)

	It("points the service at the .local host", func() {
		resp, _ := service.Respond(query("mechanus._http._tcp.local.", dnsmessage.TypeSRV, dnsmessage.ClassINET), mdnsSource, ip)
		Expect(resp.Answers).To(HaveLen(1))
		srv, ok := resp.Answers[0].Body.(*dnsmessage.SRVResource)
		Expect(ok).To(BeTrue())
		Expect(srv.Target.String()).To(Equal("mechanus.local."))
		Expect(srv.Port).To(Equal(uint16(8080)))
	})

	DescribeTable("says nothing",
		func(name string, address net.IP) {
			resp, _ := service.Respond(query(name, dnsmessage.TypeA, dnsmessage.ClassINET), mdnsSource, address)
			Expect(resp).To(BeNil())
		},
		Entry("about another host", "printer.local.", ip),
		Entry("without an address", "mechanus.local.", nil),
	)

	It("replies to an mDNS query on the group", func() {
		resp, multicast := service.Respond(query("mechanus.local.", dnsmessage.TypeA, dnsmessage.ClassINET), mdnsSource, ip)
		Expect(multicast).To(BeTrue())
		Expect(resp.ID).To(BeZero())
		Expect(resp.Questions).To(BeEmpty())
	})

	It("replies to the sender when asked to", func() {
		_, multicast := service.Respond(query("mechanus.local.", dnsmessage.TypeA, dnsmessage.ClassINET|unicastBit), mdnsSource, ip)
		Expect(multicast).To(BeFalse())
	})

	It("replies to a plain DNS resolver as a DNS server would", func() {
		resp, multicast := service.Respond(query("mechanus.local.", dnsmessage.TypeA, dnsmessage.ClassINET), dnsSource, ip)
		Expect(multicast).To(BeFalse())
		Expect(resp.ID).To(Equal(uint16(42)))
		Expect(resp.Questions).To(HaveLen(1))
		Expect(resp.Answers[0].Header.TTL).To(Equal(uint32(10)))
	})

	It("keeps the short time to live of a plain DNS reply out of later messages", func() {
		ptr := query("_http._tcp.local.", dnsmessage.TypePTR, dnsmessage.ClassINET)

		legacy, _ := service.Respond(ptr, dnsSource, ip)
		Expect(legacy.Answers[0].Header.TTL).To(Equal(uint32(10)))

		resp, _ := service.Respond(ptr, mdnsSource, ip)
		Expect(resp.Answers[0].Header.TTL).To(Equal(uint32(120)))
		Expect(service.Announcement(ip).Answers).To(HaveEach(HaveField("Header.TTL", uint32(120))))
	})

	It("refuses a host name that doesn't fit in DNS", func() {
		_, err := mdns.NewService(mdns.ServerConfig{HostName: strings.Repeat("a", 300), ServiceType: "_http._tcp.local"})
		Expect(err).To(HaveOccurred())
	})

	It("announces no address without a network", func() {
		msg := service.Announcement(nil)
		Expect(msg.Answers).To(HaveLen(3))
	})
})
