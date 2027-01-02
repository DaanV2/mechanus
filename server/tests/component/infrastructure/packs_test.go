package infrastructure_test

import (
	"context"
	"os"
	"path/filepath"

	"connectrpc.com/connect"
	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("content packs", func() {
	var (
		handler     *grpc.SceneServiceHandler
		store       *scenestore.ConfigStore
		dir         string
		userContext func(context.Context) context.Context
	)

	BeforeEach(func(setupCtx SpecContext) {
		db := util_test.CreateDatabase(setupCtx)
		store, dir = util_test.CreateConfigStore(setupCtx, nil, &scenes.Config{ID: "cave", Name: "My cave"})
		stateStore, err := scenestore.NewDBStateStore(db)
		Expect(err).ToNot(HaveOccurred())

		monitor := appdevices.NewMonitor(store, 0)
		sceneService := appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    store,
			States:     stateStore,
			Sessions:   util_test.Sessions(stateStore),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(store, nil),
		})
		_, err = sceneService.SwitchCampaign(setupCtx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		handler = grpc.NewSceneServiceHandler(sceneService, monitor, store,
			characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, nil),
			users.NewService(repositories.NewUserRepository(db), nil),
			campaigns.NewService(repositories.NewCampaignRepository(db), &appevents.CampaignEvents{}))
		userContext = withUser(util_test.CreateGM())
	})

	addPack := func(pack string) {
		GinkgoHelper()
		util_test.WriteConfigFile(dir, "packs/"+pack+"/scenes/cave.yaml",
			&scenes.Config{ID: "cave", Name: "Goblin cave"})
	}

	list := func(ctx context.Context) *scenesv1.ListScenesResponse {
		GinkgoHelper()
		resp, err := handler.List(ctx, connect.NewRequest(&scenesv1.ListScenesRequest{}))
		Expect(err).ToNot(HaveOccurred())

		return resp.Msg
	}

	listed := func(ctx context.Context) map[string]string {
		GinkgoHelper()
		result := map[string]string{}
		for _, s := range list(ctx).GetScenes() {
			result[s.GetId()] = s.GetPack()
		}

		return result
	}

	It("lists a pack's scenes while the pack is there, next to mine", func(ctx SpecContext) {
		userCtx := userContext(ctx)
		Expect(listed(userCtx)).To(Equal(map[string]string{"cave": ""}))

		addPack("goblin-caves")
		Expect(listed(userCtx)).To(Equal(map[string]string{"cave": "", "goblin-caves:cave": "goblin-caves"}))

		cfg, err := store.GetSceneConfig(ctx, "goblin-caves:cave")
		Expect(err).ToNot(HaveOccurred())
		Expect(cfg.ID).To(Equal("goblin-caves:cave"))

		Expect(os.RemoveAll(filepath.Join(dir, "packs", "goblin-caves"))).To(Succeed())
		Expect(listed(userCtx)).To(Equal(map[string]string{"cave": ""}))
		_, err = store.GetSceneConfig(ctx, "goblin-caves:cave")
		Expect(err).To(MatchError(scenes.ErrSceneNotFound))
	})

	It("keeps the state of scenes with the same name apart", func(ctx SpecContext) {
		addPack("goblin-caves")
		userCtx := userContext(ctx)

		activate := func(id string) []*scenesv1.Entity {
			GinkgoHelper()
			resp, err := handler.Activate(userCtx, connect.NewRequest(&scenesv1.ActivateSceneRequest{SceneId: id}))
			Expect(err).ToNot(HaveOccurred())
			Expect(resp.Msg.GetActive().GetScene().GetId()).To(Equal(id))

			return resp.Msg.GetActive().GetEntities()
		}

		activate("goblin-caves:cave")
		_, err := handler.SpawnEntity(userCtx, connect.NewRequest(&scenesv1.SpawnEntityRequest{
			EntityId: "goblin", Kind: scenesv1.EntityKind_ENTITY_KIND_ENEMY,
		}))
		Expect(err).ToNot(HaveOccurred())

		Expect(activate("cave")).To(BeEmpty())
		Expect(activate("goblin-caves:cave")).To(HaveLen(1))
	})

	It("reports a pack folder that can't be used", func(ctx SpecContext) {
		addPack("goblin caves")

		resp := list(userContext(ctx))
		Expect(resp.GetScenes()).To(HaveLen(1))
		Expect(resp.GetConfigErrors()).To(HaveLen(1))
		Expect(resp.GetConfigErrors()[0].GetFile()).To(Equal("packs/goblin caves"))
	})

	It("reports a broken scene file of a pack with its path", func(ctx SpecContext) {
		util_test.WriteRawFile(dir, "packs/goblin-caves/scenes/lair.yaml", "version: [")

		errs := list(userContext(ctx)).GetConfigErrors()
		Expect(errs).To(HaveLen(1))
		Expect(errs[0].GetFile()).To(Equal("packs/goblin-caves/scenes/lair.yaml"))
	})

	It("doesn't read a linked scene file of a pack", func(ctx SpecContext) {
		Expect(os.MkdirAll(filepath.Join(dir, "packs", "goblin-caves", "scenes"), 0o750)).To(Succeed())
		if err := os.Symlink(filepath.Join(dir, "scenes", "cave.yaml"),
			filepath.Join(dir, "packs", "goblin-caves", "scenes", "cave.yaml")); err != nil {
			Skip("links can't be made here: " + err.Error())
		}

		Expect(listed(userContext(ctx))).To(Equal(map[string]string{"cave": ""}))
	})

	DescribeTable("refuses ids that are unsafe",
		func(ctx SpecContext, id string) {
			_, err := store.GetSceneConfig(ctx, id)
			Expect(err).To(MatchError(scenestore.ErrInvalidID))
		},
		Entry("a path as pack", "../x:cave"),
		Entry("no pack before the separator", ":cave"),
		Entry("a path as scene", "goblins:../cave"),
		Entry("no scene", "goblins:"),
		Entry("two separators", "a:b:c"),
	)
})
