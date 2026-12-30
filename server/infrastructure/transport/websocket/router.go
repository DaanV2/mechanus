package websocket

import "net/http"

// NewWebsocketRouter returns the routes of the WebSockets, one per kind of connection: a screen gets its own state, a page
// is told what to read again.
func NewWebsocketRouter(screens *WebsocketHandler, pages *PagesHandler) *http.ServeMux {
	router := http.NewServeMux()
	router.Handle("/api/v1/screen/{screenid}/{id}", screens)
	router.Handle("/api/v1/pages/{id}", pages)

	return router
}
