package infrastructure_test

import (
	"bytes"
	"fmt"

	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/charmbracelet/log"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

var _ = Describe("Database observability", func() {
	It("keeps the values of queries out of the traces and logs", func(ctx SpecContext) {
		exporter := tracetest.NewInMemoryExporter()
		previous := otel.GetTracerProvider()
		otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter)))
		DeferCleanup(func() { otel.SetTracerProvider(previous) })

		// Opened with the logger of the application, the tracing plugin picks up the provider set above
		db, err := components.SetupDatabase(ctx, persistence.WithType(persistence.InMemory))
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(db.Close)
		exporter.Reset()

		out := &bytes.Buffer{}
		logCtx := logging.Context(ctx, log.NewWithOptions(out, log.Options{Level: log.DebugLevel}))

		var invite models.Invite
		Expect(db.WithContext(logCtx).First(&invite, "id = ?", "secret-invite").Error).To(HaveOccurred())

		Expect(out.String()).To(ContainSubstring("id = ?"))
		Expect(out.String()).ToNot(ContainSubstring("secret-invite"))

		spans := exporter.GetSpans()
		Expect(spans).ToNot(BeEmpty())
		Expect(fmt.Sprint(spans)).To(ContainSubstring("id = ?"))
		for _, span := range spans {
			for _, attr := range span.Attributes {
				Expect(attr.Value.String()).ToNot(ContainSubstring("secret-invite"), string(attr.Key))
			}
		}
	})
})
