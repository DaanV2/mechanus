package logging

import (
	"net/http"

	"github.com/charmbracelet/log"
)

// HttpMiddleware is a middleware that logs the incoming HTTP requests.
func HttpMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The path only: query strings carry secrets, such as the invite of a signup link
		logger := log.With("requestMethod", r.Method, "requestPath", r.URL.Path, "remoteAddr", r.RemoteAddr)
		logger.Debug("request", "contentLength", r.ContentLength)

		r = r.WithContext(Context(r.Context(), logger))

		next.ServeHTTP(w, r)
	})
}
