package assets_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("content packs", func() {
	var (
		dir     string
		store   *assets.Store
		manager *assets.Manager
	)

	write := func(rel, content string) {
		GinkgoHelper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		Expect(os.MkdirAll(filepath.Dir(p), 0o750)).To(Succeed())
		Expect(os.WriteFile(p, []byte(content), 0o600)).To(Succeed())
	}

	link := func(target, rel string) {
		GinkgoHelper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		Expect(os.MkdirAll(filepath.Dir(p), 0o750)).To(Succeed())
		if err := os.Symlink(filepath.Join(dir, filepath.FromSlash(target)), p); err != nil {
			Skip("links can't be made here: " + err.Error())
		}
	}

	get := func(url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		store.ServeHTTP(rec, httptest.NewRequestWithContext(GinkgoT().Context(), http.MethodGet, url, http.NoBody))

		return rec
	}

	// content is what a screen gets for a reference of a scene
	content := func(sceneID, ref string) string {
		GinkgoHelper()
		resolved, err := store.Resolve(sceneID, ref)
		Expect(err).ToNot(HaveOccurred())

		f, err := store.Open(sceneID, ref)
		Expect(err).ToNot(HaveOccurred())
		defer func() { _ = f.Close() }()
		opened, err := io.ReadAll(f)
		Expect(err).ToNot(HaveOccurred())
		Expect(get(resolved.URL).Body.String()).To(Equal(string(opened)))

		return string(opened)
	}

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		store = assets.NewStore(os.DirFS(dir))
		manager = assets.NewManager(dir, store, knownScenes{"cave", "goblins:cave"}, 64)

		write("scenes/cave.yaml", "cave config")
		write("scenes/cave/floor.png", "my floor")
		write("shared/barrel.png", "my barrel")
		write("shared/tree.png", "my tree")
		write("packs/goblins/scenes/cave.yaml", "pack config")
		write("packs/goblins/scenes/cave/floor.png", "pack floor")
		write("packs/goblins/shared/barrel.png", "pack barrel")
		write("packs/orcs/shared/axe.png", "orc axe")
		write("keys/secret.png", "secret")
	})

	DescribeTable("resolves references",
		func(sceneID, ref, expected string) {
			Expect(content(sceneID, ref)).To(Equal(expected))
		},
		Entry("of a pack's scene to its own folder", "goblins:cave", "floor.png", "pack floor"),
		Entry("of my scene to my folder", "cave", "floor.png", "my floor"),
		Entry("shared, to the pack's file first", "goblins:cave", "shared:/barrel.png", "pack barrel"),
		Entry("shared, to my file when the pack has none", "goblins:cave", "shared:/tree.png", "my tree"),
		Entry("of my scene into a pack", "cave", "goblins:shared:/barrel.png", "pack barrel"),
		Entry("of a pack's scene naming its own pack", "goblins:cave", "goblins:shared:/barrel.png", "pack barrel"),
		Entry("of my scene to my shared folder", "cave", "shared:/barrel.png", "my barrel"),
	)

	DescribeTable("refuses references out of a pack",
		func(sceneID, ref string) {
			_, err := store.Resolve(sceneID, ref)
			Expect(err).To(MatchError(assets.ErrInvalidAsset))
			_, err = store.Open(sceneID, ref)
			Expect(err).To(MatchError(assets.ErrInvalidAsset))
		},
		Entry("another pack", "goblins:cave", "orcs:shared:/axe.png"),
		Entry("another pack by path", "goblins:cave", "../../../orcs/shared/axe.png"),
		Entry("the pack's scene files", "goblins:cave", "../cave.yaml"),
		Entry("my files", "goblins:cave", "../../../../shared/tree.png"),
		Entry("out of the shared folder", "goblins:cave", "shared:/../scenes/cave/floor.png"),
		Entry("out of a named pack", "cave", "goblins:shared:/../scenes/cave.yaml"),
		Entry("a pack that can't exist", "../goblins:cave", "floor.png"),
	)

	It("doesn't serve the files of a pack outside its asset folders", func() {
		write("packs/goblins/tokens/goblin.yaml", "token")
		write("packs/bad name/shared/x.png", "x")
		for _, p := range []string{
			"packs/goblins/scenes/cave.yaml",
			"packs/goblins/tokens/goblin.yaml",
			"packs/goblins/barrel.png",
			"packs/bad%20name/shared/x.png",
			"packs/goblins/packs/goblins/shared/barrel.png",
		} {
			Expect(get("/assets/"+p).Code).To(Equal(http.StatusNotFound), p)
		}
	})

	It("doesn't follow links inside a pack", func(ctx SpecContext) {
		link("keys/secret.png", "packs/goblins/shared/stolen.png")
		link("keys", "packs/goblins/shared/all")

		for _, ref := range []string{"shared:/stolen.png", "shared:/all/secret.png"} {
			_, err := store.Resolve("goblins:cave", ref)
			Expect(err).To(MatchError(assets.ErrInvalidAsset), ref)
			_, err = store.Open("goblins:cave", ref)
			Expect(err).To(MatchError(assets.ErrInvalidAsset), ref)
		}
		Expect(get("/assets/packs/goblins/shared/stolen.png").Code).To(Equal(http.StatusNotFound))
		Expect(get("/assets/packs/goblins/shared/all/secret.png").Code).To(Equal(http.StatusNotFound))

		_, err := manager.Save(ctx, "goblins:", "all/new.png", strings.NewReader("new"))
		Expect(err).To(MatchError(assets.ErrInvalidAsset))
		Expect(manager.Delete(ctx, "goblins:", "all/secret.png")).To(MatchError(assets.ErrInvalidAsset))
		Expect(filepath.Join(dir, "keys", "secret.png")).To(BeAnExistingFile())
	})

	It("lists the installed packs", func() {
		write("packs/bad name/shared/x.png", "x")
		write("packs/goblins.zip", "not a pack")

		Expect(manager.Packs()).To(Equal([]string{"goblins", "orcs"}))
	})

	It("manages the shared assets of a pack", func(ctx SpecContext) {
		asset, err := manager.Save(ctx, "goblins:", "props/pot.png", strings.NewReader("pot"))
		Expect(err).ToNot(HaveOccurred())
		Expect(asset.Pack).To(Equal("goblins"))
		Expect(asset.SceneID).To(BeEmpty())
		Expect(asset.Reference).To(Equal("goblins:shared:/props/pot.png"))
		Expect(get(asset.URL).Body.String()).To(Equal("pot"))
		Expect(filepath.Join(dir, "shared", "props")).ToNot(BeADirectory())

		renamed, err := manager.Rename(ctx, "goblins:", "props/pot.png", "pan.png")
		Expect(err).ToNot(HaveOccurred())
		Expect(renamed.Reference).To(Equal("goblins:shared:/pan.png"))

		list, err := manager.List(ctx, "goblins:")
		Expect(err).ToNot(HaveOccurred())
		Expect(list).To(HaveLen(2)) // barrel and pan

		Expect(manager.Delete(ctx, "goblins:", "pan.png")).To(Succeed())
		Expect(filepath.Join(dir, "packs", "goblins", "shared", "pan.png")).ToNot(BeAnExistingFile())
	})

	It("manages the assets of a pack's scene, leaving mine alone", func(ctx SpecContext) {
		asset, err := manager.Save(ctx, "goblins:cave", "wall.png", strings.NewReader("wall"))
		Expect(err).ToNot(HaveOccurred())
		Expect(asset.Pack).To(Equal("goblins"))
		Expect(asset.SceneID).To(Equal("goblins:cave"))
		Expect(asset.Reference).To(Equal("wall.png"))

		Expect(manager.Delete(ctx, "goblins:cave", "floor.png")).To(Succeed())
		Expect(filepath.Join(dir, "packs", "goblins", "scenes", "cave", "floor.png")).ToNot(BeAnExistingFile())
		Expect(filepath.Join(dir, "scenes", "cave", "floor.png")).To(BeAnExistingFile())
	})

	It("doesn't create a pack", func(ctx SpecContext) {
		_, err := manager.Save(ctx, "trolls:", "club.png", strings.NewReader("club"))
		Expect(err).To(MatchError(assets.ErrPackNotFound))
		Expect(filepath.Join(dir, "packs", "trolls")).ToNot(BeADirectory())
	})

	DescribeTable("builds the location of assets",
		func(pack, sceneID, expected string) {
			Expect(assets.Location(pack, sceneID)).To(Equal(expected))
		},
		Entry("my shared folder", "", "", ""),
		Entry("my scene", "", "cave", "cave"),
		Entry("a pack's shared folder", "goblins", "", "goblins:"),
		Entry("a pack's scene", "goblins", "goblins:cave", "goblins:cave"),
	)

	It("refuses a location that doesn't add up", func() {
		for _, c := range [][2]string{{"goblins", "cave"}, {"goblins", "orcs:cave"}, {"..", ""}} {
			_, err := assets.Location(c[0], c[1])
			Expect(err).To(MatchError(assets.ErrInvalidAsset))
		}
	})
})
