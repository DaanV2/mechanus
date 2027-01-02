package scenes_test

import (
	"context"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Touch screens", func() {
	var (
		svc  *appscenes.SceneService
		tv   *devices.Device
		live *recordingBattleMaps
	)
	position := vectors.Vector2D{X: 2, Y: 3}

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		tv = &devices.Device{ID: "tv", Name: "The table", Kind: devices.KindScreen, Integration: devices.IntegrationScreen}
		room.AddDevice(tv)
		Expect(room.Bind("table", "tv")).To(Succeed())

		configs := configStore{"cave": {
			ID:       "cave",
			Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer}, {ID: "troll", Kind: scenes.EntityEnemy}},
			Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{
				"table": {View: scenes.ViewBattleMap, Asset: "cave-map"},
			}},
		}}
		states := &stateStore{saved: map[string]scenes.State{}}
		live = &recordingBattleMaps{}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   sessions(states),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, []appscenes.BattleMapDriver{live}, &recordingDriver{integration: devices.IntegrationScreen}),
		})
		play(ctx, svc, campaign)
	})

	activate := func(ctx context.Context) {
		GinkgoHelper()
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.SetEntityControllers(ctx, "hero", []string{"alice"})
		Expect(err).ToNot(HaveOccurred())
	}

	move := func(ctx context.Context, deviceID, entityID string) (string, error) {
		_, actor, err := svc.MoveEntityByTouch(ctx, "tv", deviceID, entityID, position)

		return actor, err
	}

	// actions makes every touch action, with input that is valid
	actions := func(ctx context.Context) []error {
		_, moved := move(ctx, "tv", "hero")

		return []error{
			moved,
			allErrors(svc.SetCameraByTouch(ctx, "tv", "tv", scenes.Camera{Zoom: 2})),
			allErrors(svc.PingByTouch(ctx, "tv", "tv", scenes.Ping{Position: position})),
			allErrors(svc.MeasureByTouch(ctx, "tv", "tv", scenes.Measurement{ID: "drag-1"})),
		}
	}

	It("refuses every action while the touch screens are locked, whatever is sent", func(ctx SpecContext) {
		activate(ctx)
		tv.Touch, tv.TouchRole = devices.TouchControl, roles.GM
		_, err := svc.SetTouchLock(ctx, true)
		Expect(err).ToNot(HaveOccurred())

		for _, err := range actions(ctx) {
			Expect(err).To(MatchError(appscenes.ErrTouchLocked))
		}
		Expect(allErrors(svc.SetCameraByTouch(ctx, "tv", "tv", scenes.Camera{}))).To(MatchError(appscenes.ErrTouchLocked))
		Expect(live.updates).To(BeEmpty())
	})

	It("ignores a device with touch off, also without an active scene", func(ctx SpecContext) {
		tv.Touch = devices.TouchNone

		for _, err := range actions(ctx) {
			Expect(err).To(MatchError(appscenes.ErrNotAllowed))
		}

		tv.Touch = devices.TouchView
		Expect(allErrors(svc.SetCameraByTouch(ctx, "tv", "tv", scenes.Camera{Zoom: 2}))).To(MatchError(appscenes.ErrNoActiveScene))
	})

	It("lets a device without control, known to the room or not, do everything but move", func(ctx SpecContext) {
		activate(ctx)

		for _, deviceID := range []string{"tv", "unknown"} {
			_, err := move(ctx, deviceID, "hero")
			Expect(err).To(MatchError(appscenes.ErrNotAllowed))
		}
		Expect(allErrors(svc.SetCameraByTouch(ctx, "tv", "tv", scenes.Camera{Zoom: 2}))).To(Succeed())
	})

	It("moves the tokens of the configured user, as that user", func(ctx SpecContext) {
		activate(ctx)
		tv.Touch, tv.TouchUser = devices.TouchControl, "alice"

		actor, err := move(ctx, "tv", "hero")
		Expect(err).ToNot(HaveOccurred())
		Expect(actor).To(Equal("alice"))

		_, err = move(ctx, "tv", "troll")
		Expect(err).To(MatchError(scenes.ErrNotController))
	})

	It("moves every token with the gm role", func(ctx SpecContext) {
		activate(ctx)
		tv.Touch, tv.TouchRole = devices.TouchControl, roles.GM

		actor, err := move(ctx, "tv", "troll")
		Expect(err).ToNot(HaveOccurred())
		Expect(actor).To(Equal(roles.GM.String()))
	})

	It("shows pings and rulers under the name the room gives the device", func(ctx SpecContext) {
		activate(ctx)
		var names []string
		named := &namingBattleMaps{recordingBattleMaps: live, names: &names}
		room := devices.NewRoom("room", "Living room")
		room.AddDevice(tv)
		Expect(room.Bind("table", "tv")).To(Succeed())
		states := &stateStore{saved: map[string]scenes.State{}}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs: configStore{"cave": {ID: "cave", Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{
				"table": {View: scenes.ViewBattleMap, Asset: "cave-map"},
			}}}},
			States:     states,
			Sessions:   sessions(states),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, []appscenes.BattleMapDriver{named}, &recordingDriver{integration: devices.IntegrationScreen}),
		})
		play(ctx, svc, campaign)
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(allErrors(svc.PingByTouch(ctx, "tv", "tv", scenes.Ping{Position: position, Name: "someone else"}))).To(Succeed())
		Expect(allErrors(svc.MeasureByTouch(ctx, "tv", "tv", scenes.Measurement{ID: "drag-1", Name: "someone else"}))).To(Succeed())

		Expect(names).To(Equal([]string{"The table", "The table"}))
	})
})

// namingBattleMaps records under which names pings and rulers are shown.
type namingBattleMaps struct {
	*recordingBattleMaps

	names *[]string
}

func (d *namingBattleMaps) Ping(_ context.Context, _ *devices.Device, ping scenes.Ping) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	*d.names = append(*d.names, ping.Name)

	return nil
}

func (d *namingBattleMaps) Measure(_ context.Context, _ *devices.Device, m scenes.Measurement) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	*d.names = append(*d.names, m.Name)

	return nil
}
