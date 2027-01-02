package infrastructure_test

import (
	"context"
	"sync"
	"testing/fstest"
	"time"

	"connectrpc.com/connect"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/users"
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
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

// slowLights is a light bridge that answers when it is told to.
type slowLights struct {
	asked  chan string   // The effect of every instruction, when it arrives
	answer chan struct{} // Lets one instruction finish, all of them once closed

	lock    sync.Mutex
	effects []string // Of the instructions that were carried out
}

func (*slowLights) Integration() string { return devices.IntegrationHue }

func (l *slowLights) Apply(ctx context.Context, _ scenes.Ref, _ string, _ *devices.Device, ins scenes.Instruction) error {
	light, _ := ins.(scenes.LightInstruction)
	l.asked <- light.Effect
	select {
	case <-l.answer:
	case <-ctx.Done():
		return ctx.Err()
	}

	l.lock.Lock()
	defer l.lock.Unlock()
	l.effects = append(l.effects, light.Effect)

	return nil
}

func (l *slowLights) carriedOut() []string {
	l.lock.Lock()
	defer l.lock.Unlock()

	return append([]string{}, l.effects...)
}

var _ = Describe("While a device is slow", func() {
	var (
		sceneHandler   *grpc.SceneServiceHandler
		journalHandler *grpc.JournalServiceHandler
		sceneService   *appscenes.SceneService
		screenManager  *screens.ScreenManager
		lights         *slowLights
		campaign       *models.Campaign
		asGM           func(context.Context) context.Context
		calls          sync.WaitGroup
	)

	// inBackground makes a call that is held up by the light.
	inBackground := func(call func() error) {
		calls.Go(func() {
			defer GinkgoRecover()
			Expect(call()).To(Succeed())
		})
	}
	variant := func(ctx context.Context, id string) error {
		_, err := sceneHandler.SetVariant(asGM(ctx), connect.NewRequest(&scenesv1.SetVariantRequest{VariantId: id}))

		return err
	}

	BeforeEach(func(ctx SpecContext) {
		db := util_test.CreateDatabase(ctx)
		userRepo := repositories.NewUserRepository(db)
		camps := campaigns.NewService(repositories.NewCampaignRepository(db), &appevents.CampaignEvents{})
		gm := util_test.CreateGM()
		Expect(userRepo.Create(ctx, gm)).To(Succeed())
		campaign = &models.Campaign{Name: "Fellowship"}
		Expect(camps.CreateWithUser(ctx, campaign, gm)).To(Succeed())
		asGM = withUser(gm)

		light := func(effect string) scenes.Instructions {
			return scenes.Instructions{Lights: map[string]scenes.LightInstruction{"ambient": {On: true, Effect: effect}}}
		}
		cave := &scenes.Config{
			ID:       "cave",
			Name:     "Cave",
			Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer, Name: "Hero"}},
			Instructions: scenes.Instructions{
				Screens: map[string]scenes.ScreenInstruction{
					"table": {View: scenes.ViewBattleMap, Asset: "maps/cave.png"},
					"wall":  {View: scenes.ViewInfoBoard},
				},
				Lights: light("base").Lights,
			},
			Variants: []scenes.Variant{
				{ID: "night", Name: "Night", Instructions: light("night")},
				{ID: "day", Name: "Day", Instructions: light("day")},
			},
		}
		room := devices.NewRoom(scenestore.RoomID, "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		room.AddDevice(&devices.Device{ID: "wall-tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		room.AddDevice(&devices.Device{ID: "lamp", Kind: devices.KindLight, Integration: devices.IntegrationHue})
		for target, device := range map[string]string{"table": "tv", "wall": "wall-tv", "ambient": "lamp"} {
			Expect(room.Bind(target, device)).To(Succeed())
		}

		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		configStore, _ := util_test.CreateConfigStore(ctx, room, cave)
		assetStore := assets.NewStore(fstest.MapFS{"scenes/cave/maps/cave.png": {Data: []byte("png")}})
		screenManager = screens.NewScreenManager()
		driver := screen.NewDriver(screenManager, assetStore)
		lights = &slowLights{asked: make(chan string, 10), answer: make(chan struct{})}
		bus := appevents.NewEventBus()
		journalService := journals.NewService(repositories.NewJournalRepository(db), userRepo, bus.Journals)
		sceneService = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configStore,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(journalService, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(configStore, []appscenes.BattleMapDriver{driver}, driver, lights),
		})
		bus.Journals.AfterChange.Register(sceneService.Refresh)
		_, err = sceneService.SwitchCampaign(ctx, campaign.ID)
		Expect(err).ToNot(HaveOccurred())

		sceneHandler = grpc.NewSceneServiceHandler(sceneService, appdevices.NewMonitor(configStore, 0), configStore,
			characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, nil), users.NewService(userRepo, nil), camps)
		journalHandler = grpc.NewJournalServiceHandler(journalService, journals.NewAccess(journalService, camps),
			grpc.NewCampaignServiceHandler(camps, users.NewService(userRepo, nil)), assetStore)

		// The light doesn't answer from here on
		inBackground(func() error {
			_, err := sceneHandler.Activate(asGM(context.WithoutCancel(ctx)), connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "cave"}))

			return err
		})
		Eventually(lights.asked).Should(Receive(Equal("base")))
		DeferCleanup(func() {
			close(lights.answer)
			calls.Wait()
		})
	})

	It("shows a moved token", func(ctx SpecContext) {
		// The first move draws the map again, the second one only moves the token
		for _, x := range []float64{1, 2} {
			_, err := sceneService.MoveEntity(ctx, "hero", vectorAt(x))
			Expect(err).ToNot(HaveOccurred())
			Expect(tokenX(screenManager, "tv", "hero")).To(Equal(x))
		}
		Expect(lights.carriedOut()).To(BeEmpty())
	}, NodeTimeout(5*time.Second))

	It("saves a journal entry and shows it on the info boards", func(ctx SpecContext) {
		_, err := journalHandler.CreateEntry(asGM(ctx), connect.NewRequest(&campaignsv1.CreateJournalEntryRequest{CampaignId: campaign.ID, Title: "Clue"}))
		Expect(err).ToNot(HaveOccurred())

		wall, ok := screenManager.Get("wall-tv")
		Expect(ok).To(BeTrue())
		Expect(wall.State().GetView().GetInfoBoard().GetEntry()).To(ConsistOf(HaveField("Title", "Clue")))
		Expect(lights.carriedOut()).To(BeEmpty())
	}, NodeTimeout(5*time.Second))

	It("gives it the instructions of two quick variant switches in order", func(ctx SpecContext) {
		inBackground(func() error { return variant(context.WithoutCancel(ctx), "night") })
		Eventually(sceneService.Active).WithContext(ctx).Should(HaveField("VariantID", "night"))
		inBackground(func() error { return variant(context.WithoutCancel(ctx), "day") })
		Eventually(sceneService.Active).WithContext(ctx).Should(HaveField("VariantID", "day"))

		for _, effect := range []string{"night", "day"} {
			Consistently(lights.asked, "50ms").ShouldNot(Receive(), "one instruction at a time")
			lights.answer <- struct{}{}
			Eventually(lights.asked).WithContext(ctx).Should(Receive(Equal(effect)))
		}
		lights.answer <- struct{}{}
		Eventually(lights.carriedOut).WithContext(ctx).Should(Equal([]string{"base", "night", "day"}))
	}, NodeTimeout(5*time.Second))

	It("still gives it the instruction of a browser that disconnected", func(ctx SpecContext) {
		request, disconnect := context.WithCancel(context.WithoutCancel(ctx))
		inBackground(func() error { return variant(request, "night") })
		Eventually(sceneService.Active).WithContext(ctx).Should(HaveField("VariantID", "night"))
		disconnect()

		lights.answer <- struct{}{}
		Eventually(lights.asked).WithContext(ctx).Should(Receive(Equal("night")))
		lights.answer <- struct{}{}
		Eventually(lights.carriedOut).WithContext(ctx).Should(Equal([]string{"base", "night"}))
	}, NodeTimeout(5*time.Second))
})

func vectorAt(x float64) vectors.Vector2D { return vectors.Vector2D{X: x, Y: 1} }

// tokenX returns where a screen draws the token, on the x axis.
func tokenX(manager *screens.ScreenManager, screenID, entityID string) float64 {
	GinkgoHelper()
	h, ok := manager.Get(screenID)
	Expect(ok).To(BeTrue())
	for _, l := range h.State().GetLayer() {
		for _, e := range l.GetEntity() {
			if e.GetId() == entityID {
				return e.GetPosition().GetX()
			}
		}
	}
	Fail("the screen doesn't draw " + entityID)

	return 0
}
