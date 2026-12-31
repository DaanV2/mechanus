package mdns

import (
	"net"
	"strings"

	"golang.org/x/net/dns/dnsmessage"
)

const (
	// unicastResponseBit is the top bit of the class of a question, asking for a unicast reply (RFC 6762 §5.4)
	unicastResponseBit dnsmessage.Class = 1 << 15
	// recordTTL is how long resolvers may remember a record, in seconds
	recordTTL = 120
	// legacyTTL is the most a resolver that isn't an mDNS one gets (RFC 6762 §6.7)
	legacyTTL = 10
)

var txtRecords = []string{"path=/", "version=1.0"}

// response is a reply to a query and where it goes
type response struct {
	msg       dnsmessage.Message
	multicast bool
}

// respond builds the reply to a query from source, nil when there is nothing to answer. ip is the address of this
// machine as the source reaches it
func respond(conf ServerConfig, query *dnsmessage.Message, source *net.UDPAddr, ip net.IP) (*response, error) {
	var answers []dnsmessage.Resource

	unicast := true

	for _, q := range query.Questions { //nolint:gocritic // mdns isn't performed that much
		ans, err := answer(conf, &q, ip)
		if err != nil {
			return nil, err
		}

		if len(ans) > 0 {
			answers = append(answers, ans...)
			unicast = unicast && q.Class&unicastResponseBit != 0
		}
	}

	if len(answers) == 0 {
		return nil, nil //nolint:nilnil // most queries on a LAN are about something else, that is not an error
	}

	resp := &response{
		msg:       dnsmessage.Message{Header: dnsmessage.Header{Response: true, Authoritative: true}, Answers: answers},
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

	return resp, nil
}

// answer returns the records for one question, names are compared without case (RFC 6762 §16)
func answer(conf ServerConfig, q *dnsmessage.Question, ip net.IP) ([]dnsmessage.Resource, error) {
	serviceType, instanceName, hostname, err := recordNames(conf)
	if err != nil {
		return nil, err
	}

	name := q.Name.String()
	asks := func(t dnsmessage.Type) bool { return q.Type == t || q.Type == dnsmessage.TypeALL }

	var answers []dnsmessage.Resource

	switch {
	case strings.EqualFold(name, serviceType.String()) && asks(dnsmessage.TypePTR):
		answers = append(answers, BuildPTRRecord(serviceType, instanceName))

	case strings.EqualFold(name, instanceName.String()):
		if asks(dnsmessage.TypeSRV) {
			answers = append(answers, BuildSRVRecord(instanceName, hostname, conf.Port))
		}
		if asks(dnsmessage.TypeTXT) {
			answers = append(answers, BuildTXTRecord(instanceName, txtRecords))
		}

	case strings.EqualFold(name, hostname.String()) && asks(dnsmessage.TypeA) && ip.To4() != nil:
		answers = append(answers, BuildARecord(hostname, [4]byte(ip.To4())))
	}

	return answers, nil
}

// announcement is the unasked for message telling the LAN about the service
func announcement(conf ServerConfig, ip net.IP) (*dnsmessage.Message, error) {
	serviceType, instanceName, hostname, err := recordNames(conf)
	if err != nil {
		return nil, err
	}

	records := []dnsmessage.Resource{
		BuildPTRRecord(serviceType, instanceName),
		BuildSRVRecord(instanceName, hostname, conf.Port),
		BuildTXTRecord(instanceName, txtRecords),
	}
	// Without a network there is no address to give, 0.0.0.0 would only be remembered
	if ip.To4() != nil {
		records = append(records, BuildARecord(hostname, [4]byte(ip.To4())))
	}

	return &dnsmessage.Message{
		Response: true, Authoritative: true,
		Answers: records,
	}, nil
}

func recordNames(conf ServerConfig) (serviceType, instanceName, hostname dnsmessage.Name, err error) {
	if serviceType, err = dnsmessage.NewName(conf.serviceType()); err != nil {
		return serviceType, instanceName, hostname, err
	}
	if instanceName, err = dnsmessage.NewName(conf.instanceName()); err != nil {
		return serviceType, instanceName, hostname, err
	}
	hostname, err = dnsmessage.NewName(conf.Host() + ".")

	return serviceType, instanceName, hostname, err
}
