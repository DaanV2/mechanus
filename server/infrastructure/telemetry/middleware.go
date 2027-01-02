package telemetry

import (
	"net/http"
	"strings"

	"connectrpc.com/connect"
	"connectrpc.com/otelconnect"
	"github.com/DaanV2/mechanus/server/mechanus"
	"github.com/charmbracelet/log"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// TraceHttpMiddleware wraps an HTTP handler with OpenTelemetry instrumentation.
func TraceHttpMiddleware(cfg *Config, next http.Handler) http.Handler {
	if !cfg.Enabled {
		// Return the handler as-is if telemetry is disabled
		return next
	}

	// Wrap with otelhttp instrumentation
	return otelhttp.NewHandler(
		next,
		"server",
		otelhttp.WithServerName(mechanus.SERVICE_NAME),
		otelhttp.WithSpanNameFormatter(httpSpanName),
		otelhttp.WithFilter(isTraced),
	)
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

// TraceGRPCMiddleware returns a Connect interceptor that adds OpenTelemetry telemetry to gRPC requests.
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
