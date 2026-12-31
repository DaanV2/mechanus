package mdns

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"golang.org/x/net/ipv4"
)

const (
	ServerLogger logging.Prefixed = "mdns"
)

// Server handles service discovery via mdns, it starts the
type Server struct {
	conf *ServerConfig
	ctx  context.Context

	conns map[string]*serverConn
}

func NewServer(ctx context.Context, conf ServerConfig) (*Server, error) {
	serv := &Server{
		ctx:   ctx,
		conf:  &conf,
		conns: make(map[string]*serverConn),
	}

	err := serv.registerServer("udp4", MDNS_ADDRESS_IPV4, MDNS_PORT)
	if conf.IPV6 {
		err = errors.Join(err, serv.registerServer("udp6", MDNS_ADDRESS_IPV6, MDNS_PORT))
	}

	return serv, err
}

func (s *Server) registerServer(network, ip string, port int) error {
	addr := &net.UDPAddr{
		IP:   net.ParseIP(ip),
		Port: port,
	}

	conn, err := net.ListenMulticastUDP(network, s.conf.IFace, addr)
	if err != nil {
		return fmt.Errorf("error setting up upd network on %s:%d => %w", ip, port, err)
	}

	logger := ServerLogger.With("network", network)
	if network == "udp4" {
		s.joinAll(conn, addr, logger)
	}
	s.conns[ip] = newServerCon(s.ctx, s.conf, logger, conn, addr)

	return nil
}

// joinAll joins the group on every interface that can multicast, [net.ListenMulticastUDP] only joins the default one,
// which on a machine with virtual adapters may not be the LAN
func (s *Server) joinAll(conn *net.UDPConn, group *net.UDPAddr, logger logging.Enriched) {
	ifaces, err := net.Interfaces()
	if err != nil {
		logger.From(s.ctx).Warn("couldn't list the network interfaces, only the default one is used", "error", err)

		return
	}

	packets := ipv4.NewPacketConn(conn)
	// Off by default, which on Windows hides the questions of the machine the server runs on
	if err := packets.SetMulticastLoopback(true); err != nil {
		logger.From(s.ctx).Debug("couldn't hear the multicast of this machine", "error", err)
	}
	for i := range ifaces {
		if ifaces[i].Flags&net.FlagUp == 0 || ifaces[i].Flags&net.FlagMulticast == 0 {
			continue
		}
		// The default one is joined already, which is an error here
		if err := packets.JoinGroup(&ifaces[i], group); err != nil {
			logger.From(s.ctx).Debug("didn't join the multicast group", "interface", ifaces[i].Name, "error", err)
		}
	}
}

// Listen implements [servers.Server.Listen]
func (s *Server) Listen() {
	ServerLogger.From(s.ctx).Info("starting mdns server", "host", s.conf.Host(), "port", s.conf.Port)

	for _, conn := range s.conns {
		go conn.Listen()
	}
}

// Listen implements [servers.Server.Shutdown]
func (s *Server) Shutdown(ctx context.Context) {
	wg := &sync.WaitGroup{}

	for _, conn := range s.conns {
		wg.Add(1)

		go conn.Shutdown(ctx, wg)
	}

	wg.Wait()
}
