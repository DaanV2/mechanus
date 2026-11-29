package assets_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Manager.WriteBattleMap", func() {
	const maxSize = 1024

	var (
		base    string // Holds the config dir, to see that nothing is written outside it
		dir     string
		manager *assets.Manager
	)

	newMap := func() scenes.BattleMapFiles {
		return scenes.BattleMapFiles{
			MapPath:   "maps/cave.map.json",
			Map:       scenes.ImageBattleMap("images/cave.png"),
			ImagePath: "images/cave.png",
			Image:     []byte("image"),
		}
	}

	// complete makes the map one that passes validation, as a plain image map has no size
	complete := func() scenes.BattleMapFiles {
		add := newMap()
		add.Map.Grid.Columns, add.Map.Grid.Rows = 2, 1

		return add
	}

	// files returns every file below the base folder with its content
	files := func() map[string]string {
		GinkgoHelper()
		result := map[string]string{}
		tree := os.DirFS(base)
		Expect(fs.WalkDir(tree, ".", func(p string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := fs.ReadFile(tree, p)
			result[p] = string(data)

			return err
		})).To(Succeed())

		return result
	}

	write := func(rel, content string) {
		GinkgoHelper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		Expect(os.MkdirAll(filepath.Dir(p), 0o750)).To(Succeed())
		Expect(os.WriteFile(p, []byte(content), 0o600)).To(Succeed())
	}

	onlyWindows := func() {
		if runtime.GOOS != "windows" {
			Skip("only Windows refuses to rename a file that is open")
		}
	}

	// hold keeps the file open until the spec ends
	hold := func(rel string) {
		GinkgoHelper()
		f, err := os.Open(filepath.Clean(filepath.Join(dir, filepath.FromSlash(rel))))
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(f.Close)
	}

	BeforeEach(func() {
		base = GinkgoT().TempDir()
		dir = filepath.Join(base, "config")
		// No scene is configured: an import doesn't need one
		manager = assets.NewManager(dir, assets.NewStore(os.DirFS(dir)), knownScenes{}, maxSize)
	})

	It("writes the map and its image into the folder of the scene", func() {
		Expect(manager.WriteBattleMap("cave", complete())).Error().ToNot(HaveOccurred())

		written := files()
		Expect(written).To(HaveLen(2), "no temporary files are left")
		Expect(written).To(HaveKeyWithValue("config/scenes/cave/images/cave.png", "image"))
		Expect(written).To(HaveKey("config/scenes/cave/maps/cave.map.json"))

		f, err := assets.NewStore(os.DirFS(dir)).Open("cave", "maps/cave.map.json")
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(f.Close)
		m, err := scenes.ParseBattleMap(f)
		Expect(err).ToNot(HaveOccurred())
		Expect(m).To(Equal(complete().Map))
	})

	DescribeTable("replaces nothing, and adds neither file", func(existing string) {
		write(existing, "mine")
		before := files()

		_, err := manager.WriteBattleMap("cave", complete())
		Expect(err).To(And(MatchError(assets.ErrAssetExists), MatchError(scenes.ErrBattleMapExists)))
		Expect(files()).To(Equal(before))
	},
		Entry("when the map is there", "scenes/cave/maps/cave.map.json"),
		Entry("when the image is there", "scenes/cave/images/cave.png"),
	)

	Describe("replacing existing files", func() {
		replace := func() scenes.BattleMapFiles {
			add := complete()
			add.Mode = scenes.ReplaceExisting

			return add
		}

		BeforeEach(func() {
			write("scenes/cave/maps/cave.map.json", "old map")
			write("scenes/cave/images/cave.png", "old image")
			write("scenes/cave/tokens/goblin.png", "goblin")
		})

		It("overwrites the map and its image, and leaves other files", func() {
			result, err := manager.WriteBattleMap("cave", replace())
			Expect(err).ToNot(HaveOccurred())
			Expect(result.Replaced).To(ConsistOf("images/cave.png", "maps/cave.map.json"))
			Expect(result.Removed).To(BeEmpty())

			written := files()
			Expect(written).To(HaveLen(3), "no temporary files or backups are left")
			Expect(written).To(HaveKeyWithValue("config/scenes/cave/images/cave.png", "image"))
			Expect(written).To(HaveKeyWithValue("config/scenes/cave/tokens/goblin.png", "goblin"))
			Expect(written["config/scenes/cave/maps/cave.map.json"]).To(ContainSubstring(`"images/cave.png"`))
		})

		It("doesn't replace a folder", func() {
			add := replace()
			add.MapPath = "maps/folder.map.json"
			write("scenes/cave/maps/folder.map.json/keep", "mine")
			before := files()

			Expect(manager.WriteBattleMap("cave", add)).Error().To(MatchError(assets.ErrInvalidAsset))
			Expect(files()).To(Equal(before))
		})

		It("puts the old files back when one can't be replaced", func() {
			onlyWindows()
			before := files()
			hold("scenes/cave/maps/cave.map.json")

			Expect(manager.WriteBattleMap("cave", replace())).Error().To(HaveOccurred())
			Expect(files()).To(Equal(before))
		})
	})

	Describe("emptying the folder of the scene", func() {
		clean := func() scenes.BattleMapFiles {
			add := complete()
			add.Mode = scenes.EmptyFolder

			return add
		}

		BeforeEach(func() {
			write("scenes/cave.yaml", "scene")
			write("scenes/cave/maps/other.map.json", "other map")
			write("scenes/cave/tokens/goblin.png", "goblin")
			write("scenes/cave/notes.txt", "notes")
			write("scenes/crypt/maps/crypt.map.json", "another scene")
			write("shared/props/barrel.png", "barrel")
		})

		It("removes everything in it, and nothing outside it", func() {
			result, err := manager.WriteBattleMap("cave", clean())
			Expect(err).ToNot(HaveOccurred())
			Expect(result.Removed).To(ConsistOf("maps/", "tokens/", "notes.txt"))

			written := files()
			Expect(written).To(HaveLen(5))
			Expect(written).To(HaveKey("config/scenes/cave/maps/cave.map.json"))
			Expect(written).To(HaveKey("config/scenes/cave/images/cave.png"))
			Expect(written).To(HaveKeyWithValue("config/scenes/cave.yaml", "scene"))
			Expect(written).To(HaveKeyWithValue("config/scenes/crypt/maps/crypt.map.json", "another scene"))
			Expect(written).To(HaveKeyWithValue("config/shared/props/barrel.png", "barrel"))
		})

		It("works for a scene without a folder", func() {
			Expect(manager.WriteBattleMap("new", clean())).Error().ToNot(HaveOccurred())
			Expect(files()).To(HaveKey("config/scenes/new/maps/cave.map.json"))
		})

		DescribeTable("removes nothing when the new map can't be written", func(change func(*scenes.BattleMapFiles)) {
			add := clean()
			change(&add)
			before := files()

			Expect(manager.WriteBattleMap("cave", add)).Error().To(HaveOccurred())
			Expect(files()).To(Equal(before))
		},
			Entry("invalid map", func(a *scenes.BattleMapFiles) { a.Map.Grid.Columns = 0 }),
			Entry("image over the size limit", func(a *scenes.BattleMapFiles) { a.Image = make([]byte, maxSize+1) }),
			Entry("empty image", func(a *scenes.BattleMapFiles) { a.Image = nil }),
			Entry("invalid path", func(a *scenes.BattleMapFiles) { a.ImagePath = "../escape.png" }),
		)

		DescribeTable("empties no other folder", func(sceneID string) {
			before := files()

			Expect(manager.WriteBattleMap(sceneID, clean())).Error().To(MatchError(assets.ErrInvalidAsset))
			Expect(files()).To(Equal(before))
		},
			Entry("no scene", ""),
			Entry("the scenes folder", "."),
			Entry("the config folder", ".."),
			Entry("a folder in a scene", "cave/maps"),
		)

		It("puts everything back when a new file can't be put in place", func() {
			write("scenes/cave/images/old.png", "old image")
			before := files()
			add := clean()
			add.MapPath = add.ImagePath + "/cave.map.json" // The image is in the way of the map's folder

			Expect(manager.WriteBattleMap("cave", add)).Error().To(HaveOccurred())
			Expect(files()).To(Equal(before))
		})

		It("puts everything back when a file can't be removed", func() {
			onlyWindows()
			before := files()
			hold("scenes/cave/tokens/goblin.png")

			Expect(manager.WriteBattleMap("cave", clean())).Error().To(HaveOccurred())
			Expect(files()).To(Equal(before))
		})
	})

	It("tells whether a file is in the folder of a scene", func() {
		write("scenes/cave/maps/cave.dd2vtt", "map")
		write("cave.dd2vtt", "map")

		Expect(manager.InSceneFolder("cave", filepath.Join(dir, "scenes", "cave", "maps", "cave.dd2vtt"))).To(BeTrue())
		Expect(manager.InSceneFolder("cave", filepath.Join(dir, "cave.dd2vtt"))).To(BeFalse())
		Expect(manager.InSceneFolder("crypt", filepath.Join(dir, "cave.dd2vtt"))).To(BeFalse())
	})

	DescribeTable("refuses what would leave the folder of the scene", func(sceneID string, change func(*scenes.BattleMapFiles)) {
		add := complete()
		change(&add)

		Expect(manager.WriteBattleMap(sceneID, add)).Error().To(MatchError(assets.ErrInvalidAsset))
		Expect(files()).To(BeEmpty())
	},
		Entry("scene that is a parent folder", "..", func(*scenes.BattleMapFiles) {}),
		Entry("scene with a separator", "cave/maps", func(*scenes.BattleMapFiles) {}),
		Entry("scene with a backslash", `..\..`, func(*scenes.BattleMapFiles) {}),
		Entry("no scene", "", func(*scenes.BattleMapFiles) {}),
		Entry("map path", "cave", func(a *scenes.BattleMapFiles) { a.MapPath = "../../escape.map.json" }),
		Entry("absolute map path", "cave", func(a *scenes.BattleMapFiles) { a.MapPath = "/escape.map.json" }),
		Entry("map path with backslashes", "cave", func(a *scenes.BattleMapFiles) { a.MapPath = `..\..\escape.map.json` }),
		Entry("map that isn't a battle map file", "cave", func(a *scenes.BattleMapFiles) { a.MapPath = "cave.yaml" }),
		Entry("image path", "cave", func(a *scenes.BattleMapFiles) { a.ImagePath = "images/../../escape.png" }),
		Entry("device name", "cave", func(a *scenes.BattleMapFiles) { a.ImagePath = "images/CON.png" }),
	)

	It("refuses an image that isn't one", func() {
		add := complete()
		add.ImagePath = "images/cave.exe"

		Expect(manager.WriteBattleMap("cave", add)).Error().To(MatchError(assets.ErrUnsupportedType))
		Expect(files()).To(BeEmpty())
	})

	It("refuses a map that doesn't follow the format", func() {
		Expect(manager.WriteBattleMap("cave", newMap())).Error().To(MatchError(scenes.ErrInvalidBattleMap))
		Expect(files()).To(BeEmpty())
	})

	It("adds neither file when the image is over the size limit", func() {
		add := complete()
		add.Image = make([]byte, maxSize+1)

		Expect(manager.WriteBattleMap("cave", add)).Error().To(MatchError(assets.ErrAssetTooLarge))
		Expect(files()).To(BeEmpty())
	})

	It("adds neither file when the folder of one can't be made", func() {
		write("scenes/cave/maps", "a file")
		before := files()

		Expect(manager.WriteBattleMap("cave", complete())).Error().To(MatchError(assets.ErrInvalidAsset))
		Expect(files()).To(Equal(before))
	})
})
