package scenes_test

import (
	"context"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A live change is not an instruction, but what comes after it has to know about it: otherwise the next change sends
// the whole battle map again.
var _ = Describe("A change after a live change", func() {
	var (
		screen *recordingDriver
		svc    *appscenes.SceneService
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())
		configs := configStore{"cave": {
			ID:       "cave",
			Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer}},
			Instructions: scenes.Instructions{
				Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "cave-map"}},
			},
		}}
		screen = &recordingDriver{integration: devices.IntegrationScreen}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     &stateStore{saved: map[string]scenes.State{}},
			Sessions:   sessions(&stateStore{}),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, []appscenes.BattleMapDriver{&recordingBattleMaps{}}, screen),
		})
		play(ctx, svc, campaign)
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		// The first move does instruct the screens
		Expect(allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 1, Y: 1}))).To(Succeed())
		screen.applied = nil
	})

	DescribeTable("doesn't send the battle map again",
		func(ctx SpecContext, live func(context.Context) error) {
			Expect(live(ctx)).To(Succeed())

			_, err := svc.SetMovementLock(ctx, true)
			Expect(err).ToNot(HaveOccurred())
			Expect(screen.applied).To(BeEmpty())
		},
		Entry("token", func(ctx context.Context) error {
			return allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 2, Y: 5}))
		}),
		Entry("camera", func(ctx context.Context) error {
			return allErrors(svc.SetCamera(ctx, "tv", scenes.Camera{Zoom: 2}))
		}),
		Entry("fog", func(ctx context.Context) error {
			return allErrors(svc.SetFogEnabled(ctx, "tv", true))
		}),
	)

	It("sends the map with the live changes when it did change", func(ctx SpecContext) {
		Expect(allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 2, Y: 5}))).To(Succeed())
		Expect(allErrors(svc.SetCamera(ctx, "tv", scenes.Camera{Zoom: 2}))).To(Succeed())

		_, err := svc.SetTouchLock(ctx, true)
		Expect(err).ToNot(HaveOccurred())

		Expect(screen.applied).To(HaveLen(1))
		ins, _ := screen.applied[0].instruction.(scenes.ScreenInstruction)
		Expect(ins.Positions).To(HaveKeyWithValue("hero", vectors.Vector2D{X: 2, Y: 5}))
		Expect(ins.Camera).To(Equal(&scenes.Camera{Zoom: 2}))
	})
})
