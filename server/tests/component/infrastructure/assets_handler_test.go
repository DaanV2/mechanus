package infrastructure_test

import (
	"context"
	"os"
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
	)

	BeforeEach(func(setupCtx SpecContext) {
		configStore, dir := util_test.CreateConfigStore(setupCtx, nil, &scenes.Config{ID: "cave"})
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
