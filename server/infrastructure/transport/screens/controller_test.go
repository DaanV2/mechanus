package screens_test

import (
	"context"
	"errors"
	"sync/atomic"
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

type oneScene struct{ cfg *scenes.Config }

func (s oneScene) GetSceneConfig(_ context.Context, id string) (*scenes.Config, error) {
	if id != s.cfg.ID {
		return nil, scenes.ErrSceneNotFound
	}

	return s.cfg, nil
}

func (s oneScene) ListSceneConfigs(context.Context) ([]*scenes.Config, error) {
	return []*scenes.Config{s.cfg}, nil
}

type noStates struct{}

func (noStates) LoadSceneState(context.Context, string, string) (*scenes.State, error) {
	return nil, scenes.ErrStateNotFound
}

func (noStates) SaveSceneState(context.Context, string, *scenes.State) error { return nil }

func (noStates) CurrentCampaign(context.Context) (string, error) { return "", nil }

func (noStates) SetCurrentCampaign(context.Context, string) error { return nil }

func (noStates) LoadSession(_ context.Context, id string) (scenes.Session, error) {
	return scenes.Session{CampaignID: id}, nil
}

func (noStates) SaveSession(context.Context, scenes.Session) error { return nil }

type fixedRoom struct{ room *devices.Room }

func (r fixedRoom) CurrentRoom(context.Context) (*devices.Room, error) { return r.room, nil }

// countedRoom counts how often the room is read.
type countedRoom struct {
	fixedRoom

	reads atomic.Int32
}

func (r *countedRoom) CurrentRoom(ctx context.Context) (*devices.Room, error) {
	r.reads.Add(1)

	return r.fixedRoom.CurrentRoom(ctx)
}

func refusedCode(err error) screensv1.ActionErrorCode {
	GinkgoHelper()
	var refused *screens.RefusedError
	Expect(errors.As(err, &refused)).To(BeTrue(), "a refusal, got %v", err)

	return refused.Code
}

var _ = Describe("Controller", func() {
	var (
		manager    *screens.ScreenManager
		controller *screens.Controller
		user       *access.ConnectionInfo
		device     *access.ConnectionInfo
		svc        *appscenes.SceneService
		roomConfig *countedRoom
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		room.AddDevice(&devices.Device{ID: "wall", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())
		Expect(room.Bind("wall", "wall")).To(Succeed())

		roomConfig = &countedRoom{fixedRoom: fixedRoom{room}}
		manager = screens.NewScreenManager()
		driver := screen.NewDriver(manager, assets.NewStore(fstest.MapFS{"scenes/tavern/map.png": {Data: []byte("map")}}))
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    oneScene{&scenes.Config{ID: "tavern", Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer, Name: "Hero"}}, Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "map.png"}, "wall": {View: scenes.ViewBlank}}}}},
			States:     noStates{},
			Sessions:   appscenes.NewSessionHandler(noStates{}, &appevents.SessionEvents{}),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(roomConfig, []appscenes.BattleMapDriver{driver}, driver),
		})
		_, err := svc.SwitchCampaign(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())

		controller = screens.NewController(svc)
		user = &access.ConnectionInfo{ID: "user-1", Type: devices.DeviceTypeUser, Roles: []string{roles.User.String()}}
		device = &access.ConnectionInfo{ID: "tv", DeviceID: "tv", Type: devices.DeviceTypeDevice, Roles: []string{roles.Device.String()}}
		_, err = svc.SetEntityControllers(ctx, "hero", []string{user.ID})
		Expect(err).ToNot(HaveOccurred())
	})

	DescribeTable("reads the room once for",
		func(ctx SpecContext, action func(ctx context.Context, gm *access.ConnectionInfo) error) {
			gm := &access.ConnectionInfo{ID: "gm-1", Type: devices.DeviceTypeUser, Roles: []string{roles.GM.String()}}
			// Twice: the first move of a token sends the map again, the next ones only the token
			for range 2 {
				roomConfig.reads.Store(0)
				Expect(action(ctx, gm)).To(Succeed())
				Expect(roomConfig.reads.Load()).To(Equal(int32(1)))
			}
		},
		Entry("a token moved by the GM", func(ctx context.Context, gm *access.ConnectionInfo) error {
			return controller.MoveEntity(ctx, gm, "tv", "hero", vectors.Vector2D{X: 2, Y: 3})
		}),
		Entry("a token moved by a player", func(ctx context.Context, _ *access.ConnectionInfo) error {
			return controller.MoveEntity(ctx, user, "tv", "hero", vectors.Vector2D{X: 2, Y: 3})
		}),
		Entry("a camera", func(ctx context.Context, gm *access.ConnectionInfo) error {
			return controller.SetCamera(ctx, gm, "tv", state.Camera{Zoom: 2})
		}),
		Entry("the fog", func(ctx context.Context, gm *access.ConnectionInfo) error {
			return controller.ChangeFog(ctx, gm, "tv", screens.FogChange{Reset: true})
		}),
		Entry("a ping", func(ctx context.Context, _ *access.ConnectionInfo) error {
			return controller.Ping(ctx, user, "tv", vectors.Vector2D{X: 2, Y: 3})
		}),
		Entry("a ruler", func(ctx context.Context, _ *access.ConnectionInfo) error {
			return controller.Measure(ctx, user, "tv", scenes.Measurement{ID: "drag-1"})
		}),
	)

	DescribeTable("reads the room once for a touch screen with",
		func(ctx SpecContext, action func(ctx context.Context) error) {
			room, err := roomConfig.CurrentRoom(ctx)
			Expect(err).ToNot(HaveOccurred())
			room.Devices["tv"].Touch, room.Devices["tv"].TouchRole = devices.TouchControl, roles.GM
			for range 2 {
				roomConfig.reads.Store(0)
				Expect(action(ctx)).To(Succeed())
				Expect(roomConfig.reads.Load()).To(Equal(int32(1)))
			}
		},
		Entry("a moved token", func(ctx context.Context) error {
			return controller.MoveEntity(ctx, device, "tv", "hero", vectors.Vector2D{X: 2, Y: 3})
		}),
		Entry("a camera", func(ctx context.Context) error {
			return controller.SetCamera(ctx, device, "tv", state.Camera{Zoom: 2})
		}),
		Entry("a ping", func(ctx context.Context) error {
			return controller.Ping(ctx, device, "tv", vectors.Vector2D{X: 2, Y: 3})
		}),
		Entry("a ruler", func(ctx context.Context) error {
			return controller.Measure(ctx, device, "tv", scenes.Measurement{ID: "drag-1"})
		}),
	)

	Describe("ChangeFog", func() {
		var gm *access.ConnectionInfo
		enabled := true

		BeforeEach(func() {
			gm = &access.ConnectionInfo{ID: "gm-1", Type: devices.DeviceTypeUser, Roles: []string{roles.GM.String()}}
		})

		fog := func() *screensv1.Fog {
			GinkgoHelper()
			handler, ok := manager.Get("tv")
			Expect(ok).To(BeTrue())

			return handler.State().GetFog()
		}

		It("lets the GM switch, reveal and reset the fog of the screen", func(ctx SpecContext) {
			shape := scenes.FogShape{Reveal: true, Points: []vectors.Vector2D{{}, {X: 2}, {Y: 2}}}
			Expect(controller.ChangeFog(ctx, gm, "tv", screens.FogChange{Enabled: &enabled})).To(Succeed())
			Expect(controller.ChangeFog(ctx, gm, "tv", screens.FogChange{Shape: &shape})).To(Succeed())
			Expect(fog().GetEnabled()).To(BeTrue())
			Expect(fog().GetShape()).To(HaveLen(1))

			Expect(controller.ChangeFog(ctx, gm, "tv", screens.FogChange{Reset: true})).To(Succeed())
			Expect(fog().GetShape()).To(BeEmpty())
		})

		It("refuses players and devices", func(ctx SpecContext) {
			for _, conn := range []*access.ConnectionInfo{user, device} {
				err := controller.ChangeFog(ctx, conn, "tv", screens.FogChange{Enabled: &enabled})
				Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
			}
			Expect(fog()).To(BeNil())
		})

		It("refuses invalid shapes and screens without a battle map", func(ctx SpecContext) {
			err := controller.ChangeFog(ctx, gm, "tv", screens.FogChange{Shape: &scenes.FogShape{}})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_INVALID_ARGUMENT))

			err = controller.ChangeFog(ctx, gm, "wall", screens.FogChange{Enabled: &enabled})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION))
		})
	})

	Describe("MoveEntity", func() {
		It("moves the token for the users who control it", func(ctx SpecContext) {
			Expect(controller.MoveEntity(ctx, user, "tv", "hero", vectors.Vector2D{X: 2, Y: 3})).To(Succeed())

			handler, _ := manager.Get("tv")
			Expect(handler.State().GetLayer()).To(ContainElement(Satisfy(func(l *screensv1.Layer) bool {
				return len(l.GetEntity()) == 1 && l.GetEntity()[0].GetPosition().GetX() == 2
			})), "drawn at its new position")
		})

		It("refuses users who don't control the token, without telling whether it exists", func(ctx SpecContext) {
			other := &access.ConnectionInfo{ID: "user-2", Type: devices.DeviceTypeUser, Roles: []string{roles.User.String()}}
			for _, entityID := range []string{"hero", "ghost"} {
				err := controller.MoveEntity(ctx, other, "tv", entityID, vectors.Vector2D{X: 2, Y: 3})
				Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
			}
		})

		It("refuses players while movement is locked, but not the GM", func(ctx SpecContext) {
			gm := &access.ConnectionInfo{ID: "gm-1", Type: devices.DeviceTypeUser, Roles: []string{roles.GM.String()}}
			_, err := svc.SetMovementLock(ctx, true)
			Expect(err).ToNot(HaveOccurred())

			err = controller.MoveEntity(ctx, user, "tv", "hero", vectors.Vector2D{X: 2, Y: 3})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION))
			Expect(controller.MoveEntity(ctx, gm, "tv", "hero", vectors.Vector2D{X: 4, Y: 3})).To(Succeed())

			_, err = svc.SetMovementLock(ctx, false)
			Expect(err).ToNot(HaveOccurred())
			Expect(controller.MoveEntity(ctx, user, "tv", "hero", vectors.Vector2D{X: 2, Y: 3})).To(Succeed())
		})

		It("refuses devices and users without the user role", func(ctx SpecContext) {
			err := controller.MoveEntity(ctx, device, "tv", "hero", vectors.Vector2D{X: 2, Y: 3})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))

			viewer := &access.ConnectionInfo{ID: "user-2", Type: devices.DeviceTypeUser, Roles: []string{roles.Viewer.String()}}
			err = controller.MoveEntity(ctx, viewer, "tv", "hero", vectors.Vector2D{X: 2, Y: 3})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
		})

		It("refuses screens that show no battle map of the scene", func(ctx SpecContext) {
			err := controller.MoveEntity(ctx, user, "wall", "hero", vectors.Vector2D{X: 2, Y: 3})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION))
		})

		It("refuses unknown entities and invalid positions", func(ctx SpecContext) {
			gm := &access.ConnectionInfo{ID: "gm-1", Type: devices.DeviceTypeUser, Roles: []string{roles.GM.String()}}
			err := controller.MoveEntity(ctx, gm, "tv", "ghost", vectors.Vector2D{})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_NOT_FOUND))

			err = controller.MoveEntity(ctx, user, "tv", "hero", vectors.Vector2D{X: -scenes.MaxCoordinate * 2})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_INVALID_ARGUMENT))
		})
	})

	Describe("SetCamera", func() {
		It("lets the GM and the screen's own device pan and zoom", func(ctx SpecContext) {
			gm := &access.ConnectionInfo{ID: "gm-1", Type: devices.DeviceTypeUser, Roles: []string{roles.GM.String()}}
			Expect(refusedCode(controller.SetCamera(ctx, user, "tv", state.Camera{Zoom: 2}))).
				To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
			Expect(controller.SetCamera(ctx, gm, "tv", state.Camera{Zoom: 2})).To(Succeed())
			Expect(controller.SetCamera(ctx, device, "tv", state.Camera{Center: vectors.Vector2D{X: 1, Y: 1}, Zoom: 3})).To(Succeed())

			handler, _ := manager.Get("tv")
			Expect(handler.State().GetCamera().GetZoom()).To(Equal(3.0))
		})

		It("refuses invalid cameras and screens without a battle map", func(ctx SpecContext) {
			gm := &access.ConnectionInfo{ID: "gm-1", Type: devices.DeviceTypeUser, Roles: []string{roles.GM.String()}}
			err := controller.SetCamera(ctx, gm, "tv", state.Camera{Zoom: 0})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_INVALID_ARGUMENT))

			err = controller.SetCamera(ctx, gm, "wall", state.Camera{Zoom: 1})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION))
		})
	})

	Describe("touch", func() {
		var tv *devices.Device
		position := vectors.Vector2D{X: 2, Y: 3}
		camera := state.Camera{Zoom: 2}

		BeforeEach(func(ctx SpecContext) {
			room, err := roomConfig.CurrentRoom(ctx)
			Expect(err).ToNot(HaveOccurred())
			tv = room.Devices["tv"]
			_, err = svc.SpawnEntity(ctx, &scenes.Entity{ID: "goblin", Kind: scenes.EntityEnemy, Name: "Goblin"}, &vectors.Vector2D{})
			Expect(err).ToNot(HaveOccurred())
		})

		screenTouch := func() screensv1.TouchMode {
			GinkgoHelper()
			handler, ok := manager.Get("tv")
			Expect(ok).To(BeTrue())

			return handler.State().GetTouch()
		}

		It("pans and zooms but moves no tokens without a setting", func(ctx SpecContext) {
			Expect(controller.SetCamera(ctx, device, "tv", camera)).To(Succeed())
			err := controller.MoveEntity(ctx, device, "tv", "hero", position)
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
			Expect(screenTouch()).To(Equal(screensv1.TouchMode_TOUCH_MODE_VIEW))
		})

		It("ignores a device with touch off", func(ctx SpecContext) {
			tv.Touch = devices.TouchNone

			err := controller.SetCamera(ctx, device, "tv", camera)
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
			err = controller.MoveEntity(ctx, device, "tv", "hero", position)
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
		})

		It("moves the tokens of the configured user, unless movement is locked", func(ctx SpecContext) {
			tv.Touch, tv.TouchUser = devices.TouchControl, user.ID

			Expect(controller.MoveEntity(ctx, device, "tv", "hero", position)).To(Succeed())
			err := controller.MoveEntity(ctx, device, "tv", "goblin", position)
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))

			_, err = svc.SetMovementLock(ctx, true)
			Expect(err).ToNot(HaveOccurred())
			err = controller.MoveEntity(ctx, device, "tv", "hero", position)
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION))
		})

		It("moves every token as the gm role, without becoming a gm", func(ctx SpecContext) {
			tv.Touch, tv.TouchRole = devices.TouchControl, roles.GM

			Expect(controller.MoveEntity(ctx, device, "tv", "goblin", position)).To(Succeed())
			Expect(device.IsGM()).To(BeFalse())
			enabled := true
			err := controller.ChangeFog(ctx, device, "tv", screens.FogChange{Enabled: &enabled})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
		})

		It("refuses a locked or ignored touch screen before looking at what it sends", func(ctx SpecContext) {
			_, err := svc.SetTouchLock(ctx, true)
			Expect(err).ToNot(HaveOccurred())

			err = controller.SetCamera(ctx, device, "tv", state.Camera{Zoom: 0})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION))
			Expect(err).To(MatchError(ContainSubstring("not allowed: touch is locked")))

			_, err = svc.SetTouchLock(ctx, false)
			Expect(err).ToNot(HaveOccurred())
			tv.Touch = devices.TouchNone

			err = controller.Ping(ctx, device, "wall", vectors.Vector2D{X: scenes.MaxCoordinate * 2})
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_PERMISSION_DENIED))
			Expect(err).To(MatchError(ContainSubstring("not allowed: touch is off for this device")))
		})

		It("is locked for devices, and only for them", func(ctx SpecContext) {
			tv.Touch, tv.TouchRole = devices.TouchControl, roles.GM
			_, err := svc.SetTouchLock(ctx, true)
			Expect(err).ToNot(HaveOccurred())
			Expect(screenTouch()).To(Equal(screensv1.TouchMode_TOUCH_MODE_NONE))

			err = controller.SetCamera(ctx, device, "tv", camera)
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION))
			err = controller.MoveEntity(ctx, device, "tv", "hero", position)
			Expect(refusedCode(err)).To(Equal(screensv1.ActionErrorCode_ACTION_ERROR_CODE_FAILED_PRECONDITION))
			Expect(controller.SetCamera(ctx, &access.ConnectionInfo{ID: "gm-1", Type: devices.DeviceTypeUser, Roles: []string{roles.GM.String()}}, "tv", camera)).To(Succeed())
			Expect(controller.MoveEntity(ctx, user, "tv", "hero", position)).To(Succeed())

			_, err = svc.SetTouchLock(ctx, false)
			Expect(err).ToNot(HaveOccurred())
			Expect(screenTouch()).To(Equal(screensv1.TouchMode_TOUCH_MODE_CONTROL))
			Expect(controller.MoveEntity(ctx, device, "tv", "hero", position)).To(Succeed())
		})
	})
})

func (oneScene) ResolveSharedTokens(context.Context, *scenes.Config) {}

func (noStates) DeleteScene(context.Context, string) error { return nil }
