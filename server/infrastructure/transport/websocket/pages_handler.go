package websocket

import (
	"context"
	"net/http"
	"time"

	cwebsocket "github.com/coder/websocket"

	"github.com/DaanV2/mechanus/server/application/services/updates"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	mhttp "github.com/DaanV2/mechanus/server/infrastructure/transport/http"
)

const (
	PagesLogger logging.Prefixed = "websocket-pages"

	// DefaultKeepAlive is how long the server stays silent at most to a page that follows something. The pages
	// reconnect when they hear nothing for longer.
	DefaultKeepAlive = 30 * time.Second
)

var _ http.Handler = &PagesHandler{}

// CampaignAccess decides who can see a campaign.
type CampaignAccess interface {
	// CheckVisible returns an error when the caller can't see the campaign. The errors are connect errors.
	CheckVisible(ctx context.Context, jwt authentication.JWTContext, campaignID string) error
}

// PagesHandler accepts the WebSocket of the pages people work on, and tells them which of the topics they follow
// changed. It never sends what they changed into, the pages read that with the calls that check who may see it.
type PagesHandler struct {
	updates    *updates.Service
	identities *authentication.IdentityResolver
	sessions   *authentication.SessionWatcher
	campaigns  CampaignAccess
	keepAlive  time.Duration
}

// NewPagesHandler creates a new PagesHandler, that is never silent for longer than keepAlive.
func NewPagesHandler(updateService *updates.Service, identities *authentication.IdentityResolver, sessions *authentication.SessionWatcher, campaigns CampaignAccess, keepAlive time.Duration) *PagesHandler {
	return &PagesHandler{updates: updateService, identities: identities, sessions: sessions, campaigns: campaigns, keepAlive: keepAlive}
}

// Route returns the handler guarded by its policy: signed-in users. What they may follow is checked per topic.
func (h *PagesHandler) Route() http.Handler {
	return mhttp.RequirePolicy(h.identities, authentication.PolicyRole(roles.Viewer), h)
}

// ServeHTTP implements http.Handler. It returns when the connection ended.
func (h *PagesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	identity := authentication.IdentityFromContext(r.Context())
	logger, ctx := PagesLogger.With("connectionId", r.PathValue("id"), "userId", identity.ID).FromUpdate(r.Context())

	conn, err := accept(w, r)
	if err != nil {
		logger.Warn("Could not open websocket", "error", err)

		return
	}
	logger.Debug("page connected")
	defer logger.Debug("page disconnected")
	defer countPage(ctx)()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	p := &page{PagesHandler: h, conn: conn, identity: identity}
	go func() {
		// The connection doesn't outlive the token it was opened with
		if err := h.sessions.Watch(ctx, identity.Token, identity.ExpiresAt); err != nil {
			p.close(ctx, cwebsocket.StatusPolicyViolation, err.Error())
		}
	}()

	p.read(ctx)
}
