package telemetry_test

import (
	"net/http"
	"net/http/httptest"

	"github.com/DaanV2/mechanus/server/infrastructure/telemetry"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

var _ = Describe("Spans", func() {
	var exporter *tracetest.InMemoryExporter

	BeforeEach(func() {
		exporter = tracetest.NewInMemoryExporter()
		previous := otel.GetTracerProvider()
		otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter)))
		DeferCleanup(func() { otel.SetTracerProvider(previous) })
	})

	It("should start a span with its attributes", func(ctx SpecContext) {
		_, span := telemetry.Span(ctx, "area.Operation", attribute.String("scene.id", "tavern"))
		span.End()

		Expect(exporter.GetSpans()).To(HaveLen(1))
		Expect(exporter.GetSpans()[0].Attributes).To(ContainElement(attribute.String("scene.id", "tavern")))
	})

	Describe("of HTTP requests", func() {
		var receivedQuery string

		serve := func(ctx SpecContext, path string) {
			mux := http.NewServeMux()
			mux.HandleFunc("/scenes/{id}", func(_ http.ResponseWriter, r *http.Request) { receivedQuery = r.URL.RawQuery })
			mux.HandleFunc("/health", func(http.ResponseWriter, *http.Request) {})
			handler := telemetry.TraceHttpMiddleware(&telemetry.Config{Enabled: true}, mux)

			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil))
		}

		It("should name the span after the route, without the query string anywhere", func(ctx SpecContext) {
			serve(ctx, "/scenes/tavern?invite=secret-invite")

			Expect(exporter.GetSpans()).To(HaveLen(1))
			span := exporter.GetSpans()[0]
			Expect(span.Name).To(Equal("GET /scenes/{id}"))
			Expect(receivedQuery).To(Equal("invite=secret-invite"), "the handler still gets the query")
			for _, attr := range span.Attributes {
				Expect(attr.Value.String()).ToNot(ContainSubstring("secret-invite"), string(attr.Key))
			}
		})

		It("should name the span of an unknown path after its method", func(ctx SpecContext) {
			serve(ctx, "/nothing/here")

			Expect(exporter.GetSpans()).To(HaveLen(1))
			Expect(exporter.GetSpans()[0].Name).To(Equal("GET"))
		})

		It("should not trace health probes", func(ctx SpecContext) {
			serve(ctx, "/health")

			Expect(exporter.GetSpans()).To(BeEmpty())
		})
	})
})
