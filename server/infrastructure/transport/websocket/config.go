package websocket

import (
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/config"
)

var (
	WebsocketConfigSet       = config.New("server.websocket")
	SessionCheckIntervalFlag = WebsocketConfigSet.Duration("server.websocket.session-check-interval", time.Minute, "How often the session behind an open connection is checked for revocation: a screen, or a page that follows changes. Connections are always closed once their token expires")
)

type WebsocketConfig struct {
	// How often the JTI of an open connection is checked for revocation, also that of an update stream.
	SessionCheckInterval time.Duration
}

func GetWebsocketConfig() WebsocketConfig {
	return WebsocketConfig{
		SessionCheckInterval: SessionCheckIntervalFlag.Value(),
	}
}
