package hue

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/DaanV2/mechanus/server/application/services/integrations"
	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/ipv4"
)

const (
	bridgeService = "_hue._tcp.local."
	// searchTime is how long bridges get to answer on the local network.
	searchTime = time.Second * 3
	// unicastResponse asks for the answer to be sent to the asker alone (RFC 6762, 5.4).
	unicastResponse = 1 << 15
	maxPacket       = 9000
)

var mdnsGroup = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}

// searchNetwork returns the bridges that answer an mDNS query within [searchTime].
//
// It asks from a port of its own, so bridges answer it directly. Listening on the mDNS port, as mDNS libraries do,
// misses the answers on systems where that port is shared, such as Windows.
func searchNetwork(ctx context.Context) ([]integrations.Bridge, error) {
	addresses, err := multicastAddresses()
	if err != nil {
		return nil, fmt.Errorf("searching the network: %w", err)
	}

	return search(ctx, addresses, mdnsGroup, searchTime)
}

// search sends the query from each address to target and collects who answers within wait.
func search(ctx context.Context, from []net.IP, target *net.UDPAddr, wait time.Duration) ([]integrations.Bridge, error) {
	query, err := bridgeQuery()
	if err != nil {
		return nil, fmt.Errorf("searching the network: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()

	var (
		lock  sync.Mutex
		found []integrations.Bridge
		errs  []error
		wg    sync.WaitGroup
	)
	for _, address := range from {
		wg.Go(func() {
			err := ask(ctx, address, target, query, func(b integrations.Bridge) {
				lock.Lock()
				defer lock.Unlock()
				if !slices.ContainsFunc(found, func(other integrations.Bridge) bool { return other.Address == b.Address }) {
					found = append(found, b)
				}
			})
			if err != nil {
				lock.Lock()
				defer lock.Unlock()
				errs = append(errs, err)
			}
		})
	}
	wg.Wait()

	// An interface that cannot be used does not matter while another can
	if len(from) > 0 && len(errs) == len(from) {
		return nil, fmt.Errorf("searching the network: %w", errors.Join(errs...))
	}

	return found, nil
}

// ask queries from one address until ctx is done.
func ask(ctx context.Context, from net.IP, target *net.UDPAddr, query []byte, found func(integrations.Bridge)) error {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: from})
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.SetReadDeadline(time.Now()) })
	defer stop()

	if target.IP.IsMulticast() {
		if iface := interfaceOf(from); iface != nil {
			// Without it the system sends on its default interface, which the bound address then has to match
			_ = ipv4.NewPacketConn(conn).SetMulticastInterface(iface)
		}
	}
	if _, err := conn.WriteToUDP(query, target); err != nil {
		return err
	}

	buf := make([]byte, maxPacket)
	for {
		n, sender, err := conn.ReadFromUDP(buf)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return err
		}
		if bridge, ok := parseBridge(buf[:n]); ok {
			bridge.Address = sender.IP.String()
			found(bridge)
		}
	}
}

func bridgeQuery() ([]byte, error) {
	name, err := dnsmessage.NewName(bridgeService)
	if err != nil {
		return nil, err
	}
	message := dnsmessage.Message{Questions: []dnsmessage.Question{{
		Name:  name,
		Type:  dnsmessage.TypePTR,
		Class: dnsmessage.ClassINET | unicastResponse,
	}}}

	return message.Pack()
}

// parseBridge reads an mDNS answer, ok when it announces a Hue bridge. The address is where it came from.
func parseBridge(packet []byte) (bridge integrations.Bridge, ok bool) {
	var message dnsmessage.Message
	if err := message.Unpack(packet); err != nil || !message.Response {
		return bridge, false
	}

	records := slices.Concat(message.Answers, message.Additionals)
	for i := range records {
		record := &records[i]
		switch body := record.Body.(type) {
		case *dnsmessage.PTRResource:
			if strings.EqualFold(record.Header.Name.String(), bridgeService) {
				bridge.Name = strings.TrimSuffix(body.PTR.String(), "."+bridgeService)
				ok = true
			}
		case *dnsmessage.TXTResource:
			for _, text := range body.TXT {
				if id, isID := strings.CutPrefix(text, "bridgeid="); isID {
					bridge.ID = id
				}
			}
		}
	}

	return bridge, ok
}

// multicastAddresses returns the IPv4 address of every interface that can multicast.
func multicastAddresses() ([]net.IP, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	var result []net.IP
	for i := range interfaces {
		iface := &interfaces[i]
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagMulticast == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if ip := ipv4Of(iface); ip != nil {
			result = append(result, ip)
		}
	}

	return result, nil
}

func interfaceOf(ip net.IP) *net.Interface {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for i := range interfaces {
		if ip.Equal(ipv4Of(&interfaces[i])) {
			return &interfaces[i]
		}
	}

	return nil
}

func ipv4Of(iface *net.Interface) net.IP {
	addresses, err := iface.Addrs()
	if err != nil {
		return nil
	}
	for _, address := range addresses {
		if network, ok := address.(*net.IPNet); ok && network.IP.To4() != nil {
			return network.IP.To4()
		}
	}

	return nil
}
