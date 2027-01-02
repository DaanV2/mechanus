package websocket_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var (
	metrics *util_test.Metrics
	// spans holds the spans that ended, reset it in the spec that looks at them.
	spans = tracetest.NewInMemoryExporter()
)

var _ = BeforeSuite(func() {
	metrics = util_test.InstallMetrics()
	// Once for the suite: a tracer keeps the first provider it is given
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(spans)))
})

func Test_Websocket(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Component: WebSocket Suite")
}
