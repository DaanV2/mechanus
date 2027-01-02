package scenes_test

import (
	"errors"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel/attribute"
)

var _ = Describe("Device metrics", func() {
	const (
		duration = "mechanus.device.instruction.duration"
		failures = "mechanus.device.instruction.failures"
	)

	var (
		driver *flakyDriver
		svc    *appscenes.SceneService
	)

	music := []attribute.KeyValue{
		attribute.String("operation", "apply"),
		attribute.String("device.kind", string(devices.KindMusic)),
		attribute.String("device.integration", devices.IntegrationSpotify),
	}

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
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     &stateStore{saved: map[string]scenes.State{}},
			Sessions:   sessions(&stateStore{}),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, nil, monitor.Track(driver)),
		})
		play(ctx, svc, campaign)
	})

	It("times every instruction, and counts no failure when it arrives", func(ctx SpecContext) {
		timed, failed := metrics.Count(ctx, duration, music...), metrics.Sum(ctx, failures, music...)

		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(metrics.Count(ctx, duration, music...)).To(Equal(timed + 1))
		Expect(metrics.Sum(ctx, failures, music...)).To(Equal(failed))
	})

	It("times and counts an instruction that fails", func(ctx SpecContext) {
		driver.setErr(errors.New("speaker is gone"))
		timed, failed := metrics.Count(ctx, duration, music...), metrics.Sum(ctx, failures, music...)

		Expect(allErrors(svc.Activate(ctx, "tavern", ""))).To(MatchError(ContainSubstring("speaker is gone")))

		Expect(metrics.Count(ctx, duration, music...)).To(Equal(timed + 1))
		Expect(metrics.Sum(ctx, failures, music...)).To(Equal(failed + 1))
	})

	It("counts an instruction for a device without a driver as a failure, without a duration", func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "lamp", Kind: devices.KindLight, Integration: devices.IntegrationHue})
		Expect(room.Bind("lights", "lamp")).To(Succeed())
		configs := configStore{"cave": {
			ID:           "cave",
			Instructions: scenes.Instructions{Lights: map[string]scenes.LightInstruction{"lights": {}}},
		}}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     &stateStore{saved: map[string]scenes.State{}},
			Sessions:   sessions(&stateStore{}),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, nil),
		})
		play(ctx, svc, campaign)
		hue := attribute.String("device.integration", devices.IntegrationHue)
		timed, failed := metrics.Count(ctx, duration, hue), metrics.Sum(ctx, failures, hue)

		Expect(allErrors(svc.Activate(ctx, "cave", ""))).To(MatchError(appscenes.ErrNoDriver))

		Expect(metrics.Count(ctx, duration, hue)).To(Equal(timed))
		Expect(metrics.Sum(ctx, failures, hue)).To(Equal(failed + 1))
	})

	It("measures the live changes sent to a screen", func(ctx SpecContext) {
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
			States:     &stateStore{saved: map[string]scenes.State{}},
			Sessions:   sessions(&stateStore{}),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, []appscenes.BattleMapDriver{&recordingBattleMaps{err: errors.New("tv is gone")}}, &recordingDriver{integration: devices.IntegrationScreen}),
		})
		play(ctx, svc, campaign)
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())

		update := attribute.String("operation", "update")
		timed, failed := metrics.Count(ctx, duration, update), metrics.Sum(ctx, failures, update)

		Expect(allErrors(svc.SetCamera(ctx, "tv", scenes.Camera{Zoom: 1}))).To(MatchError(ContainSubstring("tv is gone")))

		Expect(metrics.Count(ctx, duration, update)).To(Equal(timed + 1))
		Expect(metrics.Sum(ctx, failures, update)).To(Equal(failed + 1))
	})
})
