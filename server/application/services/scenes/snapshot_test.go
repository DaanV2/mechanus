package scenes_test

import (
	"errors"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// mapFiles are battle map files, by reference.
type mapFiles struct {
	maps    map[string]*scenes.BattleMap
	reading func() // Called while a file is read, when set
}

func (f *mapFiles) LoadBattleMap(_, ref string) (*scenes.BattleMap, error) {
	if f.reading != nil {
		f.reading()
	}
	if m, ok := f.maps[ref]; ok {
		return m, nil
	}

	return nil, errors.New("no such map")
}

var _ = Describe("SceneService.Snapshot", func() {
	var (
		screen *recordingDriver
		files  *mapFiles
		svc    *appscenes.SceneService
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())

		configs := configStore{"vault": {
			ID:       "vault",
			Entities: []scenes.Entity{{ID: "guard", Kind: scenes.EntityNPC}},
			Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{
				"table": {View: scenes.ViewBattleMap, Asset: "maps/vault.map.json"},
			}},
		}}
		configs["road"] = &scenes.Config{ID: "road", Entities: []scenes.Entity{{ID: "wolf", Kind: scenes.EntityEnemy}}}
		files = &mapFiles{maps: map[string]*scenes.BattleMap{"maps/vault.map.json": {Layers: []scenes.MapLayer{
			{ID: "roof", Group: "roofs", Hidden: true}, {ID: "trap", Group: "secret"},
		}}}}
		screen = &recordingDriver{integration: devices.IntegrationScreen}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     &stateStore{saved: map[string]scenes.State{}},
			Sessions:   sessions(&stateStore{}),
			Events:     &appevents.SceneEvents{},
			Maps:       files,
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, []appscenes.BattleMapDriver{&recordingBattleMaps{}}, screen),
		})
		play(ctx, svc, campaign)

		_, err := svc.Activate(ctx, "vault", "")
		Expect(err).ToNot(HaveOccurred())
	})

	It("lists the groups the way the map starts them", func(ctx SpecContext) {
		Expect(svc.Snapshot(ctx).Scene.LayerGroups).To(Equal([]appscenes.ActiveLayerGroup{
			{Name: "roofs", Visible: false}, {Name: "secret", Visible: true},
		}))
	})

	It("shows a group the GM chose, instructing the screen with the choice", func(ctx SpecContext) {
		screen.applied = nil
		_, err := svc.SetLayerGroup(ctx, "roofs", true)
		Expect(err).ToNot(HaveOccurred())

		Expect(svc.Snapshot(ctx).Scene.LayerGroups).To(ContainElement(appscenes.ActiveLayerGroup{Name: "roofs", Visible: true}))
		Expect(screen.applied).To(HaveLen(1))
		Expect(screen.applied[0].instruction.(scenes.ScreenInstruction).LayerGroups).To(Equal(map[string]bool{"roofs": true}))

		_, err = svc.SetLayerGroup(ctx, "secret", false)
		Expect(err).ToNot(HaveOccurred())
		Expect(svc.Snapshot(ctx).Scene.LayerGroups).To(ContainElement(appscenes.ActiveLayerGroup{Name: "secret", Visible: false}))
	})

	It("lists none, with a warning, when the map file can't be read", func(specCtx SpecContext) {
		ctx, logs := util_test.CaptureLogs(specCtx)
		files.maps = nil

		Expect(svc.Snapshot(ctx).Scene.LayerGroups).To(BeNil())
		Expect(logs.Lines()).To(ConsistOf(And(
			HaveKeyWithValue("level", "warn"), HaveKeyWithValue("sceneId", "vault"), HaveKeyWithValue("asset", "maps/vault.map.json"),
		)))
	})

	It("is of one moment, and lets the scene be switched while the map file is read", func(ctx SpecContext) {
		_, err := svc.SetLayerGroup(ctx, "roofs", true)
		Expect(err).ToNot(HaveOccurred())
		files.reading = func() {
			files.reading = nil
			play(ctx, svc, "other")
			_, err := svc.Activate(ctx, "road", "")
			Expect(err).ToNot(HaveOccurred())
		}

		before, after := svc.Snapshot(ctx), svc.Snapshot(ctx)

		Expect(before.CampaignID).To(Equal(campaign))
		Expect(before.Scene.Ref.SceneID).To(Equal("vault"))
		Expect(before.Scene.Config.ID).To(Equal("vault"))
		Expect(before.Scene.Entities).To(ConsistOf(HaveField("ID", "guard")))
		Expect(before.Scene.LayerGroups).To(Equal([]appscenes.ActiveLayerGroup{
			{Name: "roofs", Visible: true}, {Name: "secret", Visible: true},
		}))
		Expect(after.CampaignID).To(Equal("other"))
		Expect(after.Scene.Ref.SceneID).To(Equal("road"))
		Expect(after.Scene.Entities).To(ConsistOf(HaveField("ID", "wolf")))
		Expect(after.Scene.LayerGroups).To(BeNil())
	}, NodeTimeout(5*time.Second))

	It("never mixes two scenes while they are switched", func(ctx SpecContext) {
		entity := map[string]string{"vault": "guard", "road": "wolf"}
		switched := make(chan error, 1)
		go func() {
			var err error
			for i := range 200 {
				_, failed := svc.Activate(ctx, []string{"road", "vault"}[i%2], "")
				err = errors.Join(err, failed)
			}
			switched <- err
		}()

		for {
			select {
			case err := <-switched:
				Expect(err).ToNot(HaveOccurred())

				return
			default:
				scene := svc.Snapshot(ctx).Scene
				Expect(scene.Config.ID).To(Equal(scene.Ref.SceneID))
				Expect(scene.Entities).To(ConsistOf(HaveField("ID", entity[scene.Ref.SceneID])))
				Expect(scene.LayerGroups != nil).To(Equal(scene.Ref.SceneID == "vault"))
			}
		}
	}, NodeTimeout(5*time.Second))

	It("refuses an invalid name and with no scene active", func(ctx SpecContext) {
		_, err := svc.SetLayerGroup(ctx, "a/b", true)
		Expect(err).To(MatchError(scenes.ErrInvalidLayerGroup))

		Expect(svc.Exit(ctx)).To(Succeed())
		_, err = svc.SetLayerGroup(ctx, "roofs", true)
		Expect(err).To(MatchError(appscenes.ErrNoActiveScene))
	})
})
