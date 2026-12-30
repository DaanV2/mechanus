package screens_test

import (
	"errors"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/DaanV2/mechanus/server/engine/devices"
	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

// Set once for the suite: the tracer of the package keeps the first provider it is given
var exporter = tracetest.NewInMemoryExporter()

var metrics *util_test.Metrics

var _ = BeforeSuite(func() {
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter)))
	metrics = util_test.InstallMetrics()
})

var _ = Describe("Message tracing", func() {
	// Other specs send messages too, and theirs can end late: this screen is only used here
	const screenID = "tv-traced"

	var (
		manager    *screens.ScreenManager
		controller *fakeController
	)

	BeforeEach(func() {
		manager = screens.NewScreenManager()
		controller = &fakeController{}
		manager.SetController(controller)
	})

	spansOfScreen := func() tracetest.SpanStubs {
		return slices.DeleteFunc(exporter.GetSpans(), func(s tracetest.SpanStub) bool {
			return !slices.Contains(s.Attributes, attribute.String("screen.id", screenID))
		})
	}

	It("traces every message on its own, marked as failed when the action failed", func(ctx SpecContext) {
		controller.err = errors.New("boom")
		client := connectScreen(ctx, manager, screenID, &access.ConnectionInfo{Type: devices.DeviceTypeDevice, DeviceID: screenID})

		client.send(ctx, moveMessage("1", "goblin", 1, 2))
		Expect(client.read(ctx).GetActionError()).ToNot(BeNil())

		Eventually(spansOfScreen).Should(HaveLen(1))
		span := spansOfScreen()[0]
		Expect(span.Name).To(Equal("screen.MoveEntity"))
		Expect(span.Parent.IsValid()).To(BeFalse())
		Expect(span.Status.Code).To(Equal(codes.Error))
		Expect(span.Attributes).To(ContainElement(attribute.String("device.id", screenID)))
	})
})
