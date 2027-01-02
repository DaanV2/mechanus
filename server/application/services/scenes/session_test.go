package scenes_test

import (
	"context"
	"errors"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var errStorage = errors.New("disk full")

var _ = Describe("SceneService campaigns", func() {
	var (
		configs configStore
		states  *stateStore
		room    *devices.Room
		screen  *recordingDriver
		svc     *appscenes.SceneService
	)

	position := func(ctx context.Context) *vectors.Vector2D {
		GinkgoHelper()
		entities := svc.Snapshot(ctx).Scene.Entities
		Expect(entities).To(HaveLen(1))

		return entities[0].Position
	}

	BeforeEach(func() {
		tavern := &scenes.Config{
			ID:       "tavern",
			Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer, Name: "Hero"}},
			Instructions: scenes.Instructions{
				Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBlank}},
			},
		}
		road := &scenes.Config{ID: "road"}
		configs = configStore{"tavern": tavern, "road": road}
		states = &stateStore{saved: map[string]scenes.State{}}
		room = devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())
		screen = &recordingDriver{integration: devices.IntegrationScreen}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   sessions(states),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, nil, screen),
		})
	})

	It("refuses to activate or reset a scene without a campaign", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).To(MatchError(appscenes.ErrNoCampaign))
		_, err = svc.Reset(ctx, "tavern")
		Expect(err).To(MatchError(appscenes.ErrNoCampaign))
		Expect(states.saved).To(BeEmpty())
	})

	It("keeps the state of a scene apart per campaign, and resumes each campaign where it was", func(ctx SpecContext) {
		play(ctx, svc, "a")
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 3, Y: 1}))).To(Succeed())

		change, err := svc.SwitchCampaign(ctx, "b")
		Expect(err).ToNot(HaveOccurred())
		Expect(change.Transition).To(BeNil(), "campaign b has no scene yet")
		Expect(change.SceneChanged).To(BeTrue(), "the scene of campaign a was left")
		Expect(svc.Active()).To(Equal(scenes.Ref{}))

		_, err = svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(position(ctx)).To(BeNil(), "the move of campaign a is not in campaign b")

		screen.applied = nil
		change, err = svc.SwitchCampaign(ctx, "a")
		Expect(err).ToNot(HaveOccurred())
		Expect(change.Transition).ToNot(BeNil())
		Expect(position(ctx)).To(Equal(&vectors.Vector2D{X: 3, Y: 1}))
		Expect(screen.applied).ToNot(BeEmpty(), "the devices are instructed again, although the scene is the same")
	})

	It("lifts the touch lock when the scene or the campaign is switched, not on a restart", func(ctx SpecContext) {
		play(ctx, svc, "a")
		lock := func() {
			GinkgoHelper()
			_, err := svc.Activate(ctx, "tavern", "")
			Expect(err).ToNot(HaveOccurred())
			_, err = svc.SetTouchLock(ctx, true)
			Expect(err).ToNot(HaveOccurred())
		}

		lock()
		_, err := svc.Activate(ctx, "road", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(svc.Snapshot(ctx).Scene.TouchLocked).To(BeFalse(), "coming back to the scene")

		lock()
		play(ctx, svc, "b")
		play(ctx, svc, "a")
		Expect(svc.Snapshot(ctx).Scene.TouchLocked).To(BeFalse(), "coming back to the campaign")

		lock()
		Expect(svc.Exit(ctx)).To(Succeed())
		_, err = svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(svc.Snapshot(ctx).Scene.TouchLocked).To(BeTrue(), "the server shutting down is no switch")
	})

	It("keeps the live state when switching to the campaign already being played", func(ctx SpecContext) {
		play(ctx, svc, "a")
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 3, Y: 1}))).To(Succeed())

		play(ctx, svc, "a")

		Expect(position(ctx)).To(Equal(&vectors.Vector2D{X: 3, Y: 1}))
	})

	It("stays in the current campaign when its state can't be saved", func(ctx SpecContext) {
		play(ctx, svc, "a")
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		states.err = errStorage

		_, err = svc.SwitchCampaign(ctx, "b")

		Expect(err).To(MatchError(errStorage))
		Expect(svc.CurrentCampaign()).To(Equal("a"))
		Expect(svc.Active().SceneID).To(Equal("tavern"))
	})

	It("switches to a campaign whose scene is no longer configured, without a scene", func(ctx SpecContext) {
		play(ctx, svc, "a")
		_, err := svc.Activate(ctx, "road", "")
		Expect(err).ToNot(HaveOccurred())
		play(ctx, svc, "b")
		delete(configs, "road")

		play(ctx, svc, "a")

		Expect(svc.CurrentCampaign()).To(Equal("a"))
		Expect(svc.Active()).To(Equal(scenes.Ref{}))
		Expect(states.sessions["a"].SceneID).To(Equal("road"), "kept for when the scene is back")
	})

	It("switches to a campaign whose scene no longer loads, without a scene", func(ctx SpecContext) {
		play(ctx, svc, "a")
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		play(ctx, svc, "b")
		configs["tavern"].DefaultVariant = "gone"

		play(ctx, svc, "a")

		Expect(svc.CurrentCampaign()).To(Equal("a"))
		Expect(svc.Active()).To(Equal(scenes.Ref{}))
	})

	It("stops playing a deleted campaign, not another one", func(ctx SpecContext) {
		play(ctx, svc, "a")
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())

		svc.CampaignDeleted(ctx, "b")
		Expect(svc.CurrentCampaign()).To(Equal("a"))

		svc.CampaignDeleted(ctx, "a")
		Expect(svc.CurrentCampaign()).To(BeEmpty())
		Expect(states.current).To(BeEmpty())
		Expect(svc.Active()).To(Equal(scenes.Ref{}))
	})

	It("restores nothing when no campaign was played", func(ctx SpecContext) {
		Expect(svc.AfterInitialize(ctx)).To(Succeed())

		Expect(svc.CurrentCampaign()).To(BeEmpty())
		Expect(screen.applied).To(BeEmpty())
	})
})
