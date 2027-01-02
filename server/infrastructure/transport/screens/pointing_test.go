package screens_test

import (
	"context"
	"sync"
	"testing/fstest"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	access "github.com/DaanV2/mechanus/server/engine/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens/state"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// shownMaps records what would be shown on which screens. It takes the place of the screen driver for live changes.
type shownMaps struct {
	*screen.Driver

	lock   sync.Mutex
	pings  map[string]scenes.Ping
	rulers map[string]scenes.Measurement
}

func (s *shownMaps) Ping(_ context.Context, device *devices.Device, ping scenes.Ping) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.pings[device.ID] = ping

	return nil
}

func (s *shownMaps) Measure(_ context.Context, device *devices.Device, m scenes.Measurement) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.rulers[device.ID] = m

	return nil
}

// campaignRuler is the distance setting of the campaign, as a test changes it.
type campaignRuler struct{ ruler scenes.Ruler }

func (c *campaignRuler) Ruler(context.Context, string) (scenes.Ruler, error) { return c.ruler, nil }

var _ = Describe("Pointing at the map", func() {
	var (
		manager    *screens.ScreenManager
		controller *screens.Controller
		svc        *appscenes.SceneService
		shown      *shownMaps
		rulers     *campaignRuler
		room       *devices.Room
	)
	position := vectors.Vector2D{X: 3, Y: 4}
	user := &access.ConnectionInfo{ID: "user-1", Name: "Alice", Type: devices.DeviceTypeUser, Roles: []string{roles.User.String()}}
	device := &access.ConnectionInfo{ID: "tv", DeviceID: "tv", Type: devices.DeviceTypeDevice, Roles: []string{roles.Device.String()}}
	measurement := scenes.Measurement{ID: "drag-1", Start: position, End: vectors.Vector2D{X: 6, Y: 7}}

	BeforeEach(func(ctx SpecContext) {
		room = devices.NewRoom("room", "Room")
		for _, d := range []struct{ id, target string }{{"tv", "table"}, {"phone", "players"}, {"wall", "wall"}} {
			room.AddDevice(&devices.Device{ID: d.id, Name: "The " + d.id, Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
			Expect(room.Bind(d.target, d.id)).To(Succeed())
		}

		manager = screens.NewScreenManager()
		driver := screen.NewDriver(manager, assets.NewStore(fstest.MapFS{
			"scenes/tavern/map.png":   {Data: []byte("map")},
			"scenes/tavern/other.png": {Data: []byte("other")},
		}))
		rulers = &campaignRuler{scenes.NewRuler("", 0)}
		shown = &shownMaps{Driver: driver, pings: map[string]scenes.Ping{}, rulers: map[string]scenes.Measurement{}}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    oneScene{&scenes.Config{ID: "tavern", Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "map.png"}, "players": {View: scenes.ViewBattleMap, Asset: "map.png"}, "wall": {View: scenes.ViewBattleMap, Asset: "other.png"}}}}},
			States:     noStates{},
			Sessions:   appscenes.NewSessionHandler(noStates{}, &appevents.SessionEvents{}),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, rulers, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(fixedRoom{room}, []appscenes.BattleMapDriver{shown}, driver),
		})
		_, err := svc.SwitchCampaign(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())

		controller = screens.NewController(svc)
	})

	It("shows a ping on every screen showing the same map, under the name of who pinged", func(ctx SpecContext) {
		Expect(controller.Ping(ctx, user, "phone", position)).To(Succeed())

		want := scenes.Ping{Position: position, InitiatorID: "user-1", Name: "Alice"}
		Expect(shown.pings).To(Equal(map[string]scenes.Ping{"tv": want, "phone": want}), "the wall shows another map")
	})

	It("lets only the GM and paired screens move the camera", func(ctx SpecContext) {
		camera := state.Camera{Center: position, Zoom: 2}
		gm := &access.ConnectionInfo{ID: "gm", Type: devices.DeviceTypeUser, Roles: []string{roles.GM.String()}}

		Expect(refusedCode(controller.SetCamera(ctx, user, "phone", camera))).
			To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
		Expect(controller.SetCamera(ctx, gm, "phone", camera)).To(Succeed())
		Expect(controller.SetCamera(ctx, device, "tv", camera)).To(Succeed())
	})

	It("shows a ruler under the screen's name", func(ctx SpecContext) {
		sent := measurement
		sent.Name = "someone else"
		Expect(controller.Measure(ctx, device, "tv", sent)).To(Succeed())

		Expect(shown.rulers).To(HaveLen(2))
		Expect(shown.rulers["phone"].Name).To(Equal("The tv"))
	})

	It("refuses a device with touch off or locked, but not a user while locked", func(ctx SpecContext) {
		room.Devices["tv"].Touch = devices.TouchNone
		Expect(refusedCode(controller.Ping(ctx, device, "tv", position))).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
		Expect(refusedCode(controller.Measure(ctx, device, "tv", measurement))).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))

		room.Devices["tv"].Touch = devices.TouchView
		_, err := svc.SetTouchLock(ctx, true)
		Expect(err).ToNot(HaveOccurred())
		Expect(refusedCode(controller.Ping(ctx, device, "tv", position))).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION))
		Expect(shown.pings).To(BeEmpty())
		Expect(controller.Ping(ctx, user, "tv", position)).To(Succeed())
	})

	It("refuses positions and rulers that are not valid", func(ctx SpecContext) {
		far := vectors.Vector2D{X: scenes.MaxCoordinate * 2}
		Expect(refusedCode(controller.Ping(ctx, user, "tv", far))).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_INVALID_ARGUMENT))
		Expect(refusedCode(controller.Measure(ctx, user, "tv", scenes.Measurement{}))).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_INVALID_ARGUMENT))
	})

	It("tells the screens how the campaign measures, also when that changes", func(ctx SpecContext) {
		ruler := func() *screensv1.Ruler {
			GinkgoHelper()
			handler, ok := manager.Get("tv")
			Expect(ok).To(BeTrue())

			return handler.State().GetRuler()
		}
		Expect(ruler().GetDiagonalRule()).To(Equal(screensv1.DiagonalRule_DIAGONAL_RULE_ONE_SQUARE))

		rulers.ruler = scenes.NewRuler(scenes.DiagonalAlternating, 10)
		svc.Refresh(ctx, "campaign")

		Expect(ruler().GetDiagonalRule()).To(Equal(screensv1.DiagonalRule_DIAGONAL_RULE_ALTERNATING))
		Expect(ruler().GetFeetPerSquare()).To(Equal(10.0))
	})
})
