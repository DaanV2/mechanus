package infrastructure_test

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

type brokenStatuses struct{}

func (brokenStatuses) Statuses(context.Context) ([]devices.Status, error) {
	return nil, errors.New("room is gone")
}

func haveLevel(level string) OmegaMatcher { return HaveKeyWithValue("level", level) }

var _ = Describe("Logging a failed scene call", func() {
	var (
		handler *grpc.SceneServiceHandler
		asUser  func(context.Context) context.Context
	)

	BeforeEach(func(setupCtx SpecContext) {
		db := util_test.CreateDatabase(setupCtx)
		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())
		configStore, _ := util_test.CreateConfigStore(setupCtx, devices.NewRoom(scenestore.RoomID, "Living room"))
		service := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configStore,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(configStore, nil),
		})
		_, err = service.SwitchCampaign(setupCtx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		handler = grpc.NewSceneServiceHandler(service, brokenStatuses{}, configStore,
			characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, nil), users.NewService(repositories.NewUserRepository(db), nil), campaigns.NewService(repositories.NewCampaignRepository(db), &appevents.CampaignEvents{}))
		asUser = withUser(util_test.CreateGM())
	})

	interceptor := &grpc.LoggingInterceptor{}

	DescribeTable("adds the ids to a refused change, at the level of its code",
		func(specCtx SpecContext, call func(context.Context) error) {
			ctx, logs := util_test.CaptureLogs(asUser(specCtx))

			Expect(connect.CodeOf(call(ctx))).To(Equal(connect.CodeFailedPrecondition))

			Expect(logs.Lines()).To(ConsistOf(
				And(haveLevel("info"), HaveKeyWithValue("entityId", "goblin")),
				haveLevel("info"),
			))
		},
		Entry("hide", func(ctx context.Context) error {
			return util_test.Call(ctx, handler.SetEntityHidden,
				connect.NewRequest(&scenesv1.SetEntityHiddenRequest{EntityId: "goblin", Hidden: true}), interceptor)
		}),
		Entry("spawn", func(ctx context.Context) error {
			return util_test.Call(ctx, handler.SpawnEntity, connect.NewRequest(&scenesv1.SpawnEntityRequest{
				EntityId: "goblin", Name: "Goblin", Kind: scenesv1.EntityKind_ENTITY_KIND_ENEMY,
			}), interceptor)
		}),
		Entry("remove", func(ctx context.Context) error {
			return util_test.Call(ctx, handler.RemoveEntity,
				connect.NewRequest(&scenesv1.RemoveEntityRequest{EntityId: "goblin"}), interceptor)
		}),
		Entry("move", func(ctx context.Context) error {
			return util_test.Call(ctx, handler.MoveEntity, connect.NewRequest(&scenesv1.MoveEntityRequest{
				EntityId: "goblin", Position: &scenesv1.Position{X: 1, Y: 2},
			}), interceptor)
		}),
	)

	It("adds the group to a refused layer change, at the level of its code", func(specCtx SpecContext) {
		ctx, logs := util_test.CaptureLogs(asUser(specCtx))
		req := connect.NewRequest(&scenesv1.SetLayerGroupVisibleRequest{Group: "roof"})

		err := util_test.Call(ctx, handler.SetLayerGroupVisible, req, interceptor)

		Expect(connect.CodeOf(err)).To(Equal(connect.CodeFailedPrecondition))
		Expect(logs.Lines()).To(ConsistOf(
			And(haveLevel("info"), HaveKeyWithValue("group", "roof")),
			haveLevel("info"),
		))
	})

	It("logs device statuses that can't be read once", func(specCtx SpecContext) {
		ctx, logs := util_test.CaptureLogs(asUser(specCtx))

		err := util_test.Call(ctx, handler.ListDeviceStatuses, connect.NewRequest(&scenesv1.ListDeviceStatusesRequest{}), interceptor)

		Expect(connect.CodeOf(err)).To(Equal(connect.CodeInternal))
		Expect(logs.Lines()).To(ConsistOf(haveLevel("error")))
	})
})

var _ = Describe("Logging a failed campaign call", func() {
	var (
		handler *grpc.CampaignServiceHandler
		asUser  func(context.Context) context.Context
		drop    func(ctx context.Context, model any)
	)

	BeforeEach(func(setupCtx SpecContext) {
		db := util_test.CreateDatabase(setupCtx)
		userRepo := repositories.NewUserRepository(db)
		handler = grpc.NewCampaignServiceHandler(
			campaigns.NewService(repositories.NewCampaignRepository(db), &appevents.CampaignEvents{}),
			users.NewService(userRepo, nil),
		)
		user := util_test.CreateUser()
		Expect(userRepo.Create(setupCtx, user)).To(Succeed())
		asUser = withUser(user)
		drop = func(ctx context.Context, model any) {
			Expect(db.WithContext(ctx).Migrator().DropTable(model)).To(Succeed())
		}
	})

	It("logs a failed list once", func(specCtx SpecContext) {
		ctx, logs := util_test.CaptureLogs(asUser(specCtx))
		drop(ctx, &models.Campaign{})

		err := util_test.Call(ctx, handler.List, connect.NewRequest(&campaignsv1.ListCampaignsRequest{}), &grpc.LoggingInterceptor{})

		Expect(connect.CodeOf(err)).To(Equal(connect.CodeInternal))
		Expect(logs.Lines()).To(ConsistOf(haveLevel("error")))
	})

	It("keeps the cause of a create that is answered as permission denied", func(specCtx SpecContext) {
		ctx, logs := util_test.CaptureLogs(asUser(specCtx))
		drop(ctx, &models.User{})
		req := connect.NewRequest(&campaignsv1.CreateCampaignRequest{Name: "Curse"})

		err := util_test.Call(ctx, handler.Create, req, &grpc.LoggingInterceptor{})

		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		Expect(logs.Lines()).To(ConsistOf(haveLevel("error"), haveLevel("info")))
	})
})
