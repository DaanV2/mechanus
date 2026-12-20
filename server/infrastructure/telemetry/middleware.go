package telemetry

import (
	"context"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	"connectrpc.com/otelconnect"
	"github.com/DaanV2/mechanus/server/mechanus"
	"github.com/charmbracelet/log"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// TraceHttpMiddleware wraps an HTTP handler with OpenTelemetry instrumentation
func TraceHttpMiddleware(cfg *Config, next http.Handler) http.Handler {
	if !cfg.Enabled {
		// Return the handler as-is if telemetry is disabled
		return next
	}

	// Wrap with otelhttp instrumentation
	traced := otelhttp.NewHandler(
		restoreQuery(next),
		"server",
		otelhttp.WithServerName(mechanus.SERVICE_NAME),
		otelhttp.WithSpanNameFormatter(httpSpanName),
		otelhttp.WithFilter(isTraced),
	)

	return hideQuery(traced)
}

type queryKey struct{}

// hideQuery takes the query string off the request, so the instrumentation can't record it: query strings carry
// secrets such as invite IDs, and otelhttp only redacts a few signature parameters. restoreQuery puts it back.
func hideQuery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if query := r.URL.RawQuery; query != "" {
			r = r.Clone(context.WithValue(r.Context(), queryKey{}, query))
			r.URL.RawQuery = ""
		}
		next.ServeHTTP(w, r)
	})
}

// restoreQuery gives the handler the query string that hideQuery took off. It changes the request in place,
// because the instrumentation reads the route the mux sets on it afterwards.
func restoreQuery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if query, ok := r.Context().Value(queryKey{}).(string); ok {
			r.URL.RawQuery = query
		}
		next.ServeHTTP(w, r)
	})
}

// httpSpanName names a request after its method and route. The route is only known once the request has been
// routed, until then (and for requests that never are) the method is all there is: paths are unbounded.
func httpSpanName(_ string, r *http.Request) string {
	if r.Pattern == "" {
		return r.Method
	}
	if strings.Contains(r.Pattern, " ") { // The pattern names its method already
		return r.Pattern
	}

	return r.Method + " " + r.Pattern
}

// isTraced leaves the health and readiness probes out, they come in all the time and say nothing.
func isTraced(r *http.Request) bool {
	switch r.URL.Path {
	case "/health", "/healthz", "/ready", "/readyz":
		return false
	default:
		return true
	}
}

// TraceGRPCMiddleware returns a Connect interceptor that adds OpenTelemetry telemetry to gRPC requests
func TraceGRPCMiddleware(cfg *Config) connect.Interceptor {
	if !cfg.Enabled {
		return nil
	}

	otelInterceptor, err := otelconnect.NewInterceptor()
	if err != nil {
		log.Fatal("failed to create opentelemetry interceptor", "error", err)
	}

	return otelInterceptor
}
