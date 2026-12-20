package assets_test

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing/iotest"
	"time"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// knownScenes is a scene lookup that has the given scenes.
type knownScenes []string

func (k knownScenes) GetSceneConfig(_ context.Context, sceneID string) (*scenes.Config, error) {
	for _, id := range k {
		if id == sceneID {
			return &scenes.Config{ID: id}, nil
		}
	}

	return nil, fmt.Errorf("%q: %w", sceneID, scenes.ErrSceneNotFound)
}

var _ = Describe("Manager", func() {
	const maxSize = 64

	var (
		base    string // Holds the config dir, and files outside it that must stay untouched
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

	// files returns every file below the base folder with its content, to see that nothing changed
	files := func() map[string]string {
		GinkgoHelper()
		result := map[string]string{}
		tree := os.DirFS(base)
		Expect(fs.WalkDir(tree, ".", func(p string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.Type().IsRegular() {
				return err // Links are left out, only what they lead to counts
			}
			data, err := fs.ReadFile(tree, p)
			result[p] = string(data)

			return err
		})).To(Succeed())

		return result
	}

	get := func(url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		store.ServeHTTP(rec, httptest.NewRequestWithContext(GinkgoT().Context(), http.MethodGet, url, http.NoBody))

		return rec
	}

	save := func(ctx context.Context, sceneID, p, content string) (*assets.Asset, error) {
		return manager.Save(ctx, sceneID, p, strings.NewReader(content))
	}

	paths := func(ctx context.Context, sceneID string) []string {
		GinkgoHelper()
		list, err := manager.List(ctx, sceneID)
		Expect(err).ToNot(HaveOccurred())
		result := make([]string, 0, len(list))
		for _, a := range list {
			result = append(result, a.Path)
		}

		return result
	}

	BeforeEach(func() {
		base = GinkgoT().TempDir()
		dir = filepath.Join(base, "config")
		store = assets.NewStore(os.DirFS(dir))
		manager = assets.NewManager(dir, store, knownScenes{"cave", "tavern"}, maxSize)

		write("rooms/room.yaml", "room")
		write("scenes/cave.yaml", "cave config")
		write("scenes/cave/maps/cave.map.json", "battle map")
		write("scenes/tavern/images/floor.png", "tavern floor")
		write("keys/secret.png", "secret")
		write("../outside.png", "outside")
	})

	Describe("Save", func() {
		It("makes a scene upload available to that scene", func(ctx SpecContext) {
			asset, err := save(ctx, "cave", "maps/cave.webp", "a cave")
			Expect(err).ToNot(HaveOccurred())
			Expect(asset.Path).To(Equal("maps/cave.webp"))
			Expect(asset.Reference).To(Equal("maps/cave.webp"))
			Expect(asset.MediaType).To(Equal("image/webp"))
			Expect(asset.Size).To(BeNumerically("==", len("a cave")))

			resolved, err := store.Resolve("cave", "maps/cave.webp")
			Expect(err).ToNot(HaveOccurred())
			Expect(resolved.URL).To(Equal(asset.URL))
			Expect(get(asset.URL).Body.String()).To(Equal("a cave"))
		})

		It("saves shared assets, referenced with the shared prefix", func(ctx SpecContext) {
			asset, err := save(ctx, "", "props/barrel (old).PNG", "barrel")
			Expect(err).ToNot(HaveOccurred())
			Expect(asset.SceneID).To(BeEmpty())
			Expect(asset.Reference).To(Equal("shared:/props/barrel (old).PNG"))
			Expect(asset.MediaType).To(Equal("image/png"))

			resolved, err := store.Resolve("tavern", asset.Reference)
			Expect(err).ToNot(HaveOccurred())
			Expect(resolved.URL).To(Equal(asset.URL))
		})

		It("knows the type of videos", func(ctx SpecContext) {
			asset, err := save(ctx, "", "rain.webm", "rain")
			Expect(err).ToNot(HaveOccurred())
			Expect(asset.MediaType).To(Equal("video/webm"))
			Expect(get(asset.URL).Header().Get("Content-Type")).To(Equal("video/webm"))
		})

		It("does not replace a file", func(ctx SpecContext) {
			_, err := save(ctx, "tavern", "images/floor.png", "new floor")
			Expect(err).To(MatchError(assets.ErrAssetExists))
			Expect(files()).To(HaveKeyWithValue("config/scenes/tavern/images/floor.png", "tavern floor"))
		})

		It("accepts a file at the size limit", func(ctx SpecContext) {
			_, err := save(ctx, "", "big.png", strings.Repeat("x", maxSize))
			Expect(err).ToNot(HaveOccurred())
		})

		DescribeTable("leaves nothing behind when the upload fails",
			func(ctx SpecContext, content io.Reader, expected error) {
				before := files()

				_, err := manager.Save(ctx, "cave", "maps/new.png", content)
				Expect(err).To(MatchError(expected))
				Expect(files()).To(Equal(before))
			},
			Entry("too large", strings.NewReader(strings.Repeat("x", maxSize+1)), assets.ErrAssetTooLarge),
			Entry("empty", strings.NewReader(""), assets.ErrInvalidAsset),
			Entry("interrupted", io.MultiReader(strings.NewReader("half"), iotest.ErrReader(io.ErrUnexpectedEOF)), io.ErrUnexpectedEOF),
		)

		It("needs the scene to exist", func(ctx SpecContext) {
			_, err := save(ctx, "castle", "maps/castle.png", "castle")
			Expect(err).To(MatchError(scenes.ErrSceneNotFound))
			Expect(filepath.Join(dir, "scenes", "castle")).ToNot(BeAnExistingFile())
		})

		It("refuses a folder that is a file", func(ctx SpecContext) {
			_, err := save(ctx, "tavern", "images/floor.png/floor.png", "floor")
			Expect(err).To(MatchError(assets.ErrInvalidAsset))
		})
	})

	// Every way of naming a file goes through the same checks
	DescribeTable("refuses paths that aren't an asset inside the folder",
		func(ctx SpecContext, sceneID, p string) {
			_, err := save(ctx, "", "mine.png", "mine")
			Expect(err).ToNot(HaveOccurred())
			before := files()

			_, saveErr := save(ctx, sceneID, p, "content")
			_, renameFromErr := manager.Rename(ctx, sceneID, p, "moved.png")
			_, renameToErr := manager.Rename(ctx, "", "mine.png", p)
			deleteErr := manager.Delete(ctx, sceneID, p)

			Expect(saveErr).To(HaveOccurred(), "save")
			Expect(renameFromErr).To(HaveOccurred(), "rename from")
			if sceneID == "" || sceneID == "cave" {
				Expect(renameToErr).To(HaveOccurred(), "rename to")
			}
			Expect(deleteErr).To(HaveOccurred(), "delete")
			if sceneID == "" || sceneID == "cave" {
				Expect(files()).To(Equal(before))
			}
		},
		Entry("empty", "", ""),
		Entry("the folder itself", "", "."),
		Entry("parent folder", "", "../keys/secret.png"),
		Entry("outside the config folder", "", "../../outside.png"),
		Entry("parent folder halfway", "cave", "maps/../../tavern/images/floor.png"),
		Entry("absolute", "", "/keys/secret.png"),
		Entry("backslash to the parent folder", "cave", `..\cave.png`),
		Entry("backslashes to the room config", "cave", `..\..\rooms\room.png`),
		Entry("backslashes to the scene config", "cave", `maps\..\..\cave.yaml`),
		Entry("backslashes outside the config folder", "", `..\..\outside.png`),
		Entry("Windows drive", "", "C:/outside.png"),
		Entry("alternate data stream", "cave", "maps/cave.map.json::$DATA.png"),
		Entry("hidden file", "", ".hidden.png"),
		Entry("hidden folder", "", ".git/logo.png"),
		Entry("empty name", "", "props//barrel.png"),
		Entry("trailing dot", "", "page.png."),
		Entry("trailing space", "", "props /barrel.png"),
		Entry("control character", "", "a\x00.png"),
		Entry("wildcard", "", "*.png"),
		Entry("device name", "", "CON.png"),
		Entry("device name as folder", "", "lpt1/barrel.png"),
		Entry("too long", "", strings.Repeat("a/", 300)+"a.png"),
		Entry("web page", "", "evil.html"),
		Entry("no extension", "", "evil"),
		Entry("battle map file", "cave", "maps/cave.map.json"),
		Entry("scene id leaving the scenes folder", "..", "keys/secret.png"),
		Entry("scene id with a slash", "cave/maps", "cave.png"),
		Entry("scene id with a backslash", `..\keys`, "secret.png"),
	)

	It("does not follow links that leave the folder", func(ctx SpecContext) {
		write("shared/own.png", "own")
		if err := os.Symlink(filepath.Join(dir, "keys"), filepath.Join(dir, "shared", "link")); err != nil {
			Skip("symbolic links aren't available: " + err.Error())
		}
		before := files()

		_, saveErr := save(ctx, "", "link/new.png", "new")
		_, renameErr := manager.Rename(ctx, "", "own.png", "link/own.png")
		_, renameFromErr := manager.Rename(ctx, "", "link/secret.png", "stolen.png")
		Expect(saveErr).To(HaveOccurred())
		Expect(renameErr).To(HaveOccurred())
		Expect(renameFromErr).To(HaveOccurred())
		Expect(manager.Delete(ctx, "", "link/secret.png")).ToNot(Succeed())
		Expect(files()).To(Equal(before))
		Expect(paths(ctx, "")).To(ConsistOf("own.png"))
	})

	// A real file system, as the names it accepts for a file differ per operating system
	Describe("serving battle map files", func() {
		DescribeTable("never serves one, whatever it is called",
			func(url string) {
				write("scenes/cave/maps/cave.png", "an image")
				Expect(get("/assets/scenes/cave/maps/cave.png").Code).To(Equal(http.StatusOK))

				Expect(get(url).Code).To(Equal(http.StatusNotFound))
			},
			Entry("its own name", "/assets/scenes/cave/maps/cave.map.json"),
			Entry("a trailing dot", "/assets/scenes/cave/maps/cave.map.json."),
			Entry("a trailing space", "/assets/scenes/cave/maps/cave.map.json%20"),
			Entry("a Windows short name", "/assets/scenes/cave/maps/CAVEMA~1.JSO"),
			Entry("a data stream", "/assets/scenes/cave/maps/cave.map.json::$DATA"),
			Entry("a trailing dot on its folders too", "/assets/scenes/cave./maps./cave.map.json."),
		)

		It("recognises one that has a second name", func() {
			maps := filepath.Join(dir, "scenes", "cave", "maps")
			Expect(os.Link(filepath.Join(maps, "cave.map.json"), filepath.Join(maps, "alias.png"))).To(Succeed())

			Expect(get("/assets/scenes/cave/maps/alias.png").Code).To(Equal(http.StatusNotFound))
		})
	})

	Describe("List", func() {
		It("lists the images and videos of a scene, sorted by path", func(ctx SpecContext) {
			write("scenes/cave/tokens/bat.svg", "bat")
			write("scenes/cave/maps/cave.png", "cave")
			write("scenes/cave/drip.MP4", "drip")
			write("scenes/cave/notes.txt", "notes")
			write("scenes/cave/.upload-1234", "half")
			write("scenes/cave/.cache/thumb.png", "thumb")

			Expect(paths(ctx, "cave")).To(Equal([]string{"drip.MP4", "maps/cave.png", "tokens/bat.svg"}))
		})

		It("keeps the shared assets and every scene apart", func(ctx SpecContext) {
			write("shared/barrel.png", "barrel")

			Expect(paths(ctx, "")).To(Equal([]string{"barrel.png"}))
			Expect(paths(ctx, "tavern")).To(Equal([]string{"images/floor.png"}))
		})

		It("is empty before anything was added", func(ctx SpecContext) {
			Expect(paths(ctx, "")).To(BeEmpty())
		})

		It("needs the scene to exist", func(ctx SpecContext) {
			_, err := manager.List(ctx, "castle")
			Expect(err).To(MatchError(scenes.ErrSceneNotFound))
		})
	})

	Describe("Rename", func() {
		It("moves an asset to its new path", func(ctx SpecContext) {
			old, err := manager.List(ctx, "tavern")
			Expect(err).ToNot(HaveOccurred())

			asset, err := manager.Rename(ctx, "tavern", "images/floor.png", "maps/ground/floor.png")
			Expect(err).ToNot(HaveOccurred())
			Expect(asset.Path).To(Equal("maps/ground/floor.png"))
			Expect(paths(ctx, "tavern")).To(Equal([]string{"maps/ground/floor.png"}))
			Expect(get(asset.URL).Body.String()).To(Equal("tavern floor"))
			Expect(get(old[0].URL).Code).To(Equal(http.StatusNotFound))
		})

		It("changes the case of a name", func(ctx SpecContext) {
			_, err := manager.Rename(ctx, "tavern", "images/floor.png", "images/Floor.png")
			Expect(err).ToNot(HaveOccurred())
			Expect(paths(ctx, "tavern")).To(Equal([]string{"images/Floor.png"}))
		})

		It("does nothing when the name stays the same", func(ctx SpecContext) {
			_, err := manager.Rename(ctx, "tavern", "images/floor.png", "images/floor.png")
			Expect(err).ToNot(HaveOccurred())
			Expect(paths(ctx, "tavern")).To(Equal([]string{"images/floor.png"}))
		})

		It("does not replace a file", func(ctx SpecContext) {
			write("scenes/tavern/images/rug.png", "rug")

			_, err := manager.Rename(ctx, "tavern", "images/rug.png", "images/floor.png")
			Expect(err).To(MatchError(assets.ErrAssetExists))
			Expect(files()).To(HaveKeyWithValue("config/scenes/tavern/images/floor.png", "tavern floor"))
		})

		It("does not turn a battle map into a file that is served", func(ctx SpecContext) {
			_, err := manager.Rename(ctx, "cave", "maps/cave.map.json", "maps/cave.png")
			Expect(err).To(MatchError(assets.ErrUnsupportedType))
			Expect(get("/assets/scenes/cave/maps/cave.png").Code).To(Equal(http.StatusNotFound))
		})

		It("fails on a missing asset", func(ctx SpecContext) {
			_, err := manager.Rename(ctx, "tavern", "images/gone.png", "images/here.png")
			Expect(err).To(MatchError(assets.ErrAssetNotFound))
			_, err = manager.Rename(ctx, "", "gone.png", "here.png")
			Expect(err).To(MatchError(assets.ErrAssetNotFound))
		})

		It("does not rename a folder", func(ctx SpecContext) {
			write("shared/folder.png/inside.png", "inside")

			_, err := manager.Rename(ctx, "", "folder.png", "other.png")
			Expect(err).To(MatchError(assets.ErrAssetNotFound))
		})

		It("gives a file with the size and time of an earlier one at that path its own hash", func(ctx SpecContext) {
			at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			write("shared/a.png", "first")
			write("shared/b.png", "other")
			for _, name := range []string{"a.png", "b.png"} {
				Expect(os.Chtimes(filepath.Join(dir, "shared", name), at, at)).To(Succeed())
			}
			before, err := store.Resolve("", "shared:/a.png")
			Expect(err).ToNot(HaveOccurred())

			Expect(manager.Delete(ctx, "", "a.png")).To(Succeed())
			asset, err := manager.Rename(ctx, "", "b.png", "a.png")
			Expect(err).ToNot(HaveOccurred())
			Expect(asset.URL).ToNot(Equal(before.URL))
		})
	})

	Describe("Delete", func() {
		It("no longer lists or serves a deleted shared asset", func(ctx SpecContext) {
			asset, err := save(ctx, "", "props/barrel.png", "barrel")
			Expect(err).ToNot(HaveOccurred())
			Expect(get(asset.URL).Code).To(Equal(http.StatusOK))

			Expect(manager.Delete(ctx, "", "props/barrel.png")).To(Succeed())
			Expect(paths(ctx, "")).To(BeEmpty())
			Expect(get(asset.URL).Code).To(Equal(http.StatusNotFound))
		})

		It("fails on a missing asset", func(ctx SpecContext) {
			Expect(manager.Delete(ctx, "tavern", "images/gone.png")).To(MatchError(assets.ErrAssetNotFound))
		})

		It("does not delete a folder", func(ctx SpecContext) {
			write("shared/folder.png/inside.png", "inside")

			Expect(manager.Delete(ctx, "", "folder.png")).To(MatchError(assets.ErrAssetNotFound))
		})
	})
})
