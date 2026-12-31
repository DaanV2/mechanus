package mdns

import (
	"net"

	"golang.org/x/net/dns/dnsmessage"
)

// Respond exposes respond, the reply is nil when there is nothing to answer
func Respond(conf ServerConfig, query *dnsmessage.Message, source *net.UDPAddr, ip net.IP) (*dnsmessage.Message, bool, error) {
	resp, err := respond(conf, query, source, ip)
	if resp == nil {
		return nil, false, err
	}

	return &resp.msg, resp.multicast, err
}

// Announcement exposes announcement
var Announcement = announcement
