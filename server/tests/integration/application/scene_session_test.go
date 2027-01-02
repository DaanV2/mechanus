package application_test

import (
	"context"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// instructionRecorder is a screen driver that remembers what was sent.
type instructionRecorder struct{ scenes []scenes.Ref }

func (r *instructionRecorder) Integration() string { return devices.IntegrationScreen }

func (r *instructionRecorder) Apply(_ context.Context, scene scenes.Ref, _ string, _ *devices.Device, _ scenes.Instruction) error {
	r.scenes = append(r.scenes, scene)

	return nil
}

var _ = Describe("Restarting the server", func() {
	It("keeps what was played when the server stops without shutting down", func(ctx SpecContext) {
		db := util_test.CreateIntegrationDatabase(ctx)
		room := devices.NewRoom(scenestore.RoomID, "Living room")
		configs, _ := util_test.CreateConfigStore(ctx, room, &scenes.Config{
			ID:       "cave",
			Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer, Name: "Hero"}},
		})
		states, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		bus := appevents.NewEventBus()
		start := func(events *appevents.SceneEvents) *appscenes.SceneService {
			GinkgoHelper()
			service := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
				Configs:    configs,
				States:     states,
				Sessions:   util_test.Sessions(states),
				Events:     events,
				Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
				Dispatcher: appscenes.NewDispatcher(configs, nil),
			})
			Expect(service.AfterInitialize(ctx)).To(Succeed())

			return service
		}

		By("playing a campaign")
		before := start(bus.Scenes)
		saver := appscenes.NewAutosaver(before, 10*time.Millisecond)
		DeferCleanup(saver.BeforeShutdown)
		bus.Scenes.AfterLiveChange.Register(saver.SceneChanged)
		_, err = before.SwitchCampaign(ctx, "a")
		Expect(err).ToNot(HaveOccurred())
		_, err = before.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = before.MoveEntity(ctx, "hero", vectors.Vector2D{X: 2, Y: 5})
		Expect(err).ToNot(HaveOccurred())
		Eventually(func(g Gomega) {
			state, err := states.LoadSceneState(ctx, "a", "cave")
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(state.Entities["hero"].Position).To(Equal(&vectors.Vector2D{X: 2, Y: 5}))
		}).Should(Succeed())

		By("starting again without having shut down")
		after := start(&appevents.SceneEvents{})

		Expect(after.Snapshot(ctx).Scene.Entities).To(ConsistOf(HaveField("Position", Equal(&vectors.Vector2D{X: 2, Y: 5}))))
	})

	It("resumes the campaign's active scene with its state, and instructs the devices", func(ctx SpecContext) {
		db := util_test.CreateIntegrationDatabase(ctx)
		room := devices.NewRoom(scenestore.RoomID, "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())
		configs, _ := util_test.CreateConfigStore(ctx, room, &scenes.Config{
			ID:       "cave",
			Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer, Name: "Hero"}},
			Instructions: scenes.Instructions{
				Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBlank}},
			},
			Variants: []scenes.Variant{{ID: "dark"}},
		})
		// Each call is a server process of its own on the same database
		start := func() (*appscenes.SceneService, *instructionRecorder) {
			GinkgoHelper()
			states, err := scenestore.NewDBStateStore(db)
			Expect(err).ToNot(HaveOccurred())
			screen := &instructionRecorder{}
			service := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
				Configs:    configs,
				States:     states,
				Sessions:   util_test.Sessions(states),
				Events:     &appevents.SceneEvents{},
				Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
				Dispatcher: appscenes.NewDispatcher(configs, nil, screen),
			})
			Expect(service.AfterInitialize(ctx)).To(Succeed())

			return service, screen
		}

		By("playing a campaign and shutting down")
		before, _ := start()
		_, err := before.SwitchCampaign(ctx, "a")
		Expect(err).ToNot(HaveOccurred())
		_, err = before.Activate(ctx, "cave", "dark")
		Expect(err).ToNot(HaveOccurred())
		_, err = before.MoveEntity(ctx, "hero", vectors.Vector2D{X: 2, Y: 5})
		Expect(err).ToNot(HaveOccurred())
		Expect(before.BeforeShutdown(ctx)).To(Succeed())

		By("starting again")
		after, screen := start()

		ref := scenes.Ref{SceneID: "cave", VariantID: "dark"}
		Expect(after.CurrentCampaign()).To(Equal("a"))
		Expect(after.Active()).To(Equal(ref))
		Expect(after.Snapshot(ctx).Scene.Entities).To(ConsistOf(HaveField("Position", Equal(&vectors.Vector2D{X: 2, Y: 5}))))
		Expect(screen.scenes).To(Equal([]scenes.Ref{ref}))
	})
})
