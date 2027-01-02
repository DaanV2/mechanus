package mdns

import "net"

// documentationAddress is never used, dialing it only asks which interface the default route goes over (RFC 5737).
var documentationAddress = &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 9}

// localAddressFor returns the IPv4 address of this machine that traffic to remote leaves from, nil when there is no
// route. Dialing UDP only picks the route, nothing is sent.
func localAddressFor(remote *net.UDPAddr) net.IP {
	conn, err := net.DialUDP("udp4", nil, remote)
	if err != nil {
		return nil
	}
	defer conn.Close() //nolint:errcheck // nothing was sent

	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || addr.IP.IsUnspecified() || addr.IP.IsLoopback() {
		return nil
	}

	return addr.IP.To4()
}

// LANAddress returns the IPv4 address other devices most likely reach this machine on, nil without a network.
// The default route comes first, as virtual adapters (Docker, WSL, Hyper-V) don't carry it.
func LANAddress() net.IP {
	for _, remote := range []*net.UDPAddr{documentationAddress, {IP: net.ParseIP(MDNS_ADDRESS_IPV4), Port: MDNS_PORT}} {
		if ip := localAddressFor(remote); ip != nil {
			return ip
		}
	}

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil && ipnet.IP.IsPrivate() {
			return ipnet.IP.To4()
		}
	}

	return nil
}

// interfaceWith returns the interface that has the address.
func interfaceWith(ip net.IP) *net.Interface {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	for i := range ifaces {
		addrs, err := ifaces[i].Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.Equal(ip) {
				return &ifaces[i]
			}
		}
	}

	return nil
}

// Addresses tells on which hosts devices on the LAN can reach the server.
type Addresses struct {
	conf ServerConfig
}

// NewAddresses creates the addresses of a server announced with the given configuration.
func NewAddresses(conf ServerConfig) *Addresses {
	return &Addresses{conf: conf}
}

// Hosts returns the announced name first, followed by the LAN address when there is one.
func (a *Addresses) Hosts() []string {
	hosts := []string{a.conf.Host()}
	if ip := LANAddress(); ip != nil {
		hosts = append(hosts, ip.String())
	}

	return hosts
}
