package scenes_test

import (
	"errors"
	"slices"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// Set once for the suite: the tracer of the package keeps the first provider it is given.
var exporter = tracetest.NewInMemoryExporter()

var metrics *util_test.Metrics

var _ = BeforeSuite(func() {
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter)))
	metrics = util_test.InstallMetrics()
})

func spanNamed(name string) tracetest.SpanStub {
	GinkgoHelper()

	spans := exporter.GetSpans()
	i := slices.IndexFunc(spans, func(s tracetest.SpanStub) bool { return s.Name == name })
	Expect(i).To(BeNumerically(">=", 0), "no span named %q", name)

	return spans[i]
}

var _ = Describe("Tracing", func() {
	var (
		driver *flakyDriver
		states *stateStore
		svc    *appscenes.SceneService
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "speaker", Kind: devices.KindMusic, Integration: devices.IntegrationSpotify})
		Expect(room.Bind("music", "speaker")).To(Succeed())

		configs := configStore{"tavern": {
			ID: "tavern",
			Instructions: scenes.Instructions{
				Music: map[string]scenes.MusicInstruction{"music": {Action: scenes.MusicPlay, Source: "spotify:playlist:tavern"}},
			},
		}}
		driver = &flakyDriver{integration: devices.IntegrationSpotify, blocked: map[string]chan struct{}{}}
		monitor := appdevices.NewMonitor(staticRoom{room}, 0)
		states = &stateStore{saved: map[string]scenes.State{}}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   sessions(states),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, nil, monitor.Track(driver)),
		})
		play(ctx, svc, campaign)
		exporter.Reset()
	})

	It("traces every device instruction under the change that caused it", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())

		activate, dispatch, apply := spanNamed("scenes.Activate"), spanNamed("scenes.Dispatch"), spanNamed("devices.Apply")
		Expect(dispatch.Parent.SpanID()).To(Equal(activate.SpanContext.SpanID()))
		Expect(apply.Parent.SpanID()).To(Equal(dispatch.SpanContext.SpanID()))
		Expect(apply.Attributes).To(ContainElements(
			attribute.String("device.id", "speaker"),
			attribute.String("device.integration", devices.IntegrationSpotify),
			attribute.String("scene.id", "tavern"),
		))
		Expect(apply.Status.Code).ToNot(Equal(codes.Error))
	})

	It("fails the spans of an instruction, not the one of the change that did happen", func(ctx SpecContext) {
		driver.setErr(errors.New("speaker is gone"))

		change, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(change.DeviceErrors).To(HaveLen(1))

		Expect(spanNamed("devices.Apply").Status.Code).To(Equal(codes.Error))
		Expect(spanNamed("scenes.Dispatch").Status.Code).To(Equal(codes.Error))
		Expect(spanNamed("scenes.Activate").Status.Code).ToNot(Equal(codes.Error))
	})

	It("fails the span of a screen that can't be told about a live change, not the one of the change", func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())
		configs := configStore{"cave": {
			ID: "cave",
			Instructions: scenes.Instructions{
				Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "cave-map"}},
			},
		}}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   sessions(states),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, []appscenes.BattleMapDriver{&recordingBattleMaps{err: errors.New("tv is gone")}}, &recordingDriver{integration: devices.IntegrationScreen}),
		})
		play(ctx, svc, campaign)
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())

		moved, err := svc.SetCamera(ctx, "tv", scenes.Camera{Zoom: 1})
		Expect(err).ToNot(HaveOccurred())
		Expect(moved.DeviceErrors).To(ConsistOf(MatchError(ContainSubstring("tv is gone"))))

		update, change := spanNamed("devices.Update"), spanNamed("scenes.SetCamera")
		Expect(update.Parent.SpanID()).To(Equal(change.SpanContext.SpanID()))
		Expect(update.Attributes).To(ContainElement(attribute.String("device.id", "tv")))
		Expect(update.Status.Code).To(Equal(codes.Error))
		Expect(change.Status.Code).ToNot(Equal(codes.Error))
	})

	It("fails the span of a change whose state can't be saved", func(ctx SpecContext) {
		states.err = errors.New("database is gone")

		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).To(HaveOccurred())

		Expect(spanNamed("scenes.Activate").Status.Code).To(Equal(codes.Error))
	})

	It("doesn't fail the span when asked for a scene that isn't configured", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "nowhere", "")
		Expect(err).To(MatchError(scenes.ErrSceneNotFound))

		Expect(spanNamed("scenes.Activate").Status.Code).ToNot(Equal(codes.Error))
	})
})
