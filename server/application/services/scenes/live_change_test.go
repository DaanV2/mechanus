package scenes_test

import (
	"context"
	"sync"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// recordingLive keeps the live changes it was told about.
type recordingLive struct {
	lock    sync.Mutex
	changes []appevents.LiveChange
	ended   bool // Whether a change came with a context that had ended
}

func (r *recordingLive) Changed(ctx context.Context, change appevents.LiveChange) {
	r.lock.Lock()
	defer r.lock.Unlock()

	r.changes = append(r.changes, change)
	r.ended = r.ended || ctx.Err() != nil
}

func (r *recordingLive) all() []appevents.LiveChange {
	r.lock.Lock()
	defer r.lock.Unlock()

	return append([]appevents.LiveChange{}, r.changes...)
}

var _ = Describe("SceneEvents.AfterLiveChange", func() {
	lightsOut := scenes.LightAdjustment{Target: "ambient", Brightness: new(0.05)}

	var (
		svc      *appscenes.SceneService
		data     *campaignData
		screen   *flakyDriver
		recorder *recordingLive
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		for id, target := range map[string]string{"tv": "table", "wall-tv": "wall"} {
			room.AddDevice(&devices.Device{ID: id, Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
			Expect(room.Bind(target, id)).To(Succeed())
		}
		configs := configStore{
			"cave": {
				ID: "cave",
				Entities: []scenes.Entity{
					{ID: "hero", Kind: scenes.EntityPlayer, CharacterToken: "robin"},
					{ID: "scout", Kind: scenes.EntityPlayer},
					{ID: "troll", Kind: scenes.EntityEnemy, Hidden: true},
				},
				Instructions: scenes.Instructions{
					Screens: map[string]scenes.ScreenInstruction{
						"table": {View: scenes.ViewBattleMap, Asset: "cave-map"},
						"wall":  {View: scenes.ViewInfoBoard},
					},
					Lights: map[string]scenes.LightInstruction{"ambient": {On: true}},
				},
				Variants: []scenes.Variant{{ID: "night"}},
			},
			"road": {ID: "road"},
		}
		data = &campaignData{entries: []scenes.JournalEntry{{ID: "map", Title: "Map"}}, ruler: scenes.NewRuler("", 5)}
		screen = &flakyDriver{integration: devices.IntegrationScreen, blocked: map[string]chan struct{}{}}
		bus := appevents.NewEventBus()
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     &stateStore{saved: map[string]scenes.State{}},
			Sessions:   sessions(&stateStore{}),
			Events:     bus.Scenes,
			Composer:   appscenes.NewComposer(data, data, data, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, []appscenes.BattleMapDriver{&recordingBattleMaps{}}, screen),
		})
		play(ctx, svc, campaign)
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 1, Y: 1}))).To(Succeed())
		_, err = svc.ApplyAdjustment(ctx, lightsOut)
		Expect(err).ToNot(HaveOccurred())

		recorder = &recordingLive{}
		bus.Scenes.AfterLiveChange.Register(recorder.Changed)
	})

	played := func(change func(context.Context) (appscenes.Change, error)) func(context.Context) error {
		return func(ctx context.Context) error { return allErrors(change(ctx)) }
	}

	DescribeTable("tells once about a change of the scene",
		func(ctx SpecContext, expected appevents.LiveChange, change func(context.Context) error) {
			Expect(change(ctx)).To(Succeed())

			Expect(recorder.all()).To(Equal([]appevents.LiveChange{expected}))
		},
		Entry("another scene", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.Activate(ctx, "road", "")
		})),
		Entry("another variant", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SetVariant(ctx, "night")
		})),
		Entry("a reset", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.Reset(ctx, "cave")
		})),
		Entry("overrides", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.Adjust(ctx, scenes.Instructions{})
		})),
		Entry("an adjustment", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.ApplyAdjustment(ctx, lightsOut)
		})),
		Entry("a cleared adjustment", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.ClearAdjustment(ctx, devices.KindLight, lightsOut.Target)
		})),
		Entry("a hidden entity", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SetEntityHidden(ctx, "hero", true)
		})),
		Entry("a character", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SetEntityCharacter(ctx, "scout", "robin", "alice")
		})),
		Entry("controllers", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SetEntityControllers(ctx, "hero", []string{"alice"})
		})),
		Entry("the touch lock", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SetTouchLock(ctx, true)
		})),
		Entry("the movement lock", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SetMovementLock(ctx, true)
		})),
		Entry("a spawned entity", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SpawnEntity(ctx, &scenes.Entity{ID: "goblin", Kind: scenes.EntityEnemy}, nil)
		})),
		Entry("a placed character", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.PlaceCharacter(ctx, "marian", "alice", "Marian", vectors.Vector2D{X: 1})
		})),
		Entry("a removed entity", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.RemoveEntity(ctx, "troll")
		})),
		Entry("a layer group", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SetLayerGroup(ctx, "roofs", false)
		})),
		Entry("a handout", appevents.LiveChange{CampaignID: campaign}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.ShowHandout(ctx, "map")
		})),
		Entry("a campaign without a scene", appevents.LiveChange{CampaignID: "new"}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SwitchCampaign(ctx, "new")
		})),
		Entry("the campaign deleted", appevents.LiveChange{}, func(ctx context.Context) error {
			svc.CampaignDeleted(ctx, campaign)

			return nil
		}),
		Entry("a journal the info boards show differently", appevents.LiveChange{CampaignID: campaign}, func(ctx context.Context) error {
			data.entries = append(data.entries, scenes.JournalEntry{ID: "letter", Title: "Letter"})
			svc.Refresh(ctx, campaign)

			return nil
		}),
		Entry("a character's new token", appevents.LiveChange{CampaignID: campaign}, func(ctx context.Context) error {
			data.looks = []scenes.Look{{Name: "normal", Asset: "robin.png"}}
			svc.CharacterTokenChanged(ctx, "robin")

			return nil
		}),
		// Only the battle map
		Entry("a token", appevents.LiveChange{CampaignID: campaign, BattleMapOnly: true}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 2})
		})),
		Entry("a token that wasn't moved before", appevents.LiveChange{CampaignID: campaign, BattleMapOnly: true}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.MoveEntityOn(ctx, "tv", "scout", vectors.Vector2D{X: 2})
		})),
		Entry("a hidden token, which no screen shows", appevents.LiveChange{CampaignID: campaign, BattleMapOnly: true}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.MoveEntity(ctx, "troll", vectors.Vector2D{X: 2})
		})),
		Entry("a camera", appevents.LiveChange{CampaignID: campaign, BattleMapOnly: true}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SetCamera(ctx, "tv", scenes.Camera{Zoom: 2})
		})),
		Entry("fog", appevents.LiveChange{CampaignID: campaign, BattleMapOnly: true}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.SetFogEnabled(ctx, "tv", true)
		})),
		Entry("a shape in the fog", appevents.LiveChange{CampaignID: campaign, BattleMapOnly: true}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.AddFogShape(ctx, "tv", scenes.FogShape{Reveal: true, Points: []vectors.Vector2D{{}, {X: 1}, {Y: 1}}})
		})),
		Entry("fog reset", appevents.LiveChange{CampaignID: campaign, BattleMapOnly: true}, played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.ResetFog(ctx, "tv")
		})),
	)

	DescribeTable("says nothing when the scene stays the same",
		func(ctx SpecContext, call func(context.Context) error) {
			_ = call(ctx) // Some are refused

			Expect(recorder.all()).To(BeEmpty())
		},
		Entry("an unknown variant", played(func(ctx context.Context) (appscenes.Change, error) { return svc.SetVariant(ctx, "gone") })),
		Entry("an unknown scene", played(func(ctx context.Context) (appscenes.Change, error) { return svc.Activate(ctx, "gone", "") })),
		Entry("an unknown entity", played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.MoveEntity(ctx, "ghost", vectors.Vector2D{X: 1})
		})),
		Entry("a hidden token moved off the world", played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.MoveEntity(ctx, "troll", vectors.Vector2D{X: scenes.MaxCoordinate * 2})
		})),
		Entry("a token of someone else", played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.MoveControlledEntity(ctx, "tv", "alice", "hero", vectors.Vector2D{X: 1})
		})),
		Entry("a ping", played(func(ctx context.Context) (appscenes.Change, error) { return svc.Ping(ctx, "tv", scenes.Ping{}) })),
		Entry("a ruler", played(func(ctx context.Context) (appscenes.Change, error) {
			return svc.Measure(ctx, "tv", scenes.Measurement{ID: "alice"})
		})),
		Entry("the campaign already being played", played(func(ctx context.Context) (appscenes.Change, error) { return svc.SwitchCampaign(ctx, campaign) })),
		Entry("a reset of another scene", played(func(ctx context.Context) (appscenes.Change, error) { return svc.Reset(ctx, "road") })),
		Entry("another campaign deleted", func(ctx context.Context) error {
			svc.CampaignDeleted(ctx, "other")

			return nil
		}),
		Entry("a refresh without a difference", func(ctx context.Context) error {
			svc.Refresh(ctx, campaign)

			return nil
		}),
		Entry("the server shutting down", func(ctx context.Context) error { return svc.BeforeShutdown(ctx) }),
	)

	It("tells before a slow device is done", func(ctx SpecContext) {
		release := make(chan struct{})
		screen.lock.Lock()
		screen.blocked["wall-tv"] = release
		screen.lock.Unlock()

		done := make(chan error, 1)
		go func() { done <- allErrors(svc.ShowHandout(ctx, "map")) }()
		Eventually(recorder.all).Should(HaveLen(1))
		Consistently(done, "50ms").ShouldNot(Receive())

		close(release)
		Eventually(done).Should(Receive(BeNil()))
		Expect(recorder.all()).To(HaveLen(1))
	}, NodeTimeout(5*time.Second))

	It("gives a context that doesn't end with the request", func(ctx SpecContext) {
		request, cancel := context.WithCancel(ctx)
		cancel()

		Expect(allErrors(svc.MoveEntity(request, "hero", vectors.Vector2D{X: 3}))).To(Succeed())

		Expect(recorder.all()).To(HaveLen(1))
		Expect(recorder.ended).To(BeFalse())
	})
})
