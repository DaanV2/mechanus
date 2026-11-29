package assets_test

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Manager.AddBattleMap", func() {
	const maxSize = 1024

	var (
		base    string // Holds the config dir, to see that nothing is written outside it
		dir     string
		manager *assets.Manager
	)

	newMap := func() assets.NewBattleMap {
		return assets.NewBattleMap{
			MapPath:   "maps/cave.map.json",
			Map:       scenes.ImageBattleMap("images/cave.png"),
			ImagePath: "images/cave.png",
			Image:     []byte("image"),
		}
	}

	// complete makes the map one that passes validation, as a plain image map has no size
	complete := func() assets.NewBattleMap {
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

	BeforeEach(func() {
		base = GinkgoT().TempDir()
		dir = filepath.Join(base, "config")
		// No scene is configured: an import doesn't need one
		manager = assets.NewManager(dir, assets.NewStore(os.DirFS(dir)), knownScenes{}, maxSize)
	})

	It("writes the map and its image into the folder of the scene", func() {
		Expect(manager.AddBattleMap("cave", complete())).To(Succeed())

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

		Expect(manager.AddBattleMap("cave", complete())).To(MatchError(assets.ErrAssetExists))
		Expect(files()).To(Equal(before))
	},
		Entry("when the map is there", "scenes/cave/maps/cave.map.json"),
		Entry("when the image is there", "scenes/cave/images/cave.png"),
	)

	DescribeTable("refuses what would leave the folder of the scene", func(sceneID string, change func(*assets.NewBattleMap)) {
		add := complete()
		change(&add)

		Expect(manager.AddBattleMap(sceneID, add)).To(MatchError(assets.ErrInvalidAsset))
		Expect(files()).To(BeEmpty())
	},
		Entry("scene that is a parent folder", "..", func(*assets.NewBattleMap) {}),
		Entry("scene with a separator", "cave/maps", func(*assets.NewBattleMap) {}),
		Entry("scene with a backslash", `..\..`, func(*assets.NewBattleMap) {}),
		Entry("no scene", "", func(*assets.NewBattleMap) {}),
		Entry("map path", "cave", func(a *assets.NewBattleMap) { a.MapPath = "../../escape.map.json" }),
		Entry("absolute map path", "cave", func(a *assets.NewBattleMap) { a.MapPath = "/escape.map.json" }),
		Entry("map path with backslashes", "cave", func(a *assets.NewBattleMap) { a.MapPath = `..\..\escape.map.json` }),
		Entry("map that isn't a battle map file", "cave", func(a *assets.NewBattleMap) { a.MapPath = "cave.yaml" }),
		Entry("image path", "cave", func(a *assets.NewBattleMap) { a.ImagePath = "images/../../escape.png" }),
		Entry("device name", "cave", func(a *assets.NewBattleMap) { a.ImagePath = "images/CON.png" }),
	)

	It("refuses an image that isn't one", func() {
		add := complete()
		add.ImagePath = "images/cave.exe"

		Expect(manager.AddBattleMap("cave", add)).To(MatchError(assets.ErrUnsupportedType))
		Expect(files()).To(BeEmpty())
	})

	It("refuses a map that doesn't follow the format", func() {
		Expect(manager.AddBattleMap("cave", newMap())).To(MatchError(scenes.ErrInvalidBattleMap))
		Expect(files()).To(BeEmpty())
	})

	It("adds neither file when the image is over the size limit", func() {
		add := complete()
		add.Image = make([]byte, maxSize+1)

		Expect(manager.AddBattleMap("cave", add)).To(MatchError(assets.ErrAssetTooLarge))
		Expect(files()).To(BeEmpty())
	})

	It("adds neither file when the folder of one can't be made", func() {
		write("scenes/cave/maps", "a file")
		before := files()

		Expect(manager.AddBattleMap("cave", complete())).To(MatchError(assets.ErrInvalidAsset))
		Expect(files()).To(Equal(before))
	})
})
