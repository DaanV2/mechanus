package mdns

import (
	"fmt"
	"net"

	"golang.org/x/net/dns/dnsmessage"
)

// service is what gets told about the server, made once from the configuration. Only the address isn't in here, that
// depends on the network the message goes to and can change while running.
type service struct {
	serviceType  dnsmessage.Name
	instanceName dnsmessage.Name
	hostname     dnsmessage.Name

	// Copy these into the answers of a message, they are shared between connections
	ptr dnsmessage.Resource
	srv dnsmessage.Resource
	txt dnsmessage.Resource
}

// newService prepares the names and records, fails on a name that doesn't fit in DNS.
func newService(conf ServerConfig) (*service, error) {
	serviceType, err := dnsmessage.NewName(conf.serviceType())
	if err != nil {
		return nil, fmt.Errorf("service type %q: %w", conf.serviceType(), err)
	}
	instanceName, err := dnsmessage.NewName(conf.instanceName())
	if err != nil {
		return nil, fmt.Errorf("instance name %q: %w", conf.instanceName(), err)
	}
	hostname, err := dnsmessage.NewName(conf.Host() + ".")
	if err != nil {
		return nil, fmt.Errorf("host name %q: %w", conf.Host(), err)
	}

	return &service{
		serviceType:  serviceType,
		instanceName: instanceName,
		hostname:     hostname,
		ptr:          BuildPTRRecord(serviceType, instanceName),
		srv:          BuildSRVRecord(instanceName, hostname, conf.Port),
		txt:          BuildTXTRecord(instanceName, txtRecords),
	}, nil
}

// announcement is the unasked for message telling the LAN about the service.
func (s *service) announcement(ip net.IP) *dnsmessage.Message {
	records := []dnsmessage.Resource{s.ptr, s.srv, s.txt}
	// Without a network there is no address to give, 0.0.0.0 would only be remembered
	if ip.To4() != nil {
		records = append(records, BuildARecord(s.hostname, [4]byte(ip.To4())))
	}

	return &dnsmessage.Message{
		Response: true, Authoritative: true,
		Answers: records,
	}
}
