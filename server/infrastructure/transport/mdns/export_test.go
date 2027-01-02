package mdns

import (
	"net"

	"golang.org/x/net/dns/dnsmessage"
)

// Service exposes service.
type Service = service

// NewService exposes newService.
var NewService = newService

// Respond exposes respond, the reply is nil when there is nothing to answer.
func (s *service) Respond(query *dnsmessage.Message, source *net.UDPAddr, ip net.IP) (*dnsmessage.Message, bool) {
	resp := s.buildResponse(query, source, ip)
	if resp == nil {
		return nil, false
	}

	return &resp.msg, resp.multicast
}

// Announcement exposes announcement.
func (s *service) Announcement(ip net.IP) *dnsmessage.Message {
	return s.announcement(ip)
}

// ServerConn exposes serverConn.
type ServerConn = serverConn

// NewServerConn exposes newServerCon.
var NewServerConn = newServerCon

// AnnounceLoop exposes announceLoop.
func (s *serverConn) AnnounceLoop() {
	s.announceLoop()
}
