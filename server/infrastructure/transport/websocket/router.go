package websocket

import (
	"net/http"

	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
)

// NewWebsocketRouter returns the routes of the WebSockets, one per kind of connection: a screen gets its own state, a page
// is told what to read again.
func NewWebsocketRouter(screens *WebsocketHandler, pages *PagesHandler) *http.ServeMux {
	router := http.NewServeMux()
	// Room devices and users, the per-screen access check runs after this policy
	router.Handle("/api/v1/screen/{screenid}/{id}", screens.Route(authentication.PolicyDevice))
	router.Handle("/api/v1/pages/{id}", pages.Route())

	return router
}
