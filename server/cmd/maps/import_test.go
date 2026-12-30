package cmd_maps_test

import (
	"bytes"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DaanV2/mechanus/server/application/services/mapimport"
	cmd_maps "github.com/DaanV2/mechanus/server/cmd/maps"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/screens"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/screen"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/dungeondraft"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/uvtt"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

var _ = Describe("maps import", func() {
	var (
		work    string // The working directory of the command, with a local config folder
		config  string
		fixture []byte
		tavern  []byte // The Dungeondraft map
	)

	BeforeEach(func() {
		var err error
		fixture, err = os.ReadFile(filepath.Join("..", "..", "infrastructure", "vttrpg", "uvtt", "testdata", "cave.dd2vtt"))
		Expect(err).ToNot(HaveOccurred())

		tavern, err = os.ReadFile(filepath.Join("..", "..", "..", "tests", "test-data", "maps", "tavern.dungeondraft_map"))
		Expect(err).ToNot(HaveOccurred())

		work = GinkgoT().TempDir()
		config = filepath.Join(work, ".config")
		Expect(os.Mkdir(config, 0o750)).To(Succeed())
		// A .config folder in the working directory is the app config folder
		GinkgoT().Chdir(work)
	})

	add := func(name string, content []byte) {
		GinkgoHelper()
		Expect(os.WriteFile(filepath.Join(work, name), content, 0o600)).To(Succeed())
	}

	run := func(ctx SpecContext, args ...string) (string, error) {
		root := &cobra.Command{Use: "mechanus", SilenceUsage: true, SilenceErrors: true}
		cmd_maps.AddCommand(root)
		out := &bytes.Buffer{}
		root.SetOut(out)
		root.SetErr(out)
		root.SetArgs(append([]string{"maps", "import"}, args...))
		err := root.ExecuteContext(ctx)

		return out.String(), err
	}

	// written lists the files in the config folder
	written := func() []string {
		GinkgoHelper()
		var result []string
		Expect(filepath.WalkDir(work, func(p string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasPrefix(p, config) {
				return err
			}
			rel, err := filepath.Rel(config, p)
			result = append(result, filepath.ToSlash(rel))

			return err
		})).To(Succeed())

		return result
	}

	It("writes a battle map and its image to a scene named after the file", func(ctx SpecContext) {
		add("cave.dd2vtt", fixture)

		out, err := run(ctx, "cave.dd2vtt")
		Expect(err).ToNot(HaveOccurred())
		Expect(written()).To(ConsistOf("scenes/cave/maps/cave.map.json", "scenes/cave/images/cave.png"))
		Expect(out).To(And(
			ContainSubstring(`Imported a 2 x 1 map into scene "cave"`),
			ContainSubstring("walls (line_of_sight): 2"),
			ContainSubstring("lights: 1"),
			ContainSubstring(`{ view: battlemap, asset: "maps/cave.map.json" }`),
			ContainSubstring(`Scene "cave" has no config`),
		))

		data, err := uvtt.Open("cave.dd2vtt", uvtt.MaxFileSize)
		Expect(err).ToNot(HaveOccurred())
		Expect(fs.ReadFile(os.DirFS(config), "scenes/cave/images/cave.png")).To(Equal(data.Image))

		// A screen can show what was written
		driver := screen.NewDriver(&screens.ScreenManager{}, assets.NewStore(os.DirFS(config)))
		st, err := driver.State(scenes.Ref{SceneID: "cave"}, &scenes.ScreenInstruction{
			View:  scenes.ViewBattleMap,
			Asset: "maps/cave.map.json",
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(st.Grid.CellSize).To(BeEquivalentTo(16))
		Expect(st.Grid.Columns).To(Equal(2))
		Expect(st.Grid.Rows).To(Equal(1))
		Expect(st.Layers).To(HaveLen(1))
		Expect(st.Layers[0].Asset.Url).To(HavePrefix("/assets/scenes/cave/images/cave.png?v="))
	})

	It("takes the scene and the name from the flags", func(ctx SpecContext) {
		add("The Cave (v2).dd2vtt", fixture)
		Expect(os.Mkdir(filepath.Join(config, "scenes"), 0o750)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(config, "scenes", "dungeon.yaml"), []byte("version: 1\nname: Dungeon\n"), 0o600)).To(Succeed())

		out, err := run(ctx, "The Cave (v2).dd2vtt", "--scene", "dungeon", "--name", "cave")
		Expect(err).ToNot(HaveOccurred())
		Expect(written()).To(ConsistOf("scenes/dungeon.yaml", "scenes/dungeon/maps/cave.map.json", "scenes/dungeon/images/cave.png"))
		Expect(out).ToNot(ContainSubstring("has no config"))
	})

	Describe("importing again", func() {
		const (
			mapFile = "scenes/cave/maps/cave.map.json"
			image   = "scenes/cave/images/cave.png"
			goblin  = "scenes/cave/tokens/goblin.png"
		)

		put := func(rel, content string) {
			GinkgoHelper()
			p := filepath.Join(config, filepath.FromSlash(rel))
			Expect(os.MkdirAll(filepath.Dir(p), 0o750)).To(Succeed())
			Expect(os.WriteFile(p, []byte(content), 0o600)).To(Succeed())
		}

		read := func(rel string) string {
			GinkgoHelper()
			data, err := fs.ReadFile(os.DirFS(config), rel)
			Expect(err).ToNot(HaveOccurred())

			return string(data)
		}

		BeforeEach(func() {
			add("cave.dd2vtt", fixture)
			put(mapFile, "my map")
			put(goblin, "goblin")
		})

		It("fails when a file is there, and says which flags allow it", func(ctx SpecContext) {
			_, err := run(ctx, "cave.dd2vtt")
			Expect(err).To(And(
				MatchError(assets.ErrAssetExists),
				MatchError(ContainSubstring("--force")),
				MatchError(ContainSubstring("--clean-all")),
			))
			Expect(written()).To(ConsistOf(mapFile, goblin))
			Expect(read(mapFile)).To(Equal("my map"))
		})

		It("overwrites with --force, and keeps other files", func(ctx SpecContext) {
			out, err := run(ctx, "cave.dd2vtt", "--force")
			Expect(err).ToNot(HaveOccurred())
			Expect(out).To(ContainSubstring("Overwritten:\n  maps/cave.map.json"))
			Expect(written()).To(ConsistOf(mapFile, image, goblin))
			Expect(read(mapFile)).To(ContainSubstring(`"images/cave.png"`))
		})

		It("empties the folder of the scene with --clean-all, without --force", func(ctx SpecContext) {
			put("scenes/cave.yaml", "version: 1\nname: Cave\n")

			out, err := run(ctx, "cave.dd2vtt", "--clean-all")
			Expect(err).ToNot(HaveOccurred())
			Expect(out).To(And(ContainSubstring("Removed from the folder first:"), ContainSubstring("tokens/")))
			Expect(written()).To(ConsistOf("scenes/cave.yaml", mapFile, image))
		})

		It("removes nothing with --clean-all when the file isn't a map", func(ctx SpecContext) {
			add("cave.dd2vtt", []byte(`{"nodes": {}}`))

			_, err := run(ctx, "cave.dd2vtt", "--clean-all")
			Expect(err).To(MatchError(uvtt.ErrInvalidMap))
			Expect(written()).To(ConsistOf(mapFile, goblin))
		})

		It("doesn't remove the file it is importing", func(ctx SpecContext) {
			put("scenes/cave/cave.dd2vtt", string(fixture))

			_, err := run(ctx, filepath.Join(config, "scenes", "cave", "cave.dd2vtt"), "--clean-all")
			Expect(err).To(MatchError(mapimport.ErrImportInFolder))
			Expect(written()).To(ConsistOf("scenes/cave/cave.dd2vtt", mapFile, goblin))
		})
	})

	DescribeTable("makes a scene ID from a file name that isn't one", func(ctx SpecContext, stem, sceneID string) {
		add(stem+".dd2vtt", fixture)

		out, err := run(ctx, stem+".dd2vtt")
		Expect(err).ToNot(HaveOccurred())
		Expect(written()).To(ConsistOf(
			"scenes/"+sceneID+"/maps/"+stem+".map.json",
			"scenes/"+sceneID+"/images/"+stem+".png",
		))
		Expect(out).To(ContainSubstring(`using scene "` + sceneID + `"`))
	},
		Entry("spaces", "The Cave", "The-Cave"),
		Entry("punctuation", "The Cave (v2)", "The-Cave-v2"),
	)

	It("asks for a scene when nothing of the file name can be one", func(ctx SpecContext) {
		add("(!).dd2vtt", fixture)

		_, err := run(ctx, "(!).dd2vtt")
		Expect(err).To(MatchError(ContainSubstring("--scene")))
		Expect(written()).To(BeEmpty())
	})

	It("doesn't change a scene ID that is given", func(ctx SpecContext) {
		add("cave.dd2vtt", fixture)

		_, err := run(ctx, "cave.dd2vtt", "--scene", "the cave")
		Expect(err).To(MatchError(ContainSubstring("--scene")))
		Expect(written()).To(BeEmpty())
	})

	Describe("Dungeondraft maps", func() {
		BeforeEach(func() {
			add("tavern.dungeondraft_map", tavern)
		})

		// port writes a texture for every one the map refers to, as the port of Dungeondraft's textures would
		port := func() {
			GinkgoHelper()
			img := image.NewRGBA(image.Rect(0, 0, 256, 64))
			var encoded bytes.Buffer
			Expect(png.Encode(&encoded, img)).To(Succeed())

			for _, resource := range regexp.MustCompile(`res://textures/[^"]+`).FindAllString(string(tavern), -1) {
				name, ok := dungeondraft.SharedName(resource)
				Expect(ok).To(BeTrue(), resource)
				file := filepath.Join(config, "shared", filepath.FromSlash(name))
				Expect(os.MkdirAll(filepath.Dir(file), 0o750)).To(Succeed())
				Expect(os.WriteFile(file, encoded.Bytes(), 0o600)).To(Succeed())
			}
		}

		It("imports the map but ends with an error saying how to get the textures", func(ctx SpecContext) {
			out, err := run(ctx, "tavern.dungeondraft_map")
			Expect(err).To(MatchError(And(
				ContainSubstring("maps import-assets"),
				ContainSubstring("--force"),
				ContainSubstring("shared:/dungeondraft/walls/wood.png"),
			)))

			// Only the map is written, there is no image
			Expect(written()).To(ConsistOf("scenes/tavern/maps/tavern.map.json"))
			Expect(out).To(And(
				ContainSubstring(`Imported a 35 x 20 map into scene "tavern"`),
				ContainSubstring("lights: 9"),
			))
		})

		It("draws the map from the ported textures, also when it is imported again", func(ctx SpecContext) {
			_, err := run(ctx, "tavern.dungeondraft_map")
			Expect(err).To(HaveOccurred())

			port()
			_, err = run(ctx, "tavern.dungeondraft_map", "--force")
			Expect(err).ToNot(HaveOccurred())

			driver := screen.NewDriver(&screens.ScreenManager{}, assets.NewStore(os.DirFS(config)))
			st, err := driver.State(scenes.Ref{SceneID: "tavern"}, &scenes.ScreenInstruction{
				View:  scenes.ViewBattleMap,
				Asset: "maps/tavern.map.json",
			})
			Expect(err).ToNot(HaveOccurred())
			Expect(st.Grid.Columns).To(Equal(35))
			Expect(st.Grid.Rows).To(Equal(20))
			Expect(st.Layers).ToNot(BeEmpty())
			for _, l := range st.Layers {
				if l.Asset != nil {
					Expect(l.Asset.Url).To(HavePrefix("/assets/shared/dungeondraft/"))
				}
			}
		})

		It("refuses a map it can't read before writing anything", func(ctx SpecContext) {
			add("broken.dungeondraft_map", []byte(`{"header": {}, "world": {}}`))

			_, err := run(ctx, "broken.dungeondraft_map", "--clean-all")
			Expect(err).To(MatchError(dungeondraft.ErrInvalidMap))
			Expect(written()).To(BeEmpty())
		})
	})

	DescribeTable("refuses to write elsewhere", func(ctx SpecContext, flag, value string) {
		add("cave.dd2vtt", fixture)

		_, err := run(ctx, "cave.dd2vtt", flag, value)
		Expect(err).To(HaveOccurred())
		Expect(written()).To(BeEmpty())
	},
		Entry("scene in a parent folder", "--scene", "../cave"),
		Entry("scene of a content pack", "--scene", "goblins:cave"),
		Entry("empty scene", "--scene", ""),
		Entry("name in a parent folder", "--name", "../../cave"),
		Entry("name with a backslash", "--name", `..\cave`),
		Entry("name in a sub folder", "--name", "sub/cave"),
		Entry("hidden name", "--name", ".."),
		Entry("empty name", "--name", ""),
	)

	It("writes nothing for a file that isn't a map", func(ctx SpecContext) {
		add("cave.dd2vtt", []byte(`{"nodes": {}}`))

		_, err := run(ctx, "cave.dd2vtt")
		Expect(err).To(MatchError(uvtt.ErrInvalidMap))
		Expect(written()).To(BeEmpty())
	})
})
