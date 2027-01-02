package infrastructure_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing/fstest"
	"time"

	"connectrpc.com/connect"
	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/authoring"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/protobuf/encoding/protojson"
)

var _ = Describe("AuthoringServiceHandler", func() {
	var (
		handler       *grpc.AuthoringServiceHandler
		sceneService  *appscenes.SceneService
		screenManager *screens.ScreenManager
		configStore   *scenestore.ConfigStore
		configDir     string
		gm            func(context.Context) context.Context
		cave          *scenes.Config
		room          *devices.Room
	)

	BeforeEach(func(setupCtx SpecContext) {
		// Every field an authored file can have, so a save can't lose one
		cave = &scenes.Config{
			ID: "cave", Name: "Cave", Description: "Dark", DefaultVariant: "dark",
			Entities: []scenes.Entity{
				{ID: "bat", Kind: scenes.EntityEnemy, Name: "Bat", Hidden: true, Token: "bat"},
				{ID: "hero", Kind: scenes.EntityPlayer, CharacterToken: "char-1"},
			},
			Tokens: []scenes.Token{{ID: "bat", Name: "Bat", Looks: []scenes.Look{{Name: "normal", Asset: "maps/cave.png", Size: &vectors.Vector2D{X: 2, Y: 2}}}}},
			Instructions: scenes.Instructions{
				Screens: map[string]scenes.ScreenInstruction{"table": {
					View: scenes.ViewBattleMap, Asset: "maps/cave.png", Component: "x", Handout: "h",
					Params:   map[string]string{"a": "true"},
					Overlays: []scenes.Overlay{{Kind: scenes.OverlayCustom, Component: "clock", Params: map[string]string{"x": "1"}}},
				}},
				Lights: map[string]scenes.LightInstruction{"ambient": {On: true, Color: "#112233", Brightness: 0.5, Effect: "candle", Fade: 2 * time.Second}},
				Music:  map[string]scenes.MusicInstruction{"music": {Action: scenes.MusicPlay, Source: "spotify:x", Volume: 0.25, Shuffle: true, Loop: true, CrossFade: time.Second}},
				Custom: map[string]scenes.CustomInstruction{"fog": {Payload: json.RawMessage(`{"on":true,"big":9007199254740001}`)}},
			},
			Variants: []scenes.Variant{{
				ID: "dark", Name: "Dark", Tags: map[string]string{"time": "night"},
				Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBlank}}},
			}},
			Presets: map[string][]scenes.Preset{"fog": {{ID: "burst", Name: "Burst", Payload: json.RawMessage(`[1,"2"]`)}}},
		}

		room = devices.NewRoom(scenestore.RoomID, "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Name: "TV", Kind: devices.KindScreen, Integration: devices.IntegrationScreen, PlayerAccess: true, Config: map[string]string{"k": "v"}})
		Expect(room.Bind("table", "tv")).To(Succeed())

		db := util_test.CreateDatabase(setupCtx)
		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		configStore, configDir = util_test.CreateConfigStore(setupCtx, room, cave)
		assetStore := assets.NewStore(fstest.MapFS{"scenes/cave/maps/cave.png": {Data: []byte("png")}})
		screenManager = screens.NewScreenManager()
		driver := screen.NewDriver(screenManager, assetStore)
		sceneService = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configStore,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(configStore, nil, driver),
		})
		handler = grpc.NewAuthoringServiceHandler(authoring.NewService(configStore, sceneService), sceneService, driver)
		gm = withUser(util_test.CreateGM())
	})

	read := func(ctx context.Context, id string) (*scenesv1.GetSceneConfigResponse, error) {
		resp, err := handler.GetSceneConfig(gm(ctx), connect.NewRequest(&scenesv1.GetSceneConfigRequest{SceneId: id}))
		if err != nil {
			return nil, err
		}

		return resp.Msg, nil
	}
	save := func(ctx context.Context, cfg *scenesv1.SceneConfig, revision string) (*scenesv1.SaveSceneConfigResponse, error) {
		resp, err := handler.SaveSceneConfig(gm(ctx), connect.NewRequest(&scenesv1.SaveSceneConfigRequest{Config: cfg, Revision: revision}))
		if err != nil {
			return nil, err
		}

		return resp.Msg, nil
	}

	remove := func(ctx context.Context, id, revision string) error {
		_, err := handler.DeleteSceneConfig(gm(ctx), connect.NewRequest(&scenesv1.DeleteSceneConfigRequest{SceneId: id, Revision: revision}))

		return err
	}

	DescribeTable("refuses users without the gm role",
		func(ctx SpecContext, call func(context.Context) error) {
			Expect(connect.CodeOf(call(withUser(util_test.CreateUser())(ctx)))).To(Equal(connect.CodePermissionDenied))
		},
		Entry("get scene", func(ctx context.Context) error {
			_, err := handler.GetSceneConfig(ctx, connect.NewRequest(&scenesv1.GetSceneConfigRequest{SceneId: "cave"}))

			return err
		}),
		Entry("save scene", func(ctx context.Context) error {
			_, err := handler.SaveSceneConfig(ctx, connect.NewRequest(&scenesv1.SaveSceneConfigRequest{}))

			return err
		}),
		Entry("get room", func(ctx context.Context) error {
			_, err := handler.GetRoomConfig(ctx, connect.NewRequest(&scenesv1.GetRoomConfigRequest{}))

			return err
		}),
		Entry("save room", func(ctx context.Context) error {
			_, err := handler.SaveRoomConfig(ctx, connect.NewRequest(&scenesv1.SaveRoomConfigRequest{}))

			return err
		}),
		Entry("delete scene", func(ctx context.Context) error {
			_, err := handler.DeleteSceneConfig(ctx, connect.NewRequest(&scenesv1.DeleteSceneConfigRequest{SceneId: "cave"}))

			return err
		}),
		Entry("preview", func(ctx context.Context) error {
			_, err := handler.PreviewScene(ctx, connect.NewRequest(&scenesv1.PreviewSceneRequest{}))

			return err
		}),
	)

	It("keeps every field of a scene through a read and a save", func(ctx SpecContext) {
		before, err := configStore.GetSceneConfig(ctx, "cave")
		Expect(err).ToNot(HaveOccurred())
		// The loader writes payload keys in a fixed order, otherwise the file holds what was written
		cave.Instructions.Custom["fog"] = scenes.CustomInstruction{Payload: json.RawMessage(`{"big":9007199254740001,"on":true}`)}
		Expect(before).To(Equal(cave))

		got, err := read(ctx, "cave")
		Expect(err).ToNot(HaveOccurred())

		_, err = save(ctx, got.GetConfig(), got.GetRevision())
		Expect(err).ToNot(HaveOccurred())

		saved, err := configStore.GetSceneConfig(ctx, "cave")
		Expect(err).ToNot(HaveOccurred())
		Expect(saved).To(Equal(before))
	})

	It("adds a variant that can then be activated", func(ctx SpecContext) {
		got, err := read(ctx, "cave")
		Expect(err).ToNot(HaveOccurred())
		cfg := got.GetConfig()
		cfg.Variants = append(cfg.Variants, &scenesv1.VariantConfig{Id: "night", Name: "Night"})

		next, err := save(ctx, cfg, got.GetRevision())
		Expect(err).ToNot(HaveOccurred())
		Expect(next.GetRevision()).ToNot(Equal(got.GetRevision()))

		_, err = sceneService.SwitchCampaign(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		_, err = sceneService.Activate(ctx, "cave", "night")
		Expect(err).ToNot(HaveOccurred())
	})

	It("creates a new scene as a yaml file", func(ctx SpecContext) {
		_, err := save(ctx, &scenesv1.SceneConfig{Id: "tavern", Name: "Tavern"}, "")
		Expect(err).ToNot(HaveOccurred())

		data, err := os.ReadFile(filepath.Join(configDir, "scenes", "tavern.yaml")) //nolint:gosec // below a temporary folder
		Expect(err).ToNot(HaveOccurred())
		Expect(string(data)).To(HavePrefix("version: 1\nid: tavern\n"))
		Expect(os.ReadDir(filepath.Join(configDir, "scenes"))).To(HaveLen(2), "no temporary files are left")
	})

	It("does not overwrite a file that was edited by hand", func(ctx SpecContext) {
		got, err := read(ctx, "cave")
		Expect(err).ToNot(HaveOccurred())
		util_test.WriteRawFile(configDir, "scenes/cave.yaml", "version: 1\nname: By hand\n")

		_, err = save(ctx, got.GetConfig(), got.GetRevision())

		Expect(connect.CodeOf(err)).To(Equal(connect.CodeAborted))
		saved, err := configStore.GetSceneConfig(ctx, "cave")
		Expect(err).ToNot(HaveOccurred())
		Expect(saved.Name).To(Equal("By hand"))
	})

	DescribeTable("refuses to save",
		func(ctx SpecContext, cfg *scenesv1.SceneConfig, code connect.Code) {
			_, err := save(ctx, cfg, "")

			Expect(connect.CodeOf(err)).To(Equal(code))
		},
		Entry("over an existing scene", &scenesv1.SceneConfig{Id: "cave"}, connect.CodeAlreadyExists),
		Entry("an ID that differs only in capitals", &scenesv1.SceneConfig{Id: "Cave"}, connect.CodeAlreadyExists),
		Entry("a scene of a pack", &scenesv1.SceneConfig{Id: "pack:cave"}, connect.CodeFailedPrecondition),
		Entry("outside the folder", &scenesv1.SceneConfig{Id: "../cave"}, connect.CodeInvalidArgument),
		Entry("a reserved file name", &scenesv1.SceneConfig{Id: "CON"}, connect.CodeInvalidArgument),
		Entry("an unknown default variant", &scenesv1.SceneConfig{Id: "new", DefaultVariant: "nope"}, connect.CodeInvalidArgument),
		Entry("a payload that isn't JSON", &scenesv1.SceneConfig{Id: "new", Instructions: &scenesv1.InstructionsConfig{
			Custom: map[string]*scenesv1.CustomConfig{"fog": {PayloadJson: "{"}},
		}}, connect.CodeInvalidArgument),
	)

	DescribeTable("saves a payload so the file can be loaded again",
		func(ctx SpecContext, payload, loaded string) {
			_, err := save(ctx, &scenesv1.SceneConfig{Id: "new", Instructions: &scenesv1.InstructionsConfig{
				Custom: map[string]*scenesv1.CustomConfig{"fog": {PayloadJson: payload}},
			}}, "")
			Expect(err).ToNot(HaveOccurred())

			saved, err := configStore.GetSceneConfig(ctx, "new")
			Expect(err).ToNot(HaveOccurred())
			Expect(string(saved.Instructions.Custom["fog"].Payload)).To(MatchJSON(loaded))
		},
		Entry("a key used twice", `{"a":1,"a":2}`, `{"a":2}`),
		Entry("an escaped surrogate pair", `{"t":"\ud83d\ude00"}`, `{"t":"😀"}`),
		Entry("control and line separator characters", `{"t":"a\u2028b\u007f\u0085c\n"}`, `{"t":"a\u2028b\u007f\u0085c\n"}`),
		Entry("strings that look like other YAML values", `{"a":"yes","b":"001","c":"null","d":"2026-01-01","<<":"x"}`, `{"a":"yes","b":"001","c":"null","d":"2026-01-01","<<":"x"}`),
		Entry("numbers in exponent notation", `[1E3,-0.5e-2,12]`, `[1E3,-0.5e-2,12]`),
	)

	It("saves the room, which is used from then on", func(ctx SpecContext) {
		got, err := handler.GetRoomConfig(gm(ctx), connect.NewRequest(&scenesv1.GetRoomConfigRequest{}))
		Expect(err).ToNot(HaveOccurred())
		_, err = configStore.CurrentRoom(ctx)
		Expect(err).ToNot(HaveOccurred())
		msg := got.Msg.GetRoom()
		msg.Devices["lamp"] = &scenesv1.DeviceConfig{Id: "lamp", Kind: "light", Integration: "mqtt"}
		msg.Bindings["ambient"] = &scenesv1.DeviceList{DeviceIds: []string{"lamp"}}
		msg.Devices["table"] = &scenesv1.DeviceConfig{Id: "table", Kind: "screen", Integration: "screen", Touch: "control", TouchRole: "gm"}

		_, err = handler.SaveRoomConfig(gm(ctx), connect.NewRequest(&scenesv1.SaveRoomConfigRequest{Room: msg, Revision: got.Msg.GetRevision()}))
		Expect(err).ToNot(HaveOccurred())

		current, err := configStore.CurrentRoom(ctx)
		Expect(err).ToNot(HaveOccurred())
		Expect(current.DevicesFor("ambient", devices.KindLight)).To(HaveLen(1))
		Expect(current.Devices["tv"]).To(Equal(room.Devices["tv"]))

		again, err := handler.GetRoomConfig(gm(ctx), connect.NewRequest(&scenesv1.GetRoomConfigRequest{}))
		Expect(err).ToNot(HaveOccurred())
		Expect(again.Msg.GetRoom().GetDevices()["table"].GetTouch()).To(Equal("control"), "the editor keeps the touch settings")
		Expect(again.Msg.GetRoom().GetDevices()["table"].GetTouchRole()).To(Equal("gm"))
	})

	It("does not let a broken room file be replaced", func(ctx SpecContext) {
		util_test.WriteRawFile(configDir, "rooms/room.json", "{")

		_, err := handler.GetRoomConfig(gm(ctx), connect.NewRequest(&scenesv1.GetRoomConfigRequest{}))

		Expect(connect.CodeOf(err)).To(Equal(connect.CodeFailedPrecondition))
	})

	It("previews an unsaved variant without instructing a device", func(ctx SpecContext) {
		got, err := read(ctx, "cave")
		Expect(err).ToNot(HaveOccurred())
		cfg := got.GetConfig()
		cfg.Entities[0].Hidden = false
		cfg.Variants = append(cfg.Variants, &scenesv1.VariantConfig{Id: "storm", Instructions: &scenesv1.InstructionsConfig{
			Lights: map[string]*scenesv1.LightConfig{"ambient": {On: true, Color: "#000001"}},
		}})

		resp, err := handler.PreviewScene(gm(ctx), connect.NewRequest(&scenesv1.PreviewSceneRequest{Config: cfg, VariantId: "storm"}))

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetVariantId()).To(Equal("storm"))
		Expect(resp.Msg.GetInstructions().GetLights()["ambient"].GetColor()).To(Equal("#000001"))
		Expect(resp.Msg.GetScreens()).To(HaveLen(1))
		Expect(resp.Msg.GetScreens()[0].GetState().GetView().GetKind()).To(Equal(screensv1.ViewKind_VIEW_KIND_BATTLEMAP))
		// The browser asks for JSON, which refuses values the binary form lets through
		Expect(protojson.Marshal(resp.Msg)).ToNot(BeEmpty())
		_, exists := screenManager.Get("tv")
		Expect(exists).To(BeFalse(), "the tv is not instructed")
		Expect(sceneService.Snapshot(ctx).Scene).To(BeNil())
	})

	It("deletes a scene, which is no longer listed", func(ctx SpecContext) {
		current, err := read(ctx, "cave")
		Expect(err).ToNot(HaveOccurred())

		Expect(remove(ctx, "cave", current.GetRevision())).To(Succeed())

		Expect(configStore.ListSceneConfigs(ctx)).To(BeEmpty())
		Expect(connect.CodeOf(remove(ctx, "cave", current.GetRevision()))).To(Equal(connect.CodeNotFound))
	})

	It("does not delete the scene being played", func(ctx SpecContext) {
		current, err := read(ctx, "cave")
		Expect(err).ToNot(HaveOccurred())
		Expect(sceneService.SwitchCampaign(ctx, "c1")).Error().ToNot(HaveOccurred())
		Expect(sceneService.Activate(ctx, "cave", "")).Error().ToNot(HaveOccurred())

		Expect(connect.CodeOf(remove(ctx, "cave", current.GetRevision()))).To(Equal(connect.CodeFailedPrecondition))

		Expect(configStore.ListSceneConfigs(ctx)).To(HaveLen(1))
	})

	DescribeTable("refuses to delete",
		func(ctx SpecContext, id, revision string, code connect.Code) {
			Expect(connect.CodeOf(remove(ctx, id, revision))).To(Equal(code))

			Expect(configStore.ListSceneConfigs(ctx)).To(HaveLen(1))
		},
		Entry("a file that changed", "cave", "stale", connect.CodeAborted),
		Entry("without a revision", "cave", "", connect.CodeAborted),
		Entry("a scene of a pack", "pack:cave", "", connect.CodeFailedPrecondition),
		Entry("outside the folder", "../cave", "", connect.CodeInvalidArgument),
	)

	It("loads a file that still has the removed campaign_id", func(ctx SpecContext) {
		Expect(os.WriteFile(filepath.Join(configDir, "scenes", "old.yaml"), []byte("version: 1\ncampaign_id: abc\nname: Old\n"), 0o600)).To(Succeed())

		cfg, err := configStore.GetSceneConfig(ctx, "old")

		Expect(err).ToNot(HaveOccurred())
		Expect(cfg.Name).To(Equal("Old"))
	})

	It("reports a screen that can't be built", func(ctx SpecContext) {
		resp, err := handler.PreviewScene(gm(ctx), connect.NewRequest(&scenesv1.PreviewSceneRequest{Config: &scenesv1.SceneConfig{
			Id: "cave", Instructions: &scenesv1.InstructionsConfig{
				Screens: map[string]*scenesv1.ScreenConfig{"wall": {View: "scenery", Asset: "gone.png"}},
			},
		}}))

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetScreens()[0].GetError()).ToNot(BeEmpty())
	})
})
