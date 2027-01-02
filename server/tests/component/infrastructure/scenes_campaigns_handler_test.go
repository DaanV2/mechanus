package infrastructure_test

import (
	"context"

	"connectrpc.com/connect"
	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SceneServiceHandler campaigns", func() {
	var (
		handler     *grpc.SceneServiceHandler
		camps       *campaigns.Service
		userContext func(context.Context) context.Context
		campaign    *models.Campaign
	)

	BeforeEach(func(setupCtx SpecContext) {
		db := util_test.CreateDatabase(setupCtx)
		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		configStore, _ := util_test.CreateConfigStore(setupCtx, devices.NewRoom(scenestore.RoomID, "Living room"), &scenes.Config{ID: "cave"})
		sceneService := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configStore,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(configStore, nil),
		})
		bus := appevents.NewEventBus()
		camps = campaigns.NewService(repositories.NewCampaignRepository(db), bus.Campaigns)
		bus.Campaigns.AfterDelete.Register(sceneService.CampaignDeleted)
		handler = grpc.NewSceneServiceHandler(sceneService, appdevices.NewMonitor(configStore, 0), configStore,
			characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, nil),
			users.NewService(repositories.NewUserRepository(db), nil), camps)
		userContext = withUser(util_test.CreateGM())
		campaign = &models.Campaign{Name: "Fellowship"}
		Expect(camps.Create(setupCtx, campaign)).To(Succeed())
	})

	switchTo := func(ctx context.Context, id string) (*connect.Response[scenesv1.SwitchCampaignResponse], error) {
		return handler.SwitchCampaign(ctx, connect.NewRequest(&scenesv1.SwitchCampaignRequest{CampaignId: id}))
	}
	activate := func(ctx context.Context) error {
		_, err := handler.Activate(ctx, connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: "cave"}))

		return err
	}
	current := func(ctx context.Context) string {
		GinkgoHelper()
		resp, err := handler.GetActive(ctx, connect.NewRequest(&scenesv1.GetActiveSceneRequest{}))
		Expect(err).ToNot(HaveOccurred())

		return resp.Msg.GetCampaignId()
	}

	It("refuses users without the gm role", func(ctx SpecContext) {
		_, err := switchTo(withUser(util_test.CreateUser())(ctx), campaign.ID)

		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
	})

	It("refuses no campaign and an unknown one", func(specCtx SpecContext) {
		ctx := userContext(specCtx)

		_, err := switchTo(ctx, " ")
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument))
		_, err = switchTo(ctx, "nope")
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound))
		Expect(current(ctx)).To(BeEmpty())
	})

	It("activates scenes only once a campaign is selected", func(specCtx SpecContext) {
		ctx := userContext(specCtx)
		Expect(connect.CodeOf(activate(ctx))).To(Equal(connect.CodeFailedPrecondition))

		_, err := switchTo(ctx, campaign.ID)
		Expect(err).ToNot(HaveOccurred())

		Expect(current(ctx)).To(Equal(campaign.ID))
		Expect(activate(ctx)).To(Succeed())
	})

	It("selects no campaign once the current one is deleted", func(specCtx SpecContext) {
		ctx := userContext(specCtx)
		_, err := switchTo(ctx, campaign.ID)
		Expect(err).ToNot(HaveOccurred())

		Expect(camps.Delete(ctx, campaign.ID)).To(Succeed())

		Expect(current(ctx)).To(BeEmpty())
		Expect(connect.CodeOf(activate(ctx))).To(Equal(connect.CodeFailedPrecondition))
	})
})
