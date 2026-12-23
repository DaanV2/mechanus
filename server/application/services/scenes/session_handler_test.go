package scenes_test

import (
	"context"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SessionHandler events", func() {
	var (
		states   *stateStore
		screen   *flakyDriver
		svc      *appscenes.SceneService
		bus      *appevents.EventBus
		handler  *appscenes.SessionHandler
		switches []appevents.IDSwitch
		deleted  []string
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())
		configs := configStore{"tavern": {
			ID:           "tavern",
			Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBlank}}},
		}}
		states = &stateStore{saved: map[string]scenes.State{}}
		screen = &flakyDriver{integration: devices.IntegrationScreen, blocked: map[string]chan struct{}{}}
		svc = appscenes.NewSceneService(configs, states, nil, appscenes.NewComposer(nil, nil, nil),
			appscenes.NewDispatcher(staticRoom{room}, nil, screen))
		play(ctx, svc, "a")
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())

		bus = appevents.NewEventBus()
		handler = appscenes.NewSessionHandler(svc, bus.Sessions)
		switches, deleted = nil, nil
		bus.Sessions.AfterSwitch.Register(func(_ context.Context, e appevents.IDSwitch) { switches = append(switches, e) })
		bus.Sessions.AfterDelete.Register(func(_ context.Context, id string) { deleted = append(deleted, id) })
	})

	It("tells which campaign was switched to, and from which", func(ctx SpecContext) {
		_, err := handler.SwitchCampaign(ctx, "b")
		Expect(err).ToNot(HaveOccurred())
		_, err = handler.SwitchCampaign(ctx, "a")
		Expect(err).ToNot(HaveOccurred())

		Expect(switches).To(Equal([]appevents.IDSwitch{{OldID: "a", NewID: "b"}, {OldID: "b", NewID: "a"}}))
		Expect(deleted).To(BeEmpty())
	})

	It("tells nothing when the campaign is being played already", func(ctx SpecContext) {
		_, err := handler.SwitchCampaign(ctx, "a")

		Expect(err).ToNot(HaveOccurred())
		Expect(switches).To(BeEmpty())
	})

	It("tells nothing when the switch fails", func(ctx SpecContext) {
		states.err = errStorage

		_, err := handler.SwitchCampaign(ctx, "b")

		Expect(err).To(MatchError(errStorage))
		Expect(switches).To(BeEmpty())
	})

	It("tells nothing when the server resumes the campaign", func(ctx SpecContext) {
		Expect(svc.AfterInitialize(ctx)).To(Succeed())

		Expect(handler.CurrentCampaign()).To(Equal("a"))
		Expect(switches).To(BeEmpty())
	})

	It("tells that no campaign is played anymore when the one being played is deleted", func(ctx SpecContext) {
		handler.CampaignDeleted(ctx, "a")

		Expect(switches).To(Equal([]appevents.IDSwitch{{OldID: "a"}}))
		Expect(deleted).To(Equal([]string{"a"}))
	})

	It("tells only of the deletion when another campaign is deleted", func(ctx SpecContext) {
		handler.CampaignDeleted(ctx, "b")

		Expect(switches).To(BeEmpty())
		Expect(deleted).To(Equal([]string{"b"}))
	})

	It("tells of the deletion, not of a switch, when the campaign can't be left", func(ctx SpecContext) {
		states.err = errStorage

		handler.CampaignDeleted(ctx, "a")

		Expect(switches).To(BeEmpty())
		Expect(deleted).To(Equal([]string{"a"}))
	})

	It("has made the switch when it tells, and lets whoever listens read it", func(ctx SpecContext) {
		var current string
		bus.Sessions.AfterSwitch.Register(func(context.Context, appevents.IDSwitch) { current = handler.CurrentCampaign() })

		_, err := handler.SwitchCampaign(ctx, "b")

		Expect(err).ToNot(HaveOccurred())
		Expect(current).To(Equal("b"))
	}, SpecTimeout(5*time.Second))

	It("doesn't wait for the devices before it tells", func(ctx SpecContext) {
		play(ctx, svc, "b")
		block := make(chan struct{})
		screen.blocked["tv"] = block
		told, done := make(chan appevents.IDSwitch, 1), make(chan error, 1)
		bus.Sessions.AfterSwitch.Register(func(_ context.Context, e appevents.IDSwitch) { told <- e })

		go func() {
			_, err := handler.SwitchCampaign(ctx, "a")
			done <- err
		}()

		Eventually(ctx, told).Should(Receive(Equal(appevents.IDSwitch{OldID: "b", NewID: "a"})))
		Consistently(done, 50*time.Millisecond).ShouldNot(Receive())
		close(block)
		Eventually(ctx, done).Should(Receive(Succeed()))
	}, SpecTimeout(5*time.Second))

	It("tells nobody once the bus is cleaned up", func(ctx SpecContext) {
		Expect(bus.ShutdownCleanup(ctx)).To(Succeed())

		handler.CampaignDeleted(ctx, "a")

		Expect(switches).To(BeEmpty())
		Expect(deleted).To(BeEmpty())
	})
})
