package scenes_test

import (
	"context"
	"errors"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel/codes"
)

var errRoom = errors.New("database is locked")

// failingRoom is a room that can't be read while err is set.
type failingRoom struct {
	staticRoom

	err error
}

func (r *failingRoom) CurrentRoom(ctx context.Context) (*devices.Room, error) {
	if r.err != nil {
		return nil, r.err
	}

	return r.staticRoom.CurrentRoom(ctx)
}

var _ = Describe("A scene change that fails", func() {
	const other = "other"

	var (
		room      *failingRoom
		states    *stateStore
		screen    *recordingDriver
		live      *recordingBattleMaps
		listener  *recordingListener
		announced *recordingLive
		svc       *appscenes.SceneService
	)

	positionOf := func(ctx context.Context, id string) *vectors.Vector2D {
		GinkgoHelper()
		for _, e := range svc.Snapshot(ctx).Scene.Entities {
			if e.ID == id {
				return e.Position
			}
		}
		Fail("no entity " + id)

		return nil
	}

	// fails breaks one thing a change needs, repair makes everything work again
	fails := map[string]func(){
		"the room can't be read":              func() { room.err = errRoom },
		"the scene being left can't be saved": func() { states.sceneErrs = map[string]error{"cave": errStorage} },
		"the next scene can't be saved":       func() { states.sceneErrs = map[string]error{"road": errStorage} },
		"the session can't be saved":          func() { states.sessionErr = errStorage },
		"the current campaign can't be saved": func() { states.currentErr = errStorage },
	}
	repair := func() {
		room.err = nil
		states.sceneErrs, states.sessionErr, states.currentErr = nil, nil, nil
	}

	BeforeEach(func(ctx SpecContext) {
		r := devices.NewRoom("room", "Living room")
		r.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(r.Bind("table", "tv")).To(Succeed())
		table := func(asset string) scenes.Instructions {
			return scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: asset}}}
		}
		configs := configStore{
			"cave": {
				ID: "cave",
				Entities: []scenes.Entity{
					{ID: "hero", Kind: scenes.EntityPlayer},
					{ID: "scout", Kind: scenes.EntityPlayer},
					{ID: "troll", Kind: scenes.EntityEnemy, Hidden: true},
				},
				Instructions: table("cave-map"),
				Variants:     []scenes.Variant{{ID: "night", Instructions: table("cave-night-map")}},
			},
			"road": {ID: "road", Instructions: table("road-map")},
		}
		room = &failingRoom{staticRoom: staticRoom{r}}
		states = &stateStore{saved: map[string]scenes.State{}}
		screen = &recordingDriver{integration: devices.IntegrationScreen}
		live = &recordingBattleMaps{}
		bus := appevents.NewEventBus()
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   sessions(states),
			Events:     bus.Scenes,
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(room, []appscenes.BattleMapDriver{live}, screen),
		})

		play(ctx, svc, other)
		_, err := svc.Activate(ctx, "road", "")
		Expect(err).ToNot(HaveOccurred())
		play(ctx, svc, campaign)
		_, err = svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		// Not the first move, which sends the map
		Expect(allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 1, Y: 1}))).To(Succeed())
		_, err = svc.SetTouchLock(ctx, true)
		Expect(err).ToNot(HaveOccurred())

		listener = &recordingListener{}
		bus.Scenes.AfterSceneChange.Register(listener.SceneChanged)
		announced = &recordingLive{}
		bus.Scenes.AfterLiveChange.Register(announced.Changed)
		screen.applied, live.updates = nil, nil
		exporter.Reset()
	})

	// expectUntouched checks that the cave is played as before, and that the next change still knows what the
	// devices show.
	expectUntouched := func(ctx context.Context) {
		GinkgoHelper()
		Expect(svc.CurrentCampaign()).To(Equal(campaign))
		Expect(svc.Active()).To(Equal(scenes.Ref{SceneID: "cave"}))
		Expect(positionOf(ctx, "hero")).To(Equal(&vectors.Vector2D{X: 1, Y: 1}))
		Expect(svc.Snapshot(ctx).Scene.TouchLocked).To(BeTrue())
		Expect(states.current).To(Equal(campaign), "resumed after a restart")
		Expect(states.sessions[campaign].SceneID).To(Equal("cave"), "resumed after a restart")
		Expect(listener.transitions).To(BeEmpty())
		Expect(announced.all()).To(BeEmpty())

		repair()
		_, err := svc.SetMovementLock(ctx, true)
		Expect(err).ToNot(HaveOccurred())
		Expect(screen.applied).To(BeEmpty(), "the devices show the cave as it is")
		Expect(live.updates).To(BeEmpty())
	}

	DescribeTable("keeps the active scene when another can't be activated because",
		func(ctx SpecContext, reason string) {
			fails[reason]()
			captured, logs := util_test.CaptureLogs(ctx)

			change, err := svc.Activate(captured, "road", "")
			Expect(err).To(Or(MatchError(errRoom), MatchError(errStorage)))
			Expect(change).To(BeZero())
			Expect(logs.Lines()).ToNot(ContainElement(HaveKeyWithValue("msg", ContainSubstring("lifted the touch lock"))))
			Expect(spanNamed("scenes.Activate").Status.Code).To(Equal(codes.Error))
			expectUntouched(ctx)

			_, err = svc.Activate(ctx, "road", "")
			Expect(err).ToNot(HaveOccurred())
			Expect(screen.applied).To(HaveLen(1))
			Expect(listener.transitions).To(HaveLen(1))
			Expect(listener.transitions[0].From.SceneID).To(Equal("cave"))
		},
		Entry(nil, "the room can't be read"),
		Entry(nil, "the scene being left can't be saved"),
		Entry(nil, "the next scene can't be saved"),
		Entry(nil, "the session can't be saved"),
	)

	DescribeTable("keeps the campaign when another can't be played because",
		func(ctx SpecContext, reason string) {
			fails[reason]()

			change, err := svc.SwitchCampaign(ctx, other)
			Expect(err).To(Or(MatchError(errRoom), MatchError(errStorage)))
			Expect(change).To(BeZero())
			Expect(spanNamed("scenes.SwitchCampaign").Status.Code).To(Equal(codes.Error))
			expectUntouched(ctx)

			play(ctx, svc, other)
			Expect(svc.Active().SceneID).To(Equal("road"))
			Expect(screen.applied).To(HaveLen(1))
		},
		Entry(nil, "the room can't be read"),
		Entry(nil, "the scene being left can't be saved"),
		Entry(nil, "the current campaign can't be saved"),
	)

	DescribeTable("keeps what was played when the scene can't be reset because",
		func(ctx SpecContext, reason string) {
			fails[reason]()
			saves := states.saves

			_, err := svc.Reset(ctx, "cave")
			Expect(err).To(Or(MatchError(errRoom), MatchError(errStorage)))
			Expect(states.saves).To(Equal(saves), "the saved state isn't replaced either")
			Expect(spanNamed("scenes.Reset").Status.Code).To(Equal(codes.Error))
			expectUntouched(ctx)
		},
		Entry(nil, "the room can't be read"),
		Entry(nil, "the scene being left can't be saved"),
	)

	It("switches the variant when tried again, as if it was the first time", func(ctx SpecContext) {
		room.err = errRoom
		_, err := svc.SetVariant(ctx, "night")
		Expect(err).To(MatchError(errRoom))
		Expect(spanNamed("scenes.SetVariant").Status.Code).To(Equal(codes.Error))
		expectUntouched(ctx)

		_, err = svc.SetVariant(ctx, "night")
		Expect(err).ToNot(HaveOccurred())
		Expect(screen.applied).To(HaveLen(1))
		Expect(listener.transitions).To(HaveLen(1))
		Expect(listener.transitions[0].To.VariantID).To(Equal("night"))
	})

	It("doesn't hide an entity", func(ctx SpecContext) {
		room.err = errRoom
		_, err := svc.SetEntityHidden(ctx, "hero", true)
		Expect(err).To(MatchError(errRoom))

		expectUntouched(ctx)
		Expect(svc.Snapshot(ctx).Scene.Entities).To(ContainElement(And(HaveField("ID", "hero"), HaveField("Hidden", false))))
	})

	DescribeTable("changes nothing on the battle map",
		func(ctx SpecContext, span string, change func(context.Context) error) {
			room.err = errRoom
			err := change(ctx)
			Expect(err).To(MatchError(errRoom))
			Expect(spanNamed(span).Status.Code).To(Equal(codes.Error))
			expectUntouched(ctx)
			Expect(positionOf(ctx, "scout")).To(BeNil())

			// The map as it is sent next has none of it
			_, err = svc.SetTouchLock(ctx, false)
			Expect(err).ToNot(HaveOccurred())
			Expect(screen.applied).To(HaveLen(1))
			ins, ok := screen.applied[0].instruction.(scenes.ScreenInstruction)
			Expect(ok).To(BeTrue())
			Expect(ins.Positions).To(Equal(map[string]vectors.Vector2D{"hero": {X: 1, Y: 1}}))
			Expect(ins.Camera).To(BeNil())
			Expect(ins.Fog == nil || !ins.Fog.Enabled).To(BeTrue())
		},
		Entry("token", "scenes.MoveEntity", func(ctx context.Context) error {
			return allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 7, Y: 7}))
		}),
		Entry("token that wasn't moved before", "scenes.MoveEntity", func(ctx context.Context) error {
			return allErrors(svc.MoveEntity(ctx, "scout", vectors.Vector2D{X: 7, Y: 7}))
		}),
		Entry("camera", "scenes.SetCamera", func(ctx context.Context) error {
			return allErrors(svc.SetCamera(ctx, "tv", scenes.Camera{Zoom: 2}))
		}),
		Entry("fog", "scenes.SetFogEnabled", func(ctx context.Context) error {
			return allErrors(svc.SetFogEnabled(ctx, "tv", true))
		}),
	)

	Describe("because the room can't be read, doesn't keep the GM from what no device has to know:", func() {
		BeforeEach(func() { room.err = errRoom })

		It("deleting the campaign being played", func(ctx SpecContext) {
			svc.CampaignDeleted(ctx, campaign)

			Expect(svc.CurrentCampaign()).To(BeEmpty())
			Expect(states.current).To(BeEmpty())
			Expect(svc.Active()).To(BeZero())
		})

		It("switching to a campaign without a scene", func(ctx SpecContext) {
			play(ctx, svc, "new")

			Expect(svc.CurrentCampaign()).To(Equal("new"))
			Expect(svc.Active()).To(BeZero())
		})

		It("resetting a scene that isn't active", func(ctx SpecContext) {
			saves := states.saves
			_, err := svc.Reset(ctx, "road")

			Expect(err).ToNot(HaveOccurred())
			Expect(states.saves).To(Equal(saves + 1))
		})

		It("moving a hidden entity", func(ctx SpecContext) {
			Expect(allErrors(svc.MoveEntity(ctx, "troll", vectors.Vector2D{X: 4, Y: 2}))).To(Succeed())
			Expect(positionOf(ctx, "troll")).To(Equal(&vectors.Vector2D{X: 4, Y: 2}))
		})
	})
})
