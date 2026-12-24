package infrastructure_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	assetsv1 "github.com/DaanV2/mechanus/server/proto/assets/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("AssetServiceHandler", func() {
	var (
		handler     *grpc.AssetServiceHandler
		manager     *assets.Manager
		userContext func(context.Context) context.Context
		dir         string
	)

	BeforeEach(func(setupCtx SpecContext) {
		configStore, configDir := util_test.CreateConfigStore(setupCtx, nil, &scenes.Config{ID: "cave"})
		dir = configDir
		manager = assets.NewManager(dir, assets.NewStore(os.DirFS(dir)), configStore, 1024)
		handler = grpc.NewAssetServiceHandler(manager)
		userContext = withUser(util_test.CreateGM())
	})

	upload := func(ctx context.Context, sceneID, p string) {
		GinkgoHelper()
		_, err := manager.Save(ctx, sceneID, p, strings.NewReader(p))
		Expect(err).ToNot(HaveOccurred())
	}

	list := func(ctx context.Context, sceneID string) *assetsv1.ListAssetsResponse {
		GinkgoHelper()
		resp, err := handler.List(ctx, connect.NewRequest(&assetsv1.ListAssetsRequest{SceneId: sceneID}))
		Expect(err).ToNot(HaveOccurred())

		return resp.Msg
	}

	rename := func(ctx context.Context, sceneID, from, to string) error {
		_, err := handler.Rename(ctx, connect.NewRequest(&assetsv1.RenameAssetRequest{SceneId: sceneID, Path: from, NewPath: to}))

		return err
	}

	remove := func(ctx context.Context, sceneID, p string) error {
		_, err := handler.Delete(ctx, connect.NewRequest(&assetsv1.DeleteAssetRequest{SceneId: sceneID, Path: p}))

		return err
	}

	It("manages the shared assets of a content pack", func(ctx SpecContext) {
		util_test.WriteRawFile(dir, "packs/goblins/shared/barrel.png", "barrel")
		upload(ctx, "", "tree.png")
		userCtx := userContext(ctx)

		resp, err := handler.List(userCtx, connect.NewRequest(&assetsv1.ListAssetsRequest{Pack: "goblins"}))
		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Msg.GetPacks()).To(Equal([]string{"goblins"}))
		Expect(resp.Msg.GetAssets()).To(HaveLen(1))
		Expect(resp.Msg.GetAssets()[0].GetPack()).To(Equal("goblins"))
		Expect(resp.Msg.GetAssets()[0].GetReference()).To(Equal("goblins:shared:/barrel.png"))

		_, err = handler.Rename(userCtx, connect.NewRequest(&assetsv1.RenameAssetRequest{Pack: "goblins", Path: "barrel.png", NewPath: "cask.png"}))
		Expect(err).ToNot(HaveOccurred())
		_, err = handler.Delete(userCtx, connect.NewRequest(&assetsv1.DeleteAssetRequest{Pack: "goblins", Path: "cask.png"}))
		Expect(err).ToNot(HaveOccurred())
		Expect(filepath.Join(dir, "packs", "goblins", "shared", "cask.png")).ToNot(BeAnExistingFile())
		Expect(list(userCtx, "").GetAssets()).To(HaveLen(1))

		_, err = handler.List(userCtx, connect.NewRequest(&assetsv1.ListAssetsRequest{Pack: "trolls"}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound))
	})

	It("lists the battle map files, to pick from", func(ctx SpecContext) {
		util_test.WriteRawFile(dir, "scenes/cave/maps/b.map.json", "{}")
		util_test.WriteRawFile(dir, "shared/a.map.json", "{}")
		userCtx := userContext(ctx)

		Expect(list(userCtx, "cave").GetBattleMaps()).To(Equal([]string{"maps/b.map.json"}))
		Expect(list(userCtx, "cave").GetAssets()).To(BeEmpty())
		Expect(list(userCtx, "").GetBattleMaps()).To(Equal([]string{"shared:/a.map.json"}))
	})

	It("lists, renames and deletes assets", func(ctx SpecContext) {
		upload(ctx, "cave", "maps/cave.webp")
		userCtx := userContext(ctx)

		resp := list(userCtx, "cave")
		Expect(resp.GetMaxUploadSize()).To(BeNumerically("==", 1024))
		Expect(resp.GetAssets()).To(HaveLen(1))
		asset := resp.GetAssets()[0]
		Expect(asset.GetSceneId()).To(Equal("cave"))
		Expect(asset.GetPath()).To(Equal("maps/cave.webp"))
		Expect(asset.GetReference()).To(Equal("maps/cave.webp"))
		Expect(asset.GetUrl()).To(HavePrefix("/assets/scenes/cave/maps/cave.webp?v="))
		Expect(asset.GetMediaType()).To(Equal("image/webp"))
		Expect(asset.GetSize()).To(BeNumerically(">", 0))
		Expect(asset.GetModifiedAt().IsValid()).To(BeTrue())

		Expect(rename(userCtx, "cave", "maps/cave.webp", "maps/grotto.webp")).To(Succeed())
		Expect(list(userCtx, "cave").GetAssets()[0].GetPath()).To(Equal("maps/grotto.webp"))

		Expect(remove(userCtx, "cave", "maps/grotto.webp")).To(Succeed())
		Expect(list(userCtx, "cave").GetAssets()).To(BeEmpty())
	})

	DescribeTable("answers what went wrong",
		func(ctx SpecContext, call func(context.Context) error, code connect.Code) {
			upload(ctx, "", "a.png")
			upload(ctx, "", "b.png")

			Expect(connect.CodeOf(call(userContext(ctx)))).To(Equal(code))
		},
		Entry("unknown scene", func(ctx context.Context) error { return remove(ctx, "castle", "a.png") }, connect.CodeNotFound),
		Entry("missing asset", func(ctx context.Context) error { return remove(ctx, "", "gone.png") }, connect.CodeNotFound),
		Entry("path traversal", func(ctx context.Context) error { return remove(ctx, "", "../scenes/cave.yaml") }, connect.CodeInvalidArgument),
		Entry("path traversal in the new path", func(ctx context.Context) error { return rename(ctx, "", "a.png", `..\rooms\room.png`) }, connect.CodeInvalidArgument),
		Entry("path traversal in the scene id", func(ctx context.Context) error { return remove(ctx, "../rooms", "a.png") }, connect.CodeInvalidArgument),
		Entry("unsupported type", func(ctx context.Context) error { return rename(ctx, "", "a.png", "a.html") }, connect.CodeInvalidArgument),
		Entry("name in use", func(ctx context.Context) error { return rename(ctx, "", "a.png", "b.png") }, connect.CodeAlreadyExists),
	)

	It("needs a logged in user", func(ctx SpecContext) {
		upload(ctx, "", "a.png")

		_, err := handler.List(ctx, connect.NewRequest(&assetsv1.ListAssetsRequest{}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeUnauthenticated))
		Expect(connect.CodeOf(rename(ctx, "", "a.png", "b.png"))).To(Equal(connect.CodeUnauthenticated))
		Expect(connect.CodeOf(remove(ctx, "", "a.png"))).To(Equal(connect.CodeUnauthenticated))

		viewer := util_test.CreateUser()
		viewer.Roles = []string{"viewer"}
		viewerCtx := withUser(viewer)(ctx)
		_, err = handler.List(viewerCtx, connect.NewRequest(&assetsv1.ListAssetsRequest{}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(remove(viewerCtx, "", "a.png"))).To(Equal(connect.CodePermissionDenied))

		playerCtx := withUser(util_test.CreateUser())(ctx)
		_, err = handler.List(playerCtx, connect.NewRequest(&assetsv1.ListAssetsRequest{}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(rename(playerCtx, "", "a.png", "b.png"))).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(remove(playerCtx, "", "a.png"))).To(Equal(connect.CodePermissionDenied))

		Expect(list(userContext(ctx), "").GetAssets()).To(HaveLen(1))
	})
})
