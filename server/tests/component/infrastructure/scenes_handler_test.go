package infrastructure_test

import (
	"context"
	"testing/fstest"

	"connectrpc.com/connect"
	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SceneServiceHandler", func() {
	var (
		handler       *grpc.SceneServiceHandler
		screenManager *screens.ScreenManager
		userContext   func(context.Context) context.Context
		configStore   *scenestore.ConfigStore
		configDir     string
	)

	BeforeEach(func(setupCtx SpecContext) {
		db := util_test.CreateDatabase(setupCtx)
		cave := &scenes.Config{
			ID:   "cave",
			Name: "Cave",
			Instructions: scenes.Instructions{
				Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "maps/cave.png"}},
			},
			Variants: []scenes.Variant{{
				ID:   "dark",
				Name: "Dark",
				Instructions: scenes.Instructions{
					Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBlank}},
				},
			}},
		}

		room := devices.NewRoom(scenestore.RoomID, "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())

		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		configStore, configDir = util_test.CreateConfigStore(setupCtx, room, cave)
		assetStore := assets.NewStore(fstest.MapFS{
			"scenes/cave/maps/cave.png":  {Data: []byte("png")},
			"scenes/cave/maps/cave2.png": {Data: []byte("png2")},
		})
		screenManager = screens.NewScreenManager()

		monitor := appdevices.NewMonitor(configStore, 0)
		sceneService := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configStore,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     &appevents.SceneEvents{},
			Maps:       assetStore,
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(configStore, nil, monitor.Track(screen.NewDriver(screenManager, assetStore))),
		})
		characterService := characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, nil)
		_, err = sceneService.SwitchCampaign(setupCtx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		handler = grpc.NewSceneServiceHandler(sceneService, monitor, configStore, characterService, users.NewService(repositories.NewUserRepository(db), nil), campaigns.NewService(repositories.NewCampaignRepository(db), &appevents.CampaignEvents{}))
		userContext = withUser(util_test.CreateGM())
	})

	screenView := func() *screensv1.View {
		GinkgoHelper()
		h, ok := screenManager.Get("tv")
		Expect(ok).To(BeTrue(), "the tv should have a screen")

		return h.State().GetView()
	}

	DescribeTable("refuses users without the gm role",
		func(ctx SpecContext, call func(context.Context) error) {
			Expect(connect.CodeOf(call(withUser(util_test.CreateUser())(ctx)))).To(Equal(connect.CodePermissionDenied))
		},
		Entry("list", func(ctx context.Context) error {
			_, err := handler.List(ctx, connect.NewRequest(&scenesv1.ListScenesRequest{}))

			return err
		}),
		Entry("get active", func(ctx context.Context) error {
			_, err := handler.GetActive(ctx, connect.NewRequest(&scenesv1.GetActiveSceneRequest{}))

			return err
		}),
		Entry("activate", func(ctx context.Context) error {
			_, err := handler.Activate(ctx, connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "cave"}))

			return err
		}),
		Entry("set variant", func(ctx context.Context) error {
			_, err := handler.SetVariant(ctx, connect.NewRequest(&scenesv1.SetVariantRequest{VariantId: "dark"}))

			return err
		}),
		Entry("reset", func(ctx context.Context) error {
			_, err := handler.Reset(ctx, connect.NewRequest(&scenesv1.ResetSceneRequest{SceneId: "cave"}))

			return err
		}),
		Entry("move entity", func(ctx context.Context) error {
			_, err := handler.MoveEntity(ctx, connect.NewRequest(&scenesv1.MoveEntityRequest{EntityId: "goblin"}))

			return err
		}),
		Entry("hide entity", func(ctx context.Context) error {
			_, err := handler.SetEntityHidden(ctx, connect.NewRequest(&scenesv1.SetEntityHiddenRequest{EntityId: "goblin"}))

			return err
		}),
		Entry("spawn entity", func(ctx context.Context) error {
			_, err := handler.SpawnEntity(ctx, connect.NewRequest(&scenesv1.SpawnEntityRequest{EntityId: "goblin"}))

			return err
		}),
		Entry("link entity to character", func(ctx context.Context) error {
			_, err := handler.SetEntityCharacter(ctx, connect.NewRequest(&scenesv1.SetEntityCharacterRequest{EntityId: "goblin"}))

			return err
		}),
		Entry("set entity controllers", func(ctx context.Context) error {
			_, err := handler.SetEntityControllers(ctx, connect.NewRequest(&scenesv1.SetEntityControllersRequest{EntityId: "goblin"}))

			return err
		}),
		Entry("set movement lock", func(ctx context.Context) error {
			_, err := handler.SetMovementLock(ctx, connect.NewRequest(&scenesv1.SetMovementLockRequest{Locked: true}))

			return err
		}),
		Entry("set touch lock", func(ctx context.Context) error {
			_, err := handler.SetTouchLock(ctx, connect.NewRequest(&scenesv1.SetTouchLockRequest{Locked: true}))

			return err
		}),
		Entry("adjust", func(ctx context.Context) error {
			_, err := handler.Adjust(ctx, connect.NewRequest(&scenesv1.AdjustRequest{}))

			return err
		}),
		Entry("clear adjustment", func(ctx context.Context) error {
			_, err := handler.ClearAdjustment(ctx, connect.NewRequest(&scenesv1.ClearAdjustmentRequest{}))

			return err
		}),
		Entry("set layer group visible", func(ctx context.Context) error {
			_, err := handler.SetLayerGroupVisible(ctx, connect.NewRequest(&scenesv1.SetLayerGroupVisibleRequest{Group: "roof"}))

			return err
		}),
		Entry("remove entity", func(ctx context.Context) error {
			_, err := handler.RemoveEntity(ctx, connect.NewRequest(&scenesv1.RemoveEntityRequest{EntityId: "goblin"}))

			return err
		}),
	)

	It("lists config files that cannot be loaded, also ones added while running", func(ctx SpecContext) {
		util_test.WriteRawFile(configDir, "scenes/broken.yaml", "version: 1\ninstructions: [")

		resp, err := handler.List(userContext(ctx), connect.NewRequest(&scenesv1.ListScenesRequest{}))
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetScenes()).To(HaveLen(1), "the invalid scene is skipped")
		Expect(resp.Msg.GetConfigErrors()).To(HaveLen(1))
		Expect(resp.Msg.GetConfigErrors()[0].GetFile()).To(Equal("scenes/broken.yaml"))
		Expect(resp.Msg.GetConfigErrors()[0].GetMessage()).To(ContainSubstring("YAML"))
	})

	It("reports a scene file with presets for an unknown target", func(ctx SpecContext) {
		util_test.WriteRawFile(configDir, "scenes/smoky.yaml", "version: 1\npresets:\n  smoke:\n    - { id: puff, payload: 1 }\n")

		resp, err := handler.List(userContext(ctx), connect.NewRequest(&scenesv1.ListScenesRequest{}))
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetScenes()).To(HaveLen(1), "the invalid scene is not listed")
		Expect(resp.Msg.GetConfigErrors()).To(HaveLen(1))
		Expect(resp.Msg.GetConfigErrors()[0].GetMessage()).To(ContainSubstring("invalid preset"))
	})

	It("activates a scene as its file is now", func(ctx SpecContext) {
		util_test.WriteRawFile(configDir, "scenes/cave.yaml", `
version: 1
name: Cave
instructions:
  screens:
    table: { view: battlemap, asset: maps/cave2.png }
`)
		_, err := handler.Activate(userContext(ctx), connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "cave"}))
		Expect(err).ToNot(HaveOccurred())

		Expect(screenView().GetAsset().GetUrl()).To(HavePrefix("/assets/scenes/cave/maps/cave2.png?v="))
	})

	It("uses the room file as it is now when a scene is activated", func(ctx SpecContext) {
		room := devices.NewRoom(scenestore.RoomID, "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		room.AddDevice(&devices.Device{ID: "tv2", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())
		Expect(room.Bind("table", "tv2")).To(Succeed())
		util_test.WriteConfigFile(configDir, "rooms/room.json", room)

		_, err := handler.Activate(userContext(ctx), connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "cave"}))
		Expect(err).ToNot(HaveOccurred())

		h, ok := screenManager.Get("tv2")
		Expect(ok).To(BeTrue(), "the tv added to the room file should have been instructed")
		Expect(h.State().GetView().GetKind()).To(Equal(screensv1.ViewKind_VIEW_KIND_BATTLEMAP))
	})

	It("lists the configured scenes with their variants", func(ctx SpecContext) {
		resp, err := handler.List(userContext(ctx), connect.NewRequest(&scenesv1.ListScenesRequest{}))
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetScenes()).To(HaveLen(1))
		Expect(resp.Msg.GetScenes()[0].GetName()).To(Equal("Cave"))
		Expect(resp.Msg.GetScenes()[0].GetVariants()[0].GetId()).To(Equal("dark"))
	})

	It("has no active scene before one is activated", func(ctx SpecContext) {
		resp, err := handler.GetActive(userContext(ctx), connect.NewRequest(&scenesv1.GetActiveSceneRequest{}))
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetActive()).To(BeNil())
	})

	It("shows the activated scene's battle map on the bound screen", func(ctx SpecContext) {
		resp, err := handler.Activate(userContext(ctx), connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "cave"}))
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetDeviceErrors()).To(BeEmpty())
		Expect(resp.Msg.GetActive().GetScene().GetId()).To(Equal("cave"))

		view := screenView()
		Expect(view.GetKind()).To(Equal(screensv1.ViewKind_VIEW_KIND_BATTLEMAP))
		Expect(view.GetAsset().GetUrl()).To(HavePrefix("/assets/scenes/cave/maps/cave.png?v="))
	})

	It("updates the screen when switching variant", func(ctx SpecContext) {
		_, err := handler.Activate(userContext(ctx), connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "cave"}))
		Expect(err).ToNot(HaveOccurred())

		resp, err := handler.SetVariant(userContext(ctx), connect.NewRequest(&scenesv1.SetVariantRequest{VariantId: "dark"}))
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetActive().GetVariantId()).To(Equal("dark"))
		Expect(screenView().GetKind()).To(Equal(screensv1.ViewKind_VIEW_KIND_BLANK))
	})

	It("reports the status of the room's devices", func(ctx SpecContext) {
		_, err := handler.Activate(userContext(ctx), connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "cave"}))
		Expect(err).ToNot(HaveOccurred())

		resp, err := handler.ListDeviceStatuses(userContext(ctx), connect.NewRequest(&scenesv1.ListDeviceStatusesRequest{}))
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetDevices()).To(HaveLen(1))

		tv := resp.Msg.GetDevices()[0]
		Expect(tv.GetDeviceId()).To(Equal("tv"))
		Expect(tv.GetKind()).To(Equal(string(devices.KindScreen)))
		Expect(tv.GetIntegration()).To(Equal(devices.IntegrationScreen))
		Expect(tv.GetTargets()).To(Equal([]string{"table"}))
		Expect(tv.GetState()).To(Equal(scenesv1.DeviceState_DEVICE_STATE_OFFLINE), "instructed, but its screen isn't open")
		Expect(tv.GetError()).To(Equal(screen.ErrNotConnected.Error()))
		Expect(tv.GetLastApply()).ToNot(BeNil())
		Expect(tv.GetLastApplyError()).To(BeEmpty())
	})

	DescribeTable("maps failures to connect codes",
		func(ctx SpecContext, call func(context.Context) error, code connect.Code) {
			Expect(connect.CodeOf(call(userContext(ctx)))).To(Equal(code))
		},
		Entry("unknown scene", func(ctx context.Context) error {
			_, err := handler.Activate(ctx, connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "road"}))

			return err
		}, connect.CodeNotFound),
		Entry("invalid scene id", func(ctx context.Context) error {
			_, err := handler.Activate(ctx, connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "../etc"}))

			return err
		}, connect.CodeInvalidArgument),
		Entry("variant without an active scene", func(ctx context.Context) error {
			_, err := handler.SetVariant(ctx, connect.NewRequest(&scenesv1.SetVariantRequest{VariantId: "dark"}))

			return err
		}, connect.CodeFailedPrecondition),
	)

	It("requires an authenticated user", func(ctx SpecContext) {
		_, err := handler.List(ctx, connect.NewRequest(&scenesv1.ListScenesRequest{}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeUnauthenticated))

		_, err = handler.ListDeviceStatuses(ctx, connect.NewRequest(&scenesv1.ListDeviceStatusesRequest{}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeUnauthenticated))
	})
})

var _ = Describe("SceneServiceHandler adjustments", func() {
	var (
		handler     *grpc.SceneServiceHandler
		userContext func(context.Context) context.Context
	)

	BeforeEach(func(setupCtx SpecContext) {
		db := util_test.CreateDatabase(setupCtx)
		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		room := devices.NewRoom(scenestore.RoomID, "Living room")
		configStore, configDir := util_test.CreateConfigStore(setupCtx, room)
		util_test.WriteRawFile(configDir, "scenes/ritual.yaml", `
version: 1
instructions:
  lights:
    ambient: { on: true, color: "#ffaa55", brightness: 0.6 }
  music:
    music: { action: play, source: "playlist", volume: 0.4 }
  custom:
    fog: { payload: { on: false } }
presets:
  fog:
    - { id: burst, name: Fog burst, payload: { on: true } }
`)
		monitor := appdevices.NewMonitor(configStore, 0)
		sceneService := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configStore,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(configStore, nil),
		})
		_, err = sceneService.SwitchCampaign(setupCtx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		handler = grpc.NewSceneServiceHandler(sceneService, monitor, configStore,
			characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, nil), users.NewService(repositories.NewUserRepository(db), nil), campaigns.NewService(repositories.NewCampaignRepository(db), &appevents.CampaignEvents{}))
		userContext = withUser(util_test.CreateGM())
	})

	activate := func(ctx context.Context) {
		GinkgoHelper()
		_, err := handler.Activate(userContext(ctx), connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "ritual"}))
		Expect(err).ToNot(HaveOccurred())
	}
	adjust := func(ctx context.Context, req *scenesv1.AdjustRequest) (*scenesv1.ActiveScene, error) {
		resp, err := handler.Adjust(userContext(ctx), connect.NewRequest(req))
		if err != nil {
			return nil, err
		}

		return resp.Msg.GetActive(), nil
	}

	It("adjusts lights, music and presets, and drops one of them", func(ctx SpecContext) {
		activate(ctx)

		_, err := adjust(ctx, &scenesv1.AdjustRequest{Adjustment: &scenesv1.AdjustRequest_Light{
			Light: &scenesv1.LightAdjustment{Target: "ambient", Brightness: new(0.1)},
		}})
		Expect(err).ToNot(HaveOccurred())
		_, err = adjust(ctx, &scenesv1.AdjustRequest{Adjustment: &scenesv1.AdjustRequest_Music{
			Music: &scenesv1.MusicAdjustment{Target: "music", Action: new(scenesv1.MusicAction_MUSIC_ACTION_PAUSE)},
		}})
		Expect(err).ToNot(HaveOccurred())
		active, err := adjust(ctx, &scenesv1.AdjustRequest{Adjustment: &scenesv1.AdjustRequest_PresetId{PresetId: "burst"}})
		Expect(err).ToNot(HaveOccurred())

		light := active.GetLights()[0]
		Expect(light.GetBrightness()).To(Equal(0.1))
		Expect(light.GetOn()).To(BeTrue())
		Expect(light.GetColor()).To(Equal("#ffaa55"))
		Expect(light.GetAdjusted()).To(BeTrue())
		Expect(active.GetMusic()[0].GetAction()).To(Equal(scenesv1.MusicAction_MUSIC_ACTION_PAUSE))
		Expect(active.GetMusic()[0].GetVolume()).To(Equal(0.4))
		Expect(active.GetCustom()[0].GetPresets()[0].GetActive()).To(BeTrue())

		resp, err := handler.ClearAdjustment(userContext(ctx), connect.NewRequest(&scenesv1.ClearAdjustmentRequest{
			Kind: scenesv1.TargetKind_TARGET_KIND_LIGHT, Target: "ambient",
		}))
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetActive().GetLights()[0].GetBrightness()).To(Equal(0.6))
		Expect(resp.Msg.GetActive().GetLights()[0].GetAdjusted()).To(BeFalse())
		Expect(resp.Msg.GetActive().GetMusic()[0].GetAdjusted()).To(BeTrue())
	})

	DescribeTable("refuses",
		func(ctx SpecContext, req *scenesv1.AdjustRequest, code connect.Code) {
			activate(ctx)

			_, err := adjust(ctx, req)
			Expect(connect.CodeOf(err)).To(Equal(code))
		},
		Entry("an empty request", &scenesv1.AdjustRequest{}, connect.CodeInvalidArgument),
		Entry("an unknown music action", &scenesv1.AdjustRequest{Adjustment: &scenesv1.AdjustRequest_Music{
			Music: &scenesv1.MusicAdjustment{Target: "music", Action: new(scenesv1.MusicAction_MUSIC_ACTION_UNSPECIFIED)},
		}}, connect.CodeInvalidArgument),
		Entry("an unknown target", &scenesv1.AdjustRequest{Adjustment: &scenesv1.AdjustRequest_Light{
			Light: &scenesv1.LightAdjustment{Target: "cellar", On: new(true)},
		}}, connect.CodeNotFound),
		Entry("an unknown preset", &scenesv1.AdjustRequest{Adjustment: &scenesv1.AdjustRequest_PresetId{PresetId: "nope"}}, connect.CodeNotFound),
	)

	It("needs an active scene", func(ctx SpecContext) {
		_, err := adjust(ctx, &scenesv1.AdjustRequest{Adjustment: &scenesv1.AdjustRequest_PresetId{PresetId: "burst"}})
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeFailedPrecondition))
	})

	It("needs a user", func(ctx SpecContext) {
		_, err := handler.Adjust(ctx, connect.NewRequest(&scenesv1.AdjustRequest{}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeUnauthenticated))

		_, err = handler.ClearAdjustment(ctx, connect.NewRequest(&scenesv1.ClearAdjustmentRequest{}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeUnauthenticated))
	})
})
