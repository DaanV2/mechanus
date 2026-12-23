package scenes_test

import (
	"context"
	"errors"
	"slices"
	"sync"

	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type liveUpdate struct {
	device   string
	entity   string
	position vectors.Vector2D
	camera   *scenes.Camera
	fog      *scenes.Fog
}

type recordingBattleMaps struct {
	lock    sync.Mutex
	updates []liveUpdate
	err     error
}

func (d *recordingBattleMaps) Integration() string { return devices.IntegrationScreen }

func (d *recordingBattleMaps) MoveEntity(_ context.Context, _ scenes.Ref, device *devices.Device, entityID string, position vectors.Vector2D) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	d.updates = append(d.updates, liveUpdate{device: device.ID, entity: entityID, position: position})

	return d.err
}

func (d *recordingBattleMaps) SetCamera(_ context.Context, _ scenes.Ref, device *devices.Device, camera scenes.Camera) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	d.updates = append(d.updates, liveUpdate{device: device.ID, camera: &camera})

	return d.err
}

func (d *recordingBattleMaps) Ping(_ context.Context, device *devices.Device, ping scenes.Ping) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	d.updates = append(d.updates, liveUpdate{device: device.ID, position: ping.Position})

	return d.err
}

func (d *recordingBattleMaps) Measure(_ context.Context, device *devices.Device, m scenes.Measurement) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	d.updates = append(d.updates, liveUpdate{device: device.ID, position: m.End})

	return d.err
}

func (d *recordingBattleMaps) SetFog(_ context.Context, _ scenes.Ref, device *devices.Device, fog scenes.Fog) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	d.updates = append(d.updates, liveUpdate{device: device.ID, fog: &fog})

	return d.err
}

var _ = Describe("SceneService during play", func() {
	var (
		states *stateStore
		screen *recordingDriver
		live   *recordingBattleMaps
		svc    *appscenes.SceneService
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		for _, id := range []string{"tv", "tablet", "wall-tv"} {
			room.AddDevice(&devices.Device{ID: id, Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		}
		Expect(room.Bind("table", "tv")).To(Succeed())
		Expect(room.Bind("table", "tablet")).To(Succeed())
		Expect(room.Bind("wall", "wall-tv")).To(Succeed())

		configs := configStore{
			"cave": {
				ID: "cave",
				Entities: []scenes.Entity{
					{ID: "troll", Kind: scenes.EntityEnemy, Hidden: true},
					{ID: "hero", Kind: scenes.EntityPlayer},
				},
				Instructions: scenes.Instructions{
					Screens: map[string]scenes.ScreenInstruction{
						"table": {View: scenes.ViewBattleMap, Asset: "cave-map"},
						"wall":  {View: scenes.ViewScenery, Asset: "cave.png"},
					},
				},
			},
			"road": {ID: "road"},
		}

		states = &stateStore{saved: map[string]scenes.State{}}
		screen = &recordingDriver{integration: devices.IntegrationScreen}
		live = &recordingBattleMaps{}
		svc = appscenes.NewSceneService(configs, states, appscenes.NewComposer(nil, nil, nil),
			appscenes.NewDispatcher(staticRoom{room}, []appscenes.BattleMapDriver{live}, screen))
		play(ctx, svc, campaign)

		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		screen.applied = nil
	})

	// lastInstruction returns the newest instruction a device got. Devices are instructed concurrently,
	// so only the order of the instructions of a single device is fixed.
	lastInstruction := func(device string) scenes.ScreenInstruction {
		GinkgoHelper()
		for _, a := range slices.Backward(screen.applied) {
			if a.device != device {
				continue
			}
			ins, ok := a.instruction.(scenes.ScreenInstruction)
			Expect(ok).To(BeTrue())

			return ins
		}
		Fail("no instruction for device " + device)

		return scenes.ScreenInstruction{}
	}

	battleMapEntities := func() []string {
		GinkgoHelper()
		ins := lastInstruction("tv")

		ids := make([]string, 0, len(ins.Entities))
		for _, e := range ins.Entities {
			ids = append(ids, e.ID)
		}

		return ids
	}

	Describe("GM controls", func() {
		It("reveals and hides entities, re-instructing only the battle map screens", func(ctx SpecContext) {
			_, err := svc.SetEntityHidden(ctx, "troll", false)
			Expect(err).ToNot(HaveOccurred())
			Expect(screen.applied).To(HaveLen(2), "tv and tablet, not the wall")
			Expect(battleMapEntities()).To(ConsistOf("troll", "hero"))

			_, err = svc.SetEntityHidden(ctx, "troll", true)
			Expect(err).ToNot(HaveOccurred())
			Expect(battleMapEntities()).To(ConsistOf("hero"), "hidden entities are not sent to screens")
		})

		It("spawns entities, at a position when given", func(ctx SpecContext) {
			_, err := svc.SpawnEntity(ctx, &scenes.Entity{ID: "wolf", Kind: scenes.EntityEnemy, Name: "Wolf"}, &vectors.Vector2D{X: 2, Y: 3})
			Expect(err).ToNot(HaveOccurred())
			Expect(battleMapEntities()).To(ConsistOf("hero", "wolf"))

			Expect(lastInstruction("tv").Positions).To(HaveKeyWithValue("wolf", vectors.Vector2D{X: 2, Y: 3}))
			Expect(svc.ActiveEntities()).To(ContainElement(appscenes.ActiveEntity{
				ID: "wolf", Kind: scenes.EntityEnemy, Name: "Wolf",
				Position: &vectors.Vector2D{X: 2, Y: 3},
			}))
		})

		It("spawns nothing when the entity or its position is invalid", func(ctx SpecContext) {
			_, err := svc.SpawnEntity(ctx, &scenes.Entity{ID: "wolf", Kind: scenes.EntityEnemy}, &vectors.Vector2D{X: scenes.MaxCoordinate * 2})
			Expect(err).To(MatchError(scenes.ErrInvalidPosition))
			_, err = svc.SpawnEntity(ctx, &scenes.Entity{ID: "hero", Kind: scenes.EntityPlayer}, nil)
			Expect(err).To(MatchError(scenes.ErrEntityExists))
			_, err = svc.SpawnEntity(ctx, &scenes.Entity{ID: "imp"}, nil)
			Expect(err).To(MatchError(scenes.ErrInvalidEntity))

			Expect(svc.ActiveEntities()).To(HaveLen(2))
			Expect(screen.applied).To(BeEmpty())
		})

		It("removes entities", func(ctx SpecContext) {
			_, err := svc.RemoveEntity(ctx, "hero")
			Expect(err).ToNot(HaveOccurred())
			Expect(battleMapEntities()).To(BeEmpty())
			Expect(svc.ActiveEntities()).To(ConsistOf(appscenes.ActiveEntity{
				ID: "troll", Kind: scenes.EntityEnemy, Hidden: true,
			}), "the GM still sees hidden entities")
		})

		It("refuses unknown entities and needs an active scene", func(ctx SpecContext) {
			_, err := svc.SetEntityHidden(ctx, "ghost", false)
			Expect(err).To(MatchError(scenes.ErrEntityNotFound))
			_, err = svc.RemoveEntity(ctx, "ghost")
			Expect(err).To(MatchError(scenes.ErrEntityNotFound))

			Expect(svc.Exit(ctx)).To(Succeed())
			_, err = svc.SetEntityHidden(ctx, "troll", false)
			Expect(err).To(MatchError(appscenes.ErrNoActiveScene))
			Expect(svc.MoveEntity(ctx, "hero", vectors.Vector2D{})).To(MatchError(appscenes.ErrNoActiveScene))
			Expect(svc.ActiveEntities()).To(BeNil())
		})
	})

	Describe("Fog of war", func() {
		It("hands the fog to every battle map screen without re-instructing them", func(ctx SpecContext) {
			shape := scenes.FogShape{Reveal: true, Points: []vectors.Vector2D{{}, {X: 4}, {Y: 4}}}
			Expect(svc.SetFogEnabled(ctx, true)).To(Succeed())
			live.updates = nil

			Expect(svc.AddFogShape(ctx, shape)).To(Succeed())

			fog := &scenes.Fog{Enabled: true, Shapes: []scenes.FogShape{shape}}
			Expect(live.updates).To(ConsistOf(liveUpdate{device: "tv", fog: fog}, liveUpdate{device: "tablet", fog: fog}))
			Expect(screen.applied).To(BeEmpty())
		})

		It("keeps the fog for the next instruction and after switching scenes", func(ctx SpecContext) {
			Expect(svc.SetFogEnabled(ctx, true)).To(Succeed())

			_, err := svc.Activate(ctx, "road", "")
			Expect(err).ToNot(HaveOccurred())
			_, err = svc.Activate(ctx, "cave", "")
			Expect(err).ToNot(HaveOccurred())

			Expect(lastInstruction("tv").Fog).To(Equal(&scenes.Fog{Enabled: true}))
		})

		It("refuses a shape that encloses nothing, and needs an active scene", func(ctx SpecContext) {
			Expect(svc.AddFogShape(ctx, scenes.FogShape{Points: []vectors.Vector2D{{}, {X: 1}}})).To(MatchError(scenes.ErrInvalidFog))
			Expect(live.updates).To(BeEmpty())

			Expect(svc.Exit(ctx)).To(Succeed())
			Expect(svc.ResetFog(ctx)).To(MatchError(appscenes.ErrNoActiveScene))
		})
	})

	Describe("MoveEntity", func() {
		It("re-instructs the battle map screens on the first move, as the map may not draw the entity", func(ctx SpecContext) {
			Expect(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 1, Y: 1})).To(Succeed())
			Expect(screen.applied).To(HaveLen(2))
			Expect(live.updates).To(BeEmpty())
		})

		It("sends later moves to every battle map screen without re-instructing them", func(ctx SpecContext) {
			Expect(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 1, Y: 1})).To(Succeed())
			screen.applied = nil

			Expect(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 2, Y: 5})).To(Succeed())
			Expect(screen.applied).To(BeEmpty())
			Expect(live.updates).To(ConsistOf(
				liveUpdate{device: "tv", entity: "hero", position: vectors.Vector2D{X: 2, Y: 5}},
				liveUpdate{device: "tablet", entity: "hero", position: vectors.Vector2D{X: 2, Y: 5}},
			))
		})

		It("moves hidden entities without telling any screen", func(ctx SpecContext) {
			Expect(svc.MoveEntity(ctx, "troll", vectors.Vector2D{X: 1, Y: 1})).To(Succeed())
			Expect(svc.MoveEntity(ctx, "troll", vectors.Vector2D{X: 3, Y: 3})).To(Succeed())
			Expect(live.updates).To(BeEmpty())

			_, err := svc.SetEntityHidden(ctx, "troll", false)
			Expect(err).ToNot(HaveOccurred())
			Expect(lastInstruction("tv").Positions).To(HaveKeyWithValue("troll", vectors.Vector2D{X: 3, Y: 3}), "revealed where it was moved to")
		})

		It("saves the position with the state on exit", func(ctx SpecContext) {
			Expect(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 4, Y: 2})).To(Succeed())
			_, err := svc.Activate(ctx, "road", "")
			Expect(err).ToNot(HaveOccurred())

			Expect(states.saved[campaign+"/cave"].Entities["hero"].Position).To(Equal(&vectors.Vector2D{X: 4, Y: 2}))
		})

		It("refuses invalid moves", func(ctx SpecContext) {
			Expect(svc.MoveEntity(ctx, "ghost", vectors.Vector2D{})).To(MatchError(scenes.ErrEntityNotFound))
			Expect(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: scenes.MaxCoordinate * 2})).To(MatchError(scenes.ErrInvalidPosition))
		})

		It("reports devices that could not be told, the entity moved regardless", func(ctx SpecContext) {
			Expect(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 1, Y: 1})).To(Succeed())
			live.err = errors.New("unreachable")

			Expect(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 2, Y: 2})).To(MatchError(appscenes.ErrDeviceUpdate))
			Expect(svc.ActiveEntities()).To(ContainElement(HaveField("Position", Equal(&vectors.Vector2D{X: 2, Y: 2}))))
		})
	})

	Describe("SetCamera", func() {
		camera := scenes.Camera{Center: vectors.Vector2D{X: 3, Y: 4}, Zoom: 2}

		It("moves the camera of every screen bound to the same battle map target", func(ctx SpecContext) {
			Expect(svc.SetCamera(ctx, "tablet", camera)).To(Succeed())
			Expect(live.updates).To(ConsistOf(
				liveUpdate{device: "tv", camera: &camera},
				liveUpdate{device: "tablet", camera: &camera},
			))
			Expect(screen.applied).To(BeEmpty(), "the map is not re-sent")
		})

		It("keeps the camera when the battle map is re-instructed", func(ctx SpecContext) {
			Expect(svc.SetCamera(ctx, "tv", camera)).To(Succeed())
			_, err := svc.SetEntityHidden(ctx, "troll", false)
			Expect(err).ToNot(HaveOccurred())

			Expect(lastInstruction("tv").Camera).To(Equal(&camera))
		})

		It("refuses screens without a battle map, and invalid cameras", func(ctx SpecContext) {
			Expect(svc.SetCamera(ctx, "wall-tv", camera)).To(MatchError(appscenes.ErrNoBattleMap))
			Expect(svc.SetCamera(ctx, "unknown", camera)).To(MatchError(appscenes.ErrNoBattleMap))
			Expect(svc.SetCamera(ctx, "tv", scenes.Camera{Zoom: 100})).To(MatchError(scenes.ErrInvalidCamera))
			Expect(live.updates).To(BeEmpty())
		})

		It("tells which screens show a battle map", func(ctx SpecContext) {
			Expect(svc.ShowsBattleMap(ctx, "tv")).To(BeTrue())
			Expect(svc.ShowsBattleMap(ctx, "wall-tv")).To(BeFalse())
			Expect(svc.Exit(ctx)).To(Succeed())
			Expect(svc.ShowsBattleMap(ctx, "tv")).To(BeFalse())
		})
	})

	Describe("Reset", func() {
		play := func(ctx context.Context) {
			GinkgoHelper()
			_, err := svc.SetEntityHidden(ctx, "troll", false)
			Expect(err).ToNot(HaveOccurred())
			_, err = svc.RemoveEntity(ctx, "hero")
			Expect(err).ToNot(HaveOccurred())
			_, err = svc.SpawnEntity(ctx, &scenes.Entity{ID: "wolf", Kind: scenes.EntityEnemy}, nil)
			Expect(err).ToNot(HaveOccurred())
			Expect(svc.MoveEntity(ctx, "troll", vectors.Vector2D{X: 2, Y: 2})).To(Succeed())
			Expect(svc.SetCamera(ctx, "tv", scenes.Camera{Center: vectors.Vector2D{X: 1, Y: 1}, Zoom: 2})).To(Succeed())
		}

		It("puts the active scene back as configured and re-instructs every device", func(ctx SpecContext) {
			play(ctx)
			screen.applied = nil

			t, err := svc.Reset(ctx, "cave")
			Expect(err).ToNot(HaveOccurred())
			Expect(t).ToNot(BeNil())
			Expect(svc.ActiveEntities()).To(ConsistOf(
				appscenes.ActiveEntity{ID: "troll", Kind: scenes.EntityEnemy, Hidden: true},
				appscenes.ActiveEntity{ID: "hero", Kind: scenes.EntityPlayer},
			))

			Expect(screen.applied).To(HaveLen(3), "tv, tablet and wall-tv, even the unchanged scenery")
			for _, a := range screen.applied {
				ins, _ := a.instruction.(scenes.ScreenInstruction)
				Expect(ins.Camera).To(BeNil())
				Expect(ins.Positions).To(BeEmpty())
			}
			Expect(battleMapEntities()).To(ConsistOf("hero"))

			Expect(states.saved[campaign+"/cave"].Spawned).To(BeEmpty(), "the fresh state is saved")
			Expect(states.saved[campaign+"/cave"].Cameras).To(BeEmpty())
		})

		It("goes back to the default variant", func(ctx SpecContext) {
			_, err := svc.Activate(ctx, "road", "")
			Expect(err).ToNot(HaveOccurred())
			_, err = svc.Reset(ctx, "road")
			Expect(err).ToNot(HaveOccurred())
			Expect(svc.Active()).To(Equal(scenes.Ref{SceneID: "road"}))
		})

		It("replaces the saved state of a scene that isn't active", func(ctx SpecContext) {
			play(ctx)
			_, err := svc.Activate(ctx, "road", "")
			Expect(err).ToNot(HaveOccurred())
			screen.applied = nil

			t, err := svc.Reset(ctx, "cave")
			Expect(err).ToNot(HaveOccurred())
			Expect(t).To(BeNil())
			Expect(screen.applied).To(BeEmpty(), "no device shows the scene")
			Expect(svc.Active()).To(Equal(scenes.Ref{SceneID: "road"}), "the active scene stays")

			_, err = svc.Activate(ctx, "cave", "")
			Expect(err).ToNot(HaveOccurred())
			Expect(svc.ActiveEntities()).To(HaveLen(2))
			Expect(svc.ActiveEntities()).To(HaveEach(HaveField("Position", BeNil())))
		})

		It("refuses unknown scenes and changes nothing when the state can't be saved", func(ctx SpecContext) {
			_, err := svc.Reset(ctx, "ghost")
			Expect(err).To(HaveOccurred())

			play(ctx)
			states.err = errors.New("disk full")
			_, err = svc.Reset(ctx, "cave")
			Expect(err).To(MatchError(ContainSubstring("disk full")))
			Expect(svc.ActiveEntities()).To(ContainElement(HaveField("ID", "wolf")), "still as played")
		})
	})
})

func (d *recordingBattleMaps) LayerGroups(_, ref string) ([]scenes.LayerGroup, error) {
	if ref != "maps/vault.map.json" {
		return nil, errors.New("no such map")
	}

	return []scenes.LayerGroup{{Name: "roofs", Hidden: true}, {Name: "secret"}}, nil
}

var _ = Describe("SceneService layer groups", func() {
	var (
		screen *recordingDriver
		svc    *appscenes.SceneService
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())

		configs := configStore{"vault": {
			ID: "vault",
			Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{
				"table": {View: scenes.ViewBattleMap, Asset: "maps/vault.map.json"},
			}},
		}}
		screen = &recordingDriver{integration: devices.IntegrationScreen}
		svc = appscenes.NewSceneService(configs, &stateStore{saved: map[string]scenes.State{}}, appscenes.NewComposer(nil, nil, nil),
			appscenes.NewDispatcher(staticRoom{room}, []appscenes.BattleMapDriver{&recordingBattleMaps{}}, screen))
		play(ctx, svc, campaign)

		_, err := svc.Activate(ctx, "vault", "")
		Expect(err).ToNot(HaveOccurred())
	})

	It("lists the groups the way the map starts them", func(ctx SpecContext) {
		Expect(svc.ActiveLayerGroups(ctx)).To(Equal([]appscenes.ActiveLayerGroup{
			{Name: "roofs", Visible: false}, {Name: "secret", Visible: true},
		}))
	})

	It("shows a group the GM chose, instructing the screen with the choice", func(ctx SpecContext) {
		screen.applied = nil
		_, err := svc.SetLayerGroup(ctx, "roofs", true)
		Expect(err).ToNot(HaveOccurred())

		Expect(svc.ActiveLayerGroups(ctx)).To(ContainElement(appscenes.ActiveLayerGroup{Name: "roofs", Visible: true}))
		Expect(screen.applied).To(HaveLen(1))
		Expect(screen.applied[0].instruction.(scenes.ScreenInstruction).LayerGroups).To(Equal(map[string]bool{"roofs": true}))

		_, err = svc.SetLayerGroup(ctx, "secret", false)
		Expect(err).ToNot(HaveOccurred())
		Expect(svc.ActiveLayerGroups(ctx)).To(ContainElement(appscenes.ActiveLayerGroup{Name: "secret", Visible: false}))
	})

	It("refuses an invalid name and with no scene active", func(ctx SpecContext) {
		_, err := svc.SetLayerGroup(ctx, "a/b", true)
		Expect(err).To(MatchError(scenes.ErrInvalidLayerGroup))

		Expect(svc.Exit(ctx)).To(Succeed())
		_, err = svc.SetLayerGroup(ctx, "roofs", true)
		Expect(err).To(MatchError(appscenes.ErrNoActiveScene))
	})
})
