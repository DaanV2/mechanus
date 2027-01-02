package infrastructure_test

import (
	"context"
	"errors"
	"testing/fstest"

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
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

// flakyJournal fails to read the journal while broken.
type flakyJournal struct {
	journals.Reader
	broken bool
}

func (j *flakyJournal) VisibleEntries(ctx context.Context, campaignID string) ([]scenes.JournalEntry, error) {
	if j.broken {
		return nil, errors.New("database is gone")
	}

	return j.Reader.VisibleEntries(ctx, campaignID)
}

// countingDriver counts the instructions a screen driver is given.
type countingDriver struct {
	*screen.Driver
	applied int
}

func (d *countingDriver) Apply(ctx context.Context, scene scenes.Ref, target string, device *devices.Device, ins scenes.Instruction) error {
	d.applied++

	return d.Driver.Apply(ctx, scene, target, device, ins)
}

var _ = Describe("Info board", func() {
	const image = "shared:/map.png"

	var (
		sceneHandler    *grpc.SceneServiceHandler
		journalHandler  *grpc.JournalServiceHandler
		screenManager   *screens.ScreenManager
		journal         *flakyJournal
		driver          *countingDriver
		files           fstest.MapFS
		camps           *campaigns.Service
		campaign, other *models.Campaign
		asGM, asPlayer  func(context.Context) context.Context
	)

	BeforeEach(func(ctx SpecContext) {
		db := util_test.CreateDatabase(ctx)
		userRepo := repositories.NewUserRepository(db)
		bus := appevents.NewEventBus()
		camps = campaigns.NewService(repositories.NewCampaignRepository(db), bus.Campaigns)
		gm, player := util_test.CreateGM(), util_test.CreateUser()
		for _, u := range []*models.User{gm, player} {
			Expect(userRepo.Create(ctx, u)).To(Succeed())
		}
		campaign, other = &models.Campaign{Name: "Fellowship"}, &models.Campaign{Name: "Other"}
		Expect(camps.CreateWithUser(ctx, campaign, player)).To(Succeed())
		Expect(camps.CreateWithUser(ctx, other, player)).To(Succeed())
		asGM, asPlayer = withUser(gm), withUser(player)

		board := func(view scenes.ViewKind) scenes.Instructions {
			return scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{"table": {View: view}}}
		}
		scene := &scenes.Config{
			ID: "hall", Name: "Hall",
			Instructions: board(scenes.ViewInfoBoard),
			Variants: []scenes.Variant{
				{ID: "dark", Name: "Dark", Instructions: board(scenes.ViewBlank)},
				{ID: "board", Name: "Board", Instructions: board(scenes.ViewInfoBoard)},
			},
		}
		room := devices.NewRoom(scenestore.RoomID, "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		Expect(room.Bind("table", "tv")).To(Succeed())

		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		configStore, _ := util_test.CreateConfigStore(ctx, room, scene)
		files = fstest.MapFS{"shared/map.png": {Data: []byte("map")}}
		assetStore := assets.NewStore(files)
		screenManager = screens.NewScreenManager()
		driver = &countingDriver{Driver: screen.NewDriver(screenManager, assetStore)}
		journalService := journals.NewService(repositories.NewJournalRepository(db), repositories.NewUserRepository(db), bus.Journals)
		journal = &flakyJournal{Reader: journalService}
		sceneService := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configStore,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(journal, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(configStore, nil, driver),
		})

		bus.Journals.AfterChange.Register(sceneService.Refresh)
		bus.Campaigns.AfterDelete.Register(sceneService.CampaignDeleted)
		_, err = sceneService.SwitchCampaign(ctx, campaign.ID)
		Expect(err).ToNot(HaveOccurred())

		sceneHandler = grpc.NewSceneServiceHandler(sceneService, appdevices.NewMonitor(configStore, 0), configStore,
			characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, nil), users.NewService(userRepo, nil), camps)
		journalHandler = grpc.NewJournalServiceHandler(journalService, journals.NewAccess(journalService, camps),
			grpc.NewCampaignServiceHandler(camps, users.NewService(userRepo, nil)), assetStore)
	})

	entryIn := func(ctx context.Context, campaignID, title string, hidden bool) string {
		GinkgoHelper()
		resp, err := journalHandler.CreateEntry(asGM(ctx), connect.NewRequest(&campaignsv1.CreateJournalEntryRequest{
			CampaignId: campaignID, Title: title, Text: "text of " + title, Image: image, Hidden: hidden,
		}))
		Expect(err).ToNot(HaveOccurred())

		return resp.Msg.GetEntry().GetId()
	}
	entry := func(ctx context.Context, title string, hidden bool) string {
		GinkgoHelper()

		return entryIn(ctx, campaign.ID, title, hidden)
	}
	activate := func(ctx context.Context) {
		GinkgoHelper()
		_, err := sceneHandler.Activate(asGM(ctx), connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "hall"}))
		Expect(err).ToNot(HaveOccurred())
	}
	variant := func(ctx context.Context, id string) {
		GinkgoHelper()
		_, err := sceneHandler.SetVariant(asGM(ctx), connect.NewRequest(&scenesv1.SetVariantRequest{VariantId: id}))
		Expect(err).ToNot(HaveOccurred())
	}
	show := func(ctx context.Context, id string) error {
		_, err := sceneHandler.SetHandout(ctx, connect.NewRequest(&scenesv1.SetHandoutRequest{EntryId: id}))

		return err
	}
	hide := func(ctx context.Context, id string) {
		GinkgoHelper()
		_, err := journalHandler.SetEntryHidden(asGM(ctx), connect.NewRequest(&campaignsv1.SetJournalEntryHiddenRequest{Id: id, Hidden: true}))
		Expect(err).ToNot(HaveOccurred())
	}
	board := func() *screensv1.InfoBoard {
		GinkgoHelper()
		h, ok := screenManager.Get("tv")
		Expect(ok).To(BeTrue(), "the tv should have a screen")

		return h.State().GetView().GetInfoBoard()
	}
	titles := func() []string {
		GinkgoHelper()
		result := make([]string, 0, len(board().GetEntry()))
		for _, e := range board().GetEntry() {
			result = append(result, e.GetTitle())
		}

		return result
	}

	It("lists the visible entries of the campaign being played, and follows the journal", func(ctx SpecContext) {
		entry(ctx, "Quest", false)
		entry(ctx, "Secret", true)
		entryIn(ctx, other.ID, "Elsewhere", false)
		activate(ctx)
		Expect(titles()).To(Equal([]string{"Quest"}))

		id := entry(ctx, "Clue", false)
		Expect(titles()).To(Equal([]string{"Quest", "Clue"}))

		_, err := journalHandler.UpdateEntry(asGM(ctx), connect.NewRequest(&campaignsv1.UpdateJournalEntryRequest{Id: id, Title: "Hint"}))
		Expect(err).ToNot(HaveOccurred())
		Expect(titles()).To(Equal([]string{"Quest", "Hint"}))

		_, err = journalHandler.DeleteEntry(asGM(ctx), connect.NewRequest(&campaignsv1.DeleteJournalEntryRequest{Id: id}))
		Expect(err).ToNot(HaveOccurred())
		Expect(titles()).To(Equal([]string{"Quest"}))
	})

	It("shows the journal of the campaign that is switched to", func(ctx SpecContext) {
		entry(ctx, "Quest", false)
		entryIn(ctx, other.ID, "Elsewhere", false)
		activate(ctx)

		_, err := sceneHandler.SwitchCampaign(asGM(ctx), connect.NewRequest(&scenesv1.SwitchCampaignRequest{CampaignId: other.ID}))
		Expect(err).ToNot(HaveOccurred())
		activate(ctx)
		Expect(titles()).To(Equal([]string{"Elsewhere"}))

		// Back to a campaign with a saved scene, which is restored with its own journal
		_, err = sceneHandler.SwitchCampaign(asGM(ctx), connect.NewRequest(&scenesv1.SwitchCampaignRequest{CampaignId: campaign.ID}))
		Expect(err).ToNot(HaveOccurred())
		Expect(titles()).To(Equal([]string{"Quest"}))
	})

	It("shows the handout the GM picks, and takes it away when it is hidden", func(ctx SpecContext) {
		id := entry(ctx, "Map", false)
		activate(ctx)
		Expect(board().GetHandout()).To(BeNil())

		Expect(show(asGM(ctx), id)).To(Succeed())
		Expect(board().GetHandout().GetTitle()).To(Equal("Map"))
		Expect(board().GetHandout().GetText()).To(Equal("text of Map"))
		Expect(board().GetHandout().GetImage().GetUrl()).To(HavePrefix("/assets/shared/map.png?"))

		hide(ctx, id)
		Expect(board().GetHandout()).To(BeNil())
		Expect(titles()).To(BeEmpty())
	})

	It("clears the handout, and drops the pick on a variant switch", func(ctx SpecContext) {
		id := entry(ctx, "Map", false)
		activate(ctx)
		Expect(show(asGM(ctx), id)).To(Succeed())
		variant(ctx, "board")
		Expect(board().GetHandout()).To(BeNil())

		Expect(show(asGM(ctx), id)).To(Succeed())
		Expect(show(asGM(ctx), "")).To(Succeed())
		Expect(board().GetHandout()).To(BeNil())
	})

	It("refuses a handout that is hidden, unknown or of another campaign, and anyone but a GM", func(ctx SpecContext) {
		visible, hidden := entry(ctx, "Map", false), entry(ctx, "Secret", true)
		elsewhere := entryIn(ctx, other.ID, "Elsewhere", false)
		activate(ctx)

		for _, id := range []string{hidden, elsewhere, "nope"} {
			Expect(connect.CodeOf(show(asGM(ctx), id))).To(Equal(connect.CodeNotFound))
		}
		Expect(connect.CodeOf(show(asPlayer(ctx), visible))).To(Equal(connect.CodePermissionDenied))
		Expect(board().GetHandout()).To(BeNil())
	})

	It("still replaces the board when the image of the handout is gone", func(ctx SpecContext) {
		id := entry(ctx, "Map", false)
		activate(ctx)
		delete(files, "shared/map.png")

		Expect(show(asGM(ctx), id)).To(Succeed())
		Expect(board().GetHandout().GetTitle()).To(Equal("Map"))
		Expect(board().GetHandout().GetImage()).To(BeNil())
	})

	It("empties the board when the journal can't be read, without failing the change", func(ctx SpecContext) {
		id := entry(ctx, "Map", false)
		activate(ctx)
		journal.broken = true

		hide(ctx, id)
		Expect(titles()).To(BeEmpty())
	})

	It("leaves the screens alone for notes, and when no info board shows", func(ctx SpecContext) {
		id := entry(ctx, "Map", false)
		activate(ctx)
		applied := driver.applied

		_, err := journalHandler.CreateNote(asPlayer(ctx), connect.NewRequest(&campaignsv1.CreateJournalNoteRequest{EntryId: id, Text: "note", Shared: true}))
		Expect(err).ToNot(HaveOccurred())
		Expect(driver.applied).To(Equal(applied))

		variant(ctx, "dark")
		applied = driver.applied
		entry(ctx, "Another", false)
		Expect(driver.applied).To(Equal(applied))
	})

	It("empties a board that is showing when its campaign is deleted", func(ctx SpecContext) {
		entry(ctx, "Quest", false)
		activate(ctx)
		Expect(camps.Delete(ctx, campaign.ID)).To(Succeed())

		Expect(titles()).To(BeEmpty())
	})
})
