package screens_test

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/screens"
)

// Set once for the suite: the tracer of the package keeps the first provider it is given
var exporter = tracetest.NewInMemoryExporter()

var _ = BeforeSuite(func() {
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter)))
})

var _ = Describe("Message tracing", func() {
	var (
		manager    *screens.ScreenManager
		controller *fakeController
	)

	BeforeEach(func() {
		manager = screens.NewScreenManager()
		controller = &fakeController{}
		manager.SetController(controller)
		exporter.Reset()
	})

	spans := func() []string {
		stubs := exporter.GetSpans()
		names := make([]string, 0, len(stubs))
		for i := range stubs {
			names = append(names, stubs[i].Name)
		}

		return names
	}

	It("traces every message on its own, marked as failed when the action failed", func(ctx SpecContext) {
		controller.err = errors.New("boom")
		client := connectScreen(ctx, manager, "tv-1", &screens.ConnectionInfo{Type: devices.DeviceTypeDevice, DeviceID: "tv-1"})

		client.send(ctx, moveMessage("1", "goblin", 1, 2))
		Expect(client.read(ctx).GetActionError()).ToNot(BeNil())

		Eventually(spans).Should(ContainElement("screen.MoveEntity"))
		span := exporter.GetSpans()[0]
		Expect(span.Parent.IsValid()).To(BeFalse())
		Expect(span.Status.Code).To(Equal(codes.Error))
		Expect(span.Attributes).To(ContainElements(
			attribute.String("screen.id", "tv-1"),
			attribute.String("device.id", "tv-1"),
		))
	})
})
