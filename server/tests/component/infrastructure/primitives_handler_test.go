package infrastructure_test

import (
	"context"
	"testing/fstest"

	"connectrpc.com/connect"
	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/application/services/primitives"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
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

var _ = Describe("PrimitiveServiceHandler", func() {
	var (
		handler       *grpc.PrimitiveServiceHandler
		sceneService  *appscenes.SceneService
		screenManager *screens.ScreenManager
		gm, player    func(context.Context) context.Context
		hp, ac, mood  string // Bar IDs, by visibility: owner, gm, everyone
		poisoned      string
		campaignID    string
	)

	BeforeEach(func(ctx SpecContext) {
		db := util_test.CreateDatabase(ctx)
		cave := func(id string) *scenes.Config {
			return &scenes.Config{
				ID: id, Name: id,
				Entities: []scenes.Entity{
					{ID: "hero", Kind: scenes.EntityPlayer, Name: "Hero"},
					{ID: "troll", Kind: scenes.EntityEnemy, Name: "Troll"},
				},
				Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{
					"table": {View: scenes.ViewBattleMap, Asset: "maps/cave.png"},
					"wall":  {View: scenes.ViewBlank, Overlays: []scenes.Overlay{{Kind: scenes.OverlayEntities}}},
				}},
			}
		}
		room := devices.NewRoom(scenestore.RoomID, "Living room")
		room.AddDevice(&devices.Device{ID: "wall", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("wall", "wall")).To(Succeed())

		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		configStore, _ := util_test.CreateConfigStore(ctx, room, cave("cave"), cave("keep"))
		screenManager = screens.NewScreenManager()
		driver := screen.NewDriver(screenManager, assets.NewStore(fstest.MapFS{}))

		bus := appevents.NewEventBus()
		campaignService := campaigns.NewService(repositories.NewCampaignRepository(db), bus.Campaigns)
		characterService := characters.NewService(repositories.NewCharacterRepository(db), bus.Characters, nil)
		sceneService = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configStore,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     bus.Scenes,
			Composer:   appscenes.NewComposer(nil, nil, nil, campaignService, characterService),
			Dispatcher: appscenes.NewDispatcher(configStore, []appscenes.BattleMapDriver{driver}, driver),
		})
		bus.Characters.AfterValuesChange.Register(sceneService.CharacterValuesChanged)
		bus.Campaigns.AfterUpdate.Register(sceneService.Refresh)
		handler = grpc.NewPrimitiveServiceHandler(primitives.NewService(sceneService, characterService, campaignService))

		campaign := &models.Campaign{Name: "Campaign"}
		Expect(campaignService.Create(ctx, campaign)).To(Succeed())
		campaignID = campaign.ID
		_, err = sceneService.SwitchCampaign(ctx, campaignID)
		Expect(err).ToNot(HaveOccurred())
		_, err = sceneService.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())

		user := util_test.CreateUser()
		gm, player = withUser(util_test.CreateGM()), withUser(user)
		character := &models.Character{Name: "Hero", CampaignID: campaignID, OwnerID: user.ID}
		Expect(characterService.Create(ctx, character)).To(Succeed())
		_, err = sceneService.SetEntityCharacter(ctx, "hero", character.ID, user.ID)
		Expect(err).ToNot(HaveOccurred())

		saved, err := handler.SetDefinitions(gm(ctx), connect.NewRequest(&scenesv1.SetDefinitionsRequest{CampaignId: campaignID, Definitions: &scenesv1.Definitions{
			Bars: []*scenesv1.BarDefinition{
				{Name: "HP", Visibility: scenesv1.BarVisibility_BAR_VISIBILITY_OWNER},
				{Name: "AC", Visibility: scenesv1.BarVisibility_BAR_VISIBILITY_GM},
				{Name: "Mood", Visibility: scenesv1.BarVisibility_BAR_VISIBILITY_EVERYONE},
			},
			Conditions: []*scenesv1.ConditionDefinition{{Name: "Poisoned", Icon: "poison"}},
		}}))
		Expect(err).ToNot(HaveOccurred())
		bars := saved.Msg.GetDefinitions().GetBars()
		hp, ac, mood = bars[0].GetId(), bars[1].GetId(), bars[2].GetId()
		poisoned = saved.Msg.GetDefinitions().GetConditions()[0].GetId()
	})

	setBar := func(ctx context.Context, as func(context.Context) context.Context, entity, bar string, current int32) error {
		_, err := handler.SetBar(as(ctx), connect.NewRequest(&scenesv1.SetBarRequest{EntityId: entity, BarId: bar, Value: &scenesv1.BarValue{Current: current, Max: 10}}))

		return err
	}
	list := func(ctx context.Context, as func(context.Context) context.Context) map[string]*scenesv1.EntityValues {
		GinkgoHelper()
		resp, err := handler.ListEntityValues(as(ctx), connect.NewRequest(&scenesv1.ListEntityValuesRequest{}))
		Expect(err).ToNot(HaveOccurred())
		result := map[string]*scenesv1.EntityValues{}
		for _, e := range resp.Msg.GetEntities() {
			result[e.GetEntityId()] = e
		}

		return result
	}
	currents := func(e *scenesv1.EntityValues) map[string]int32 {
		result := map[string]int32{}
		for _, b := range e.GetBars() {
			result[b.GetBarId()] = b.GetValue().GetCurrent()
		}

		return result
	}
	roster := func(id string) *screensv1.Entity {
		GinkgoHelper()
		h, ok := screenManager.Get("wall")
		Expect(ok).To(BeTrue())
		for _, e := range h.State().GetView().GetRoster() {
			if e.GetId() == id {
				return e
			}
		}
		Fail("no entity " + id)

		return nil
	}

	It("shows a player only the entities they control, without the GM's bars", func(ctx SpecContext) {
		Expect(setBar(ctx, gm, "hero", hp, 7)).To(Succeed())
		Expect(setBar(ctx, gm, "hero", ac, 15)).To(Succeed())
		Expect(setBar(ctx, gm, "troll", hp, 30)).To(Succeed())

		seen := list(ctx, player)
		Expect(seen).To(HaveLen(1))
		Expect(currents(seen["hero"])).To(Equal(map[string]int32{hp: 7}))

		all := list(ctx, gm)
		Expect(currents(all["hero"])).To(Equal(map[string]int32{hp: 7, ac: 15}))
		Expect(currents(all["troll"])).To(Equal(map[string]int32{hp: 30}))
	})

	It("does not name the GM's bars to a player", func(ctx SpecContext) {
		resp, err := handler.ListEntityValues(player(ctx), connect.NewRequest(&scenesv1.ListEntityValuesRequest{}))
		Expect(err).ToNot(HaveOccurred())

		Expect(resp.Msg.GetDefinitions().GetBars()).To(HaveExactElements(HaveField("Id", hp), HaveField("Id", mood)))
	})

	It("lets a player change their own entity, but no other and no GM bar", func(ctx SpecContext) {
		Expect(setBar(ctx, player, "hero", hp, 3)).To(Succeed())
		Expect(connect.CodeOf(setBar(ctx, player, "troll", hp, 1))).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(setBar(ctx, player, "nobody", hp, 1))).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(setBar(ctx, player, "hero", ac, 1))).To(Equal(connect.CodeNotFound))
		_, err := handler.SetCondition(player(ctx), connect.NewRequest(&scenesv1.SetConditionRequest{EntityId: "troll", ConditionId: poisoned, Rounds: new(int32(1))}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
	})

	It("lets a player change values while movement is locked", func(ctx SpecContext) {
		_, err := sceneService.SetMovementLock(ctx, true)
		Expect(err).ToNot(HaveOccurred())

		Expect(setBar(ctx, player, "hero", hp, 3)).To(Succeed())
	})

	It("puts only what everyone may see on the screens", func(ctx SpecContext) {
		Expect(setBar(ctx, gm, "hero", hp, 7)).To(Succeed())
		Expect(setBar(ctx, gm, "troll", mood, 2)).To(Succeed())
		_, err := handler.SetCondition(gm(ctx), connect.NewRequest(&scenesv1.SetConditionRequest{EntityId: "hero", ConditionId: poisoned, Rounds: new(int32(2))}))
		Expect(err).ToNot(HaveOccurred())

		Expect(roster("hero").GetBar()).To(BeEmpty())
		Expect(roster("hero").GetCondition()).To(HaveExactElements(HaveField("Name", "Poisoned")))
		Expect(roster("troll").GetBar()).To(HaveExactElements(HaveField("Current", int32(2))))
	})

	It("removes a condition after its rounds, on characters and other entities", func(ctx SpecContext) {
		for _, id := range []string{"hero", "troll"} {
			_, err := handler.SetCondition(gm(ctx), connect.NewRequest(&scenesv1.SetConditionRequest{EntityId: id, ConditionId: poisoned, Rounds: new(int32(2))}))
			Expect(err).ToNot(HaveOccurred())
		}
		next := func() {
			GinkgoHelper()
			_, err := handler.NextRound(gm(ctx), connect.NewRequest(&scenesv1.NextRoundRequest{}))
			Expect(err).ToNot(HaveOccurred())
		}

		next()
		Expect(list(ctx, gm)["hero"].GetConditions()).To(HaveExactElements(HaveField("Rounds", int32(1))))
		Expect(roster("troll").GetCondition()).To(HaveExactElements(HaveField("Rounds", int32(1))))

		next()
		Expect(list(ctx, gm)["hero"].GetConditions()).To(BeEmpty())
		Expect(list(ctx, gm)["troll"].GetConditions()).To(BeEmpty())
		Expect(roster("hero").GetCondition()).To(BeEmpty())
	})

	It("keeps the values of a character in the next scene, not those of other entities", func(ctx SpecContext) {
		Expect(setBar(ctx, gm, "hero", hp, 2)).To(Succeed())
		Expect(setBar(ctx, gm, "troll", hp, 5)).To(Succeed())
		_, _, entities := sceneService.Playing()
		characterID := entities[0].CharacterID

		_, err := sceneService.Activate(ctx, "keep", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = sceneService.SetEntityCharacter(ctx, "hero", characterID, "")
		Expect(err).ToNot(HaveOccurred())

		Expect(currents(list(ctx, gm)["hero"])).To(Equal(map[string]int32{hp: 2}))
		Expect(list(ctx, gm)["troll"].GetBars()).To(BeEmpty())
	})

	It("drops the values of a deleted bar", func(ctx SpecContext) {
		Expect(setBar(ctx, gm, "troll", mood, 2)).To(Succeed())

		_, err := handler.SetDefinitions(gm(ctx), connect.NewRequest(&scenesv1.SetDefinitionsRequest{CampaignId: campaignID, Definitions: &scenesv1.Definitions{}}))
		Expect(err).ToNot(HaveOccurred())

		Expect(list(ctx, gm)["troll"].GetBars()).To(BeEmpty())
		Expect(roster("troll").GetBar()).To(BeEmpty())
	})

	It("keeps definitions and rounds to GMs", func(ctx SpecContext) {
		_, err := handler.SetDefinitions(player(ctx), connect.NewRequest(&scenesv1.SetDefinitionsRequest{CampaignId: campaignID}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		_, err = handler.NextRound(player(ctx), connect.NewRequest(&scenesv1.NextRoundRequest{}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
	})
})
