package websocket

import "net/http"

// NewWebsocketRouter returns the routes of the WebSockets, one per kind of connection: a screen gets its own state, a page
// is told what to read again, and third party software gets the events.
func NewWebsocketRouter(screens *WebsocketHandler, pages *PagesHandler, events *EventsHandler) *http.ServeMux {
	router := http.NewServeMux()
	router.Handle("/api/v1/screen/{screenid}/{id}", screens)
	router.Handle("/api/v1/pages/{id}", pages)
	router.Handle("/api/v1/events/{id}", events)

	return router
}
