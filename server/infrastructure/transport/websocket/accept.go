package websocket

import (
	"net"
	"net/http"
	"strings"

	cwebsocket "github.com/coder/websocket"

	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
)

// accept upgrades the request to a WebSocket. It answers the request itself when that fails.
func accept(w http.ResponseWriter, r *http.Request) (*cwebsocket.Conn, error) {
	return cwebsocket.Accept(w, r, &cwebsocket.AcceptOptions{
		// A browser that offers subprotocols (to pass its token) fails the connection unless the server selects one.
		Subprotocols:   []string{authentication.WebsocketSubprotocol},
		OriginPatterns: sameHost(r.Host),
	})
}

// sameHost returns the patterns of the origins on the host, whatever their port: the client can be served by another
// server, as Vite does during development. A browser shares the cookie with the token that far too. Other sites are
// refused, CORS doesn't apply to a WebSocket.
func sameHost(host string) []string {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	host = strings.Trim(host, "[]")
	if strings.Contains(host, ":") { // IPv6, whose brackets have a meaning in a pattern
		host = `\[` + host + `\]`
	}

	return []string{host, host + ":*"}
}
