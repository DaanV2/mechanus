package infrastructure_test

import (
	"connectrpc.com/connect"
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	apptokens "github.com/DaanV2/mechanus/server/application/services/tokens"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	tokensv1 "github.com/DaanV2/mechanus/server/proto/tokens/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var _ = Describe("tokens", func() {
	var (
		store            *scenestore.ConfigStore
		dir              string
		service          *appscenes.SceneService
		characterService *characters.Service
		screenManager    *screens.ScreenManager
		druid            *models.Character
	)

	table := scenes.Instructions{
		Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "shared:/floor.png"}},
	}

	writeFile := func(rel, content string) {
		GinkgoHelper()
		path := filepath.Join(dir, filepath.FromSlash(rel))
		Expect(os.MkdirAll(filepath.Dir(path), 0o750)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
	}
	tokenFile := func(rel, name, asset string) {
		GinkgoHelper()
		writeFile(rel, "version: 1\nname: "+name+"\nlooks:\n  - { name: normal, asset: \""+asset+"\" }\n")
	}

	BeforeEach(func(ctx SpecContext) {
		db := util_test.CreateDatabase(ctx)
		bus := appevents.NewEventBus()
		characterService = characters.NewService(repositories.NewCharacterRepository(db), bus.Characters, nil)
		druid = &models.Character{Name: "Robin", CampaignID: "campaign"}
		Expect(characterService.Create(ctx, druid)).To(Succeed())

		room := devices.NewRoom(scenestore.RoomID, "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())
		store, dir = util_test.CreateConfigStore(ctx, room)

		for _, name := range []string{"floor", "goblin", "innkeeper", "druid", "bear"} {
			writeFile("shared/"+name+".png", name)
		}
		writeFile("packs/caves/shared/goblin.png", "cave goblin")

		screenManager = screens.NewScreenManager()
		driver := screen.NewDriver(screenManager, assets.NewStore(os.DirFS(dir)))
		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		service = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    store,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, characterService, nil, nil),
			Dispatcher: appscenes.NewDispatcher(store, nil, driver),
		})
		bus.Characters.AfterTokenChange.Register(service.CharacterTokenChanged)
		_, err = service.SwitchCampaign(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
	})

	// writeScene writes a scene with a plain image as battle map, entities are drawn once they are moved onto it.
	writeScene := func(rel string, cfg *scenes.Config) {
		GinkgoHelper()
		cfg.Instructions = table
		util_test.WriteConfigFile(dir, rel, cfg)
	}
	enemy := func(id, token string) scenes.Entity {
		return scenes.Entity{ID: id, Kind: scenes.EntityEnemy, Token: token}
	}

	// images returns the image each drawn entity has, empty for a placeholder.
	images := func() map[string]string {
		GinkgoHelper()
		h, ok := screenManager.Get("tv")
		Expect(ok).To(BeTrue())
		result := map[string]string{}
		for _, l := range h.State().GetLayer() {
			for _, e := range l.GetEntity() {
				result[e.GetId()] = imagePath(e)
			}
		}

		return result
	}
	// drawn activates the scene, moves the entities onto the map and returns their images.
	drawn := func(ctx context.Context, sceneID string, ids ...string) map[string]string {
		GinkgoHelper()
		_, err := service.Activate(ctx, sceneID, "")
		Expect(err).ToNot(HaveOccurred())
		for _, id := range ids {
			_, err := service.MoveEntity(ctx, id, position)
			Expect(err).ToNot(HaveOccurred())
		}
		// Leaving and returning draws the whole map again
		_, err = service.SwitchCampaign(ctx, "elsewhere")
		Expect(err).ToNot(HaveOccurred())
		_, err = service.SwitchCampaign(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())

		return images()
	}

	It("previews an unsaved scene with shared and character tokens", func(ctx SpecContext) {
		tokenFile("tokens/goblin.yaml", "Goblin", "shared:/goblin.png")
		Expect(characterService.SetLooks(ctx, druid.ID, []scenes.Look{{Name: "normal", Asset: "shared:/druid.png"}})).To(Succeed())
		cfg := &scenes.Config{ID: "new", Name: "New", Instructions: table, Entities: []scenes.Entity{
			enemy("a", "goblin"), {ID: "b", Kind: scenes.EntityPlayer, CharacterToken: druid.ID},
		}}

		_, ins, err := service.Preview(ctx, cfg, "")
		Expect(err).ToNot(HaveOccurred())
		art := map[string]string{}
		for _, e := range ins.Screens["table"].Entities {
			Expect(e.Art).ToNot(BeNil(), e.ID)
			art[e.ID] = e.Art.Asset
		}
		Expect(art).To(Equal(map[string]string{"a": "shared:/goblin.png", "b": "shared:/druid.png"}))
	})

	It("draws shared tokens from nested folders and a scene's own tokens", func(ctx SpecContext) {
		tokenFile("tokens/monsters/goblins/goblin.yaml", "Goblin", "shared:/goblin.png")
		writeScene("scenes/inn.yaml", &scenes.Config{
			ID: "inn", Name: "Inn",
			Tokens:   []scenes.Token{{ID: "innkeeper", Name: "Innkeeper", Looks: []scenes.Look{{Name: "normal", Asset: "shared:/innkeeper.png"}}}},
			Entities: []scenes.Entity{enemy("a", "monsters/goblins/goblin"), enemy("b", "innkeeper"), enemy("c", "goblin")},
		})

		Expect(drawn(ctx, "inn", "a", "b", "c")).To(Equal(map[string]string{
			"a": "/assets/shared/goblin.png",
			"b": "/assets/shared/innkeeper.png",
			"c": "",
		}))
	})

	It("means a pack's own token by a plain id in the pack's files", func(ctx SpecContext) {
		tokenFile("tokens/goblin.yaml", "Goblin", "shared:/goblin.png")
		tokenFile("packs/caves/tokens/goblin.yaml", "Cave goblin", "shared:/goblin.png")
		writeScene("packs/caves/scenes/lair.yaml", &scenes.Config{ID: "lair", Name: "Lair", Entities: []scenes.Entity{enemy("a", "goblin")}})
		writeScene("scenes/inn.yaml", &scenes.Config{ID: "inn", Name: "Inn", Entities: []scenes.Entity{enemy("a", "goblin"), enemy("b", "caves:goblin")}})

		Expect(drawn(ctx, "caves:lair", "a")).To(Equal(map[string]string{"a": "/assets/packs/caves/shared/goblin.png"}))
		Expect(drawn(ctx, "inn", "a", "b")).To(Equal(map[string]string{
			"a": "/assets/shared/goblin.png",
			"b": "/assets/packs/caves/shared/goblin.png",
		}))

		Expect(os.RemoveAll(filepath.Join(dir, "packs", "caves"))).To(Succeed())
		_, err := service.SwitchCampaign(ctx, "elsewhere")
		Expect(err).ToNot(HaveOccurred())
		_, err = service.SwitchCampaign(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		Expect(images()).To(Equal(map[string]string{"a": "/assets/shared/goblin.png", "b": ""}))
	})

	DescribeTable("reports a token file that can't be used",
		func(ctx SpecContext, files map[string]string, message string) {
			for rel, content := range files {
				writeFile(rel, content)
			}
			_, err := store.ListSceneConfigs(ctx)
			Expect(err).ToNot(HaveOccurred())
			Expect(store.Errors()).To(HaveLen(1))
			Expect(store.Errors()[0].Message).To(ContainSubstring(message))
		},
		Entry("two files with one id", map[string]string{
			"tokens/a/goblin.yaml": "version: 1\nname: A\nlooks: [{name: n, asset: 'shared:/goblin.png'}]",
			"tokens/a/goblin.yml":  "version: 1\nname: B\nlooks: [{name: n, asset: 'shared:/goblin.png'}]",
		}, "more than one file"),
		Entry("a folder name that can't be in an id", map[string]string{
			"tokens/my goblins/goblin.yaml": "version: 1\nname: A\nlooks: [{name: n, asset: 'shared:/goblin.png'}]",
		}, "use letters"),
		Entry("no looks", map[string]string{"tokens/goblin.yaml": "version: 1\nname: A"}, "no looks"),
		Entry("art of a scene", map[string]string{
			"tokens/goblin.yaml": "version: 1\nname: A\nlooks: [{name: n, asset: tokens/goblin.png}]",
		}, "shared:/"),
		Entry("art of another pack", map[string]string{
			"packs/caves/tokens/goblin.yaml": "version: 1\nname: A\nlooks: [{name: n, asset: 'mines:shared:/goblin.png'}]",
		}, "another pack"),
	)

	It("keeps tokens with the same file name in different folders apart", func(ctx SpecContext) {
		tokenFile("tokens/monsters/guard.yaml", "Monster guard", "shared:/goblin.png")
		tokenFile("tokens/people/guard.yaml", "Town guard", "shared:/innkeeper.png")
		tokenFile("packs/caves/tokens/monsters/guard.yaml", "Cave guard", "shared:/goblin.png")
		writeScene("scenes/inn.yaml", &scenes.Config{ID: "inn", Name: "Inn", Entities: []scenes.Entity{
			enemy("a", "monsters/guard"), enemy("b", "people/guard"), enemy("c", "caves:monsters/guard"),
		}})

		Expect(drawn(ctx, "inn", "a", "b", "c")).To(Equal(map[string]string{
			"a": "/assets/shared/goblin.png",
			"b": "/assets/shared/innkeeper.png",
			"c": "/assets/packs/caves/shared/goblin.png",
		}))
		Expect(store.Errors()).To(BeEmpty())
	})

	It("refuses a scene of a pack that uses another pack's token", func(ctx SpecContext) {
		writeScene("packs/caves/scenes/lair.yaml", &scenes.Config{ID: "lair", Name: "Lair", Entities: []scenes.Entity{enemy("a", "mines:goblin")}})

		_, err := store.GetSceneConfig(ctx, "caves:lair")
		Expect(err).To(MatchError(ContainSubstring("another pack")))
	})

	It("draws a character's token and follows changes of it", func(ctx SpecContext) {
		Expect(characterService.SetLooks(ctx, druid.ID, []scenes.Look{{Name: "normal", Asset: "shared:/druid.png"}})).To(Succeed())
		writeScene("scenes/inn.yaml", &scenes.Config{ID: "inn", Name: "Inn", Entities: []scenes.Entity{
			{ID: "robin", Kind: scenes.EntityPlayer, CharacterToken: druid.ID},
		}})
		Expect(drawn(ctx, "inn", "robin")).To(Equal(map[string]string{"robin": "/assets/shared/druid.png"}))

		Expect(characterService.SetLooks(ctx, druid.ID, []scenes.Look{{Name: "bear", Asset: "shared:/bear.png"}})).To(Succeed())
		Expect(images()).To(Equal(map[string]string{"robin": "/assets/shared/bear.png"}))

		Expect(characterService.Delete(ctx, druid.ID)).To(Succeed())
		Expect(images()).To(Equal(map[string]string{"robin": ""}))
	})

	It("places a character once, with its token and controlled by its player", func(ctx SpecContext) {
		Expect(characterService.SetLooks(ctx, druid.ID, []scenes.Look{{Name: "normal", Asset: "shared:/druid.png"}})).To(Succeed())
		writeScene("scenes/inn.yaml", &scenes.Config{ID: "inn", Name: "Inn"})
		drawn(ctx, "inn")
		id := scenes.CharacterEntityID(druid.ID)
		place := func() error {
			_, err := service.PlaceCharacter(ctx, druid.ID, "alice", druid.Name, position)

			return err
		}

		Expect(place()).To(Succeed())
		Expect(images()).To(Equal(map[string]string{id: "/assets/shared/druid.png"}))
		_, err := service.MoveControlledEntity(ctx, "tv", "alice", id, vectors.Vector2D{X: 3, Y: 3})
		Expect(err).ToNot(HaveOccurred())
		Expect(place()).To(MatchError(scenes.ErrCharacterPlaced))

		_, err = service.RemoveEntity(ctx, id)
		Expect(err).ToNot(HaveOccurred())
		Expect(images()).To(BeEmpty())
		Expect(place()).To(Succeed())
		Expect(images()).To(HaveKey(id))
	})

	It("places a character without a token as a placeholder, and not one an entity is linked to", func(ctx SpecContext) {
		writeScene("scenes/inn.yaml", &scenes.Config{ID: "inn", Name: "Inn", Entities: []scenes.Entity{enemy("guard", "")}})
		drawn(ctx, "inn")

		_, err := service.PlaceCharacter(ctx, druid.ID, "alice", druid.Name, position)
		Expect(err).ToNot(HaveOccurred())
		Expect(images()).To(HaveKeyWithValue(scenes.CharacterEntityID(druid.ID), ""))

		other := &models.Character{Name: "Sam", CampaignID: "campaign"}
		Expect(characterService.Create(ctx, other)).To(Succeed())
		_, err = service.SetEntityCharacter(ctx, "guard", other.ID, "bob")
		Expect(err).ToNot(HaveOccurred())
		_, err = service.PlaceCharacter(ctx, other.ID, "bob", other.Name, position)
		Expect(err).To(MatchError(scenes.ErrCharacterPlaced))
	})

	It("keeps the look of an entity that is linked to a character", func(ctx SpecContext) {
		Expect(characterService.SetLooks(ctx, druid.ID, []scenes.Look{{Name: "normal", Asset: "shared:/druid.png"}})).To(Succeed())
		tokenFile("tokens/goblin.yaml", "Goblin", "shared:/goblin.png")
		writeScene("scenes/inn.yaml", &scenes.Config{ID: "inn", Name: "Inn", Entities: []scenes.Entity{enemy("guard", "goblin")}})
		Expect(drawn(ctx, "inn", "guard")).To(HaveKeyWithValue("guard", "/assets/shared/goblin.png"))

		_, err := service.SetEntityCharacter(ctx, "guard", druid.ID, "alice")
		Expect(err).ToNot(HaveOccurred())
		Expect(images()).To(HaveKeyWithValue("guard", "/assets/shared/goblin.png"))
	})
})

var position = vectors.Vector2D{X: 2, Y: 2}

// imagePath returns the path of the image a token is drawn with, without the content hash.
func imagePath(e *screensv1.Entity) string {
	u := e.GetAsset().GetUrl()
	for i := range u {
		if u[i] == '?' {
			return u[:i]
		}
	}

	return u
}

var _ = Describe("shared tokens edited in the app", func() {
	var (
		dir   string
		store *scenestore.ConfigStore
		token func(id string) *scenes.Token
	)

	BeforeEach(func(ctx SpecContext) {
		dir = GinkgoT().TempDir()
		store = scenestore.NewConfigStore(dir, scenestore.RoomID)
		token = func(id string) *scenes.Token {
			return &scenes.Token{ID: id, Name: "Goblin", Looks: []scenes.Look{
				{Name: "normal", Asset: "shared:/goblin.png", Size: &vectors.Vector2D{X: 2, Y: 2}},
			}}
		}
	})

	list := func(ctx context.Context) []string {
		GinkgoHelper()
		tokens, err := store.ListTokens(ctx)
		Expect(err).ToNot(HaveOccurred())
		refs := make([]string, 0, len(tokens))
		for i := range tokens {
			refs = append(refs, tokens[i].Ref)
		}

		return refs
	}

	It("creates, changes and deletes the file of a token", func(ctx SpecContext) {
		Expect(store.SaveToken(ctx, token("monsters/goblin"), true)).To(Succeed())
		Expect(filepath.Join(dir, "tokens", "monsters", "goblin.yaml")).To(BeAnExistingFile())
		Expect(list(ctx)).To(Equal([]string{"monsters/goblin"}))

		changed := token("monsters/goblin")
		changed.Name = "Big goblin"
		Expect(store.SaveToken(ctx, changed, false)).To(Succeed())
		tokens, err := store.ListTokens(ctx)
		Expect(err).ToNot(HaveOccurred())
		Expect(tokens[0].Token).To(Equal(*changed))

		Expect(store.DeleteToken(ctx, "monsters/goblin")).To(Succeed())
		Expect(list(ctx)).To(BeEmpty())
		Expect(store.DeleteToken(ctx, "monsters/goblin")).To(MatchError(scenes.ErrTokenNotFound))
	})

	It("refuses to create over an existing token, or to change a missing one", func(ctx SpecContext) {
		Expect(store.SaveToken(ctx, token("goblin"), false)).To(MatchError(scenes.ErrTokenNotFound))
		Expect(store.SaveToken(ctx, token("goblin"), true)).To(Succeed())
		other := token("goblin")
		other.Name = "Other"
		Expect(store.SaveToken(ctx, other, true)).To(MatchError(scenes.ErrTokenExists))
		tokens, err := store.ListTokens(ctx)
		Expect(err).ToNot(HaveOccurred())
		Expect(tokens[0].Token.Name).To(Equal("Goblin"))
	})

	It("is only for a GM, with images that exist", func(ctx SpecContext) {
		util_test.WriteRawFile(dir, "shared/goblin.png", "png")
		handler := grpc.NewTokenServiceHandler(apptokens.NewService(store, assets.NewStore(os.DirFS(dir))))
		gm := util_test.CreateGM()
		gm.ID = "gm"
		player := util_test.CreateGM()
		player.ID, player.Roles = "player", []string{roles.User.String()}
		save := func(who *models.User, asset string) error {
			_, err := handler.Save(withUser(who)(ctx), connect.NewRequest(&tokensv1.SaveTokenRequest{
				Id: "goblin", Name: "Goblin", Create: true,
				Looks: []*campaignsv1.TokenLook{{Name: "normal", Asset: asset}},
			}))

			return err
		}

		Expect(connect.CodeOf(save(player, "shared:/goblin.png"))).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(save(gm, "shared:/missing.png"))).To(Equal(connect.CodeInvalidArgument))
		Expect(list(ctx)).To(BeEmpty())
		Expect(save(gm, "shared:/goblin.png")).To(Succeed())
		Expect(connect.CodeOf(save(gm, "shared:/goblin.png"))).To(Equal(connect.CodeAlreadyExists))

		_, err := handler.List(withUser(player)(ctx), connect.NewRequest(&tokensv1.ListTokensRequest{}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		_, err = handler.Delete(withUser(player)(ctx), connect.NewRequest(&tokensv1.DeleteTokenRequest{Id: "goblin"}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		Expect(list(ctx)).To(Equal([]string{"goblin"}))
	})

	It("leaves the tokens of packs alone", func(ctx SpecContext) {
		util_test.WriteRawFile(dir, "packs/caves/tokens/boss.yaml",
			"version: 1\nname: Boss\nlooks:\n  - { name: normal, asset: \"shared:/boss.png\" }\n")
		Expect(list(ctx)).To(Equal([]string{"caves:boss"}))
		Expect(store.DeleteToken(ctx, "caves:boss")).To(MatchError(scenes.ErrTokenNotFound))
		Expect(store.SaveToken(ctx, token("caves:boss"), false)).To(MatchError(scenes.ErrInvalidToken))
	})

	DescribeTable("refuses a token that would end up outside the tokens folder",
		func(ctx SpecContext, id string) {
			Expect(store.SaveToken(ctx, token(id), true)).To(MatchError(scenes.ErrInvalidToken))
		},
		Entry("parent folder", "../goblin"),
		Entry("absolute", "/goblin"),
		Entry("backslashes", `..\goblin`),
		Entry("empty folder", "monsters//goblin"),
	)
})
