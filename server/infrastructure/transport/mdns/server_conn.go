package mdns

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/ipv4"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/infrastructure/transport/mdns")

// maxMessageSize is the largest mDNS message (RFC 6762 §17), reading a bigger one is an error on Windows.
const maxMessageSize = 9000

type serverConn struct {
	service *service
	logger  logging.Enriched
	conn    *net.UDPConn
	// group is the multicast address this connection listens on
	group *net.UDPAddr
	// sending guards the outgoing multicast interface, which is a setting of the connection
	sending sync.Mutex
	// done is closed by Shutdown, which ends the announcements
	done     chan struct{}
	shutdown sync.Once
}

func newServerCon(service *service, logger logging.Enriched, conn *net.UDPConn, group *net.UDPAddr) *serverConn {
	return &serverConn{
		service: service,
		logger:  logger,
		conn:    conn,
		group:   group,
		done:    make(chan struct{}),
	}
}

func (s *serverConn) Listen() {
	logger := s.logger.Default()
	logger.Debug("starting mdns server")

	buffer := make([]byte, maxMessageSize)

	// The addresses announced are IPv4 ones, so only that group is told
	if s.group.IP.To4() != nil {
		go s.announceLoop()
	}

	for {
		n, src, err := s.conn.ReadFromUDP(buffer)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				logger.Debug("connection closed on upd server")

				return
			}

			logger.Error("error reading from UPD stream", "error", err, "source", src)

			continue
		}
		// faking a request ctx for tracing
		ctx := context.Background()

		s.handlePacket(ctx, buffer[:n], src)
	}
}

// Shutdown stops the announcements and closes the connection, which ends Listen.
func (s *serverConn) Shutdown(ctx context.Context) {
	logger := s.logger.From(ctx)
	logger.Debug("shutting down mdns server...")

	s.shutdown.Do(func() { close(s.done) })

	err := s.conn.Close()
	if err != nil {
		if errors.Is(err, net.ErrClosed) {
			return // Stopped.
		}

		logger.Error("error shutting down mdns server", "error", err)
	}
}

func (s *serverConn) handlePacket(ctx context.Context, data []byte, src *net.UDPAddr) {
	logger := s.logger.With("source", src).From(ctx)

	var msg dnsmessage.Message
	if err := msg.Unpack(data); err != nil {
		logger.Debug("couldn't read message", "error", err) // Anything on the LAN can send nonsense

		return
	}

	if msg.Response {
		return // ignore
	}

	// The address on the network of the one asking, a link local IPv6 source has no IPv4 route
	var ip net.IP
	if src.IP.To4() != nil {
		ip = localAddressFor(src)
	}
	if ip == nil {
		ip = LANAddress()
	}

	// Build response
	resp := s.service.buildResponse(&msg, src, ip)
	if resp == nil {
		return // nothing to answer
	}

	// Answer
	ctx, span := tracer.Start(ctx, "mdns.answer", trace.WithAttributes(
		attribute.String("network.peer.address", src.IP.String()),
		attribute.Bool("mdns.multicast", resp.multicast),
	))
	defer span.End()

	receiver := src
	if resp.multicast {
		// An IPv6 link local group only exists per interface, the zone says which
		receiver = &net.UDPAddr{IP: s.group.IP, Port: s.group.Port, Zone: src.Zone}
	}

	if err := s.sendMsg(ctx, receiver, &resp.msg, ip); err != nil {
		xtrace.Fail(span, err)
		s.logger.With("source", src).From(ctx).Error("failed to send mDNS response", "error", err)
	}
}

// sendMsg sends the message, a multicast one leaves from the interface that has the address ip.
func (s *serverConn) sendMsg(ctx context.Context, receiver *net.UDPAddr, msg *dnsmessage.Message, ip net.IP) error {
	s.logger.From(ctx).Debug("sending a dns message", "msgId", msg.ID, "receiver", receiver)
	packed, err := msg.Pack()
	if err != nil {
		return fmt.Errorf("error packing dns message: %w", err)
	}

	s.sending.Lock()
	defer s.sending.Unlock()

	if receiver.IP.IsMulticast() && receiver.IP.To4() != nil {
		if iface := interfaceWith(ip); iface != nil {
			if err := ipv4.NewPacketConn(s.conn).SetMulticastInterface(iface); err != nil {
				s.logger.From(ctx).Debug("couldn't pick the multicast interface", "interface", iface.Name, "error", err)
			}
		}
	}

	_, err = s.conn.WriteToUDP(packed, receiver)
	if err != nil {
		return fmt.Errorf("error writing dns message: %w", err)
	}

	return nil
}

// announceLoop announces the service every 30 seconds, until Shutdown.
func (s *serverConn) announceLoop() {
	s.logger.Default().Debug("starting mdns announcement loop")

	// Announce every 30 seconds (or on startup/change)
	for {
		if errors.Is(s.sendAnnouncement(), net.ErrClosed) {
			return
		}

		select {
		case <-time.After(30 * time.Second):
		case <-s.done:
			return
		}
	}
}

// sendAnnouncement tells everyone on the LAN who wants to listen about this service.
func (s *serverConn) sendAnnouncement() error {
	ctx, span := tracer.Start(context.Background(), "mdns.announce")
	defer span.End()

	ip := LANAddress()

	err := s.sendMsg(ctx, s.group, s.service.announcement(ip), ip)
	if err != nil && !errors.Is(err, net.ErrClosed) {
		xtrace.Fail(span, err)
		s.logger.From(ctx).Error("couldn't send mdns announcement", "error", err)
	}

	return err
}
