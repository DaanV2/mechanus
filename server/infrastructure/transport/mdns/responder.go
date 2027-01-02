package mdns

import (
	"net"
	"strings"

	"golang.org/x/net/dns/dnsmessage"
)

const (
	// unicastResponseBit is the top bit of the class of a question, asking for a unicast reply (RFC 6762 §5.4).
	unicastResponseBit dnsmessage.Class = 1 << 15
	// recordTTL is how long resolvers may remember a record, in seconds.
	recordTTL = 120
	// legacyTTL is the most a resolver that isn't an mDNS one gets (RFC 6762 §6.7).
	legacyTTL = 10
)

var txtRecords = []string{"path=/", "version=1.0"}

// response is a reply to a query and where it goes.
type response struct {
	msg       dnsmessage.Message
	multicast bool
}

// buildResponse builds the reply to a query from source, nil when there is nothing to answer. ip is the address of this
// machine as the source reaches it.
func (s *service) buildResponse(query *dnsmessage.Message, source *net.UDPAddr, ip net.IP) *response {
	var answers []dnsmessage.Resource

	unicast := true

	for _, q := range query.Questions { //nolint:gocritic // mdns isn't performed that much
		if ans := s.buildAnswer(&q, ip); len(ans) > 0 {
			answers = append(answers, ans...)
			unicast = unicast && q.Class&unicastResponseBit != 0
		}
	}

	if len(answers) == 0 {
		return nil // most queries on a LAN are about something else
	}

	resp := &response{
		msg: dnsmessage.Message{
			Header:  dnsmessage.Header{Response: true, Authoritative: true},
			Answers: answers,
		},
		multicast: !unicast,
	}

	// A query from another port comes from a plain DNS resolver, which expects a plain DNS reply (RFC 6762 §6.7)
	if source.Port != MDNS_PORT {
		resp.multicast = false
		resp.msg.ID = query.ID
		resp.msg.Questions = query.Questions

		for i := range resp.msg.Answers {
			resp.msg.Answers[i].Header.TTL = legacyTTL
		}
	}

	return resp
}

// buildAnswer returns the records for one question, names are compared without case (RFC 6762 §16).
func (s *service) buildAnswer(q *dnsmessage.Question, ip net.IP) []dnsmessage.Resource {
	name := q.Name.String()
	isTypeOrAll := func(t dnsmessage.Type) bool { return q.Type == t || q.Type == dnsmessage.TypeALL }

	var answers []dnsmessage.Resource

	switch {
	// Service Type
	case strings.EqualFold(name, s.serviceType.String()) && isTypeOrAll(dnsmessage.TypePTR):
		answers = append(answers, s.ptr)

	// Instance Name
	case strings.EqualFold(name, s.instanceName.String()):
		if isTypeOrAll(dnsmessage.TypeSRV) {
			answers = append(answers, s.srv)
		}
		if isTypeOrAll(dnsmessage.TypeTXT) {
			answers = append(answers, s.txt)
		}

	// Host name
	case strings.EqualFold(name, s.hostname.String()) && isTypeOrAll(dnsmessage.TypeA) && ip.To4() != nil:
		answers = append(answers, BuildARecord(s.hostname, [4]byte(ip.To4())))
	}

	return answers
}
