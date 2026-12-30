package dungeondraft_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/dungeondraft"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var tavern = filepath.Join("..", "..", "..", "..", "tests", "test-data", "maps", "tavern.dungeondraft_map")

// every is a texture lookup that has all textures, 256 x 64 pixels each.
func every(string) (width, height int, ok bool) { return 256, 64, true }

// none is a texture lookup without textures.
func none(string) (width, height int, ok bool) { return 0, 0, false }

func layerKinds(m *scenes.BattleMap) []scenes.MapLayerKind {
	kinds := make([]scenes.MapLayerKind, 0, len(m.Layers))
	for i := range m.Layers {
		kinds = append(kinds, m.Layers[i].Kind)
	}

	return kinds
}

var _ = Describe("Map", func() {
	It("converts the tavern with the grid of its Universal VTT export", func() {
		m, err := dungeondraft.Open(tavern, dungeondraft.MaxFileSize, every)
		Expect(err).ToNot(HaveOccurred())

		bm, err := m.BattleMap("tavern", "")
		Expect(err).ToNot(HaveOccurred())

		var export struct {
			Resolution struct {
				MapSize       struct{ X, Y int } `json:"map_size"`
				PixelsPerGrid float64            `json:"pixels_per_grid"`
			} `json:"resolution"`
		}
		data, err := os.ReadFile(filepath.Join(filepath.Dir(tavern), "tavern.dd2vtt"))
		Expect(err).ToNot(HaveOccurred())
		Expect(json.Unmarshal(data, &export)).To(Succeed())

		Expect(bm.Grid.Columns).To(Equal(export.Resolution.MapSize.X))
		Expect(bm.Grid.Rows).To(Equal(export.Resolution.MapSize.Y))
		Expect(bm.Grid.CellSize).To(Equal(export.Resolution.PixelsPerGrid))
		Expect(m.MissingAssets()).To(BeEmpty())
		Expect(m.ImageData()).To(BeEmpty())
	})

	It("draws the ground first, then floors and props, walls over them, all from shared textures", func() {
		m, err := dungeondraft.Open(tavern, dungeondraft.MaxFileSize, every)
		Expect(err).ToNot(HaveOccurred())
		bm, err := m.BattleMap("tavern", "")
		Expect(err).ToNot(HaveOccurred())

		ids := make([]string, 0, len(bm.Layers))
		for _, l := range bm.Layers {
			ids = append(ids, l.ID)
			if l.Kind != scenes.MapLayerEntities && l.Asset != "" {
				Expect(l.Asset).To(HavePrefix("shared:/dungeondraft/"), l.ID)
			}
		}
		Expect(ids[0]).To(HavePrefix("terrain-"))
		first := func(prefix string) int {
			return slices.IndexFunc(ids, func(id string) bool { return strings.HasPrefix(id, prefix) })
		}
		Expect(first("terrain-")).To(BeNumerically("<", first("floor-")))
		// Dungeondraft draws its user layers (100 to 400) below the walls
		Expect(first("floor-")).To(BeNumerically("<", first("objects-")))
		Expect(first("objects-")).To(BeNumerically("<", first("wall-")))
		Expect(layerKinds(bm)).To(ContainElements(scenes.MapLayerPolygon, scenes.MapLayerPath, scenes.MapLayerEntities))

		// All 51 props and the 6 doors in the walls are drawn
		total := 0
		for _, l := range bm.Layers {
			for _, g := range l.InstanceGroups {
				total += len(g.Instances)
			}
		}
		Expect(total).To(Equal(57))
	})

	It("draws the doors and windows of all walls as one layer above them", func() {
		m, err := dungeondraft.Open(tavern, dungeondraft.MaxFileSize, every)
		Expect(err).ToNot(HaveOccurred())
		bm, err := m.BattleMap("tavern", "")
		Expect(err).ToNot(HaveOccurred())

		isDoors := func(l scenes.MapLayer) bool { return l.ID == "doors" }
		doors := slices.IndexFunc(bm.Layers, isDoors)
		lastWall := 0
		for i, l := range bm.Layers {
			if l.Kind == scenes.MapLayerPath {
				lastWall = i
			}
		}
		Expect(doors).To(Equal(lastWall + 1))

		// One group for each texture, whatever wall the door is in
		assets := make([]string, 0, len(bm.Layers[doors].InstanceGroups))
		total := 0
		for _, g := range bm.Layers[doors].InstanceGroups {
			Expect(assets).ToNot(ContainElement(g.Asset))
			assets = append(assets, g.Asset)
			total += len(g.Instances)
		}
		Expect(total).To(Equal(6))
	})

	It("converts to a map that is valid when no texture is ported, and lists them", func() {
		m, err := dungeondraft.Open(tavern, dungeondraft.MaxFileSize, none)
		Expect(err).ToNot(HaveOccurred())
		bm, err := m.BattleMap("tavern", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(m.MissingAssets()).To(And(
			ContainElement("shared:/dungeondraft/walls/wood.png"),
			ContainElement("shared:/dungeondraft/terrain/terrain_grass.png"),
			ContainElement("shared:/dungeondraft/objects/structures/pillars/pillar_wood_12.png"),
		))
		for _, l := range bm.Layers {
			if l.Kind == scenes.MapLayerPolygon || l.Kind == scenes.MapLayerPath {
				Expect(l.Asset).To(BeEmpty(), l.ID)
				Expect(l.Color).To(MatchRegexp(`^#[0-9a-f]{6}$`), l.ID)
			}
		}
	})

	It("says what it leaves out", func() {
		m, err := dungeondraft.Open(tavern, dungeondraft.MaxFileSize, every)
		Expect(err).ToNot(HaveOccurred())
		_, err = m.BattleMap("tavern", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(m.Dropped()).To(And(
			ContainElement("lights: 9"),
			ContainElement(ContainSubstring("shadows")),
		))
	})

	It("draws roofs on top, in a group that starts hidden", func() {
		m, err := dungeondraft.Open(tavern, dungeondraft.MaxFileSize, every)
		Expect(err).ToNot(HaveOccurred())
		bm, err := m.BattleMap("tavern", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(bm.Groups()).To(Equal([]scenes.LayerGroup{{Name: dungeondraft.RoofGroup, Hidden: true}}))
		roofs := 0
		for i, l := range bm.Layers {
			if l.Group == "" {
				Expect(i).To(BeNumerically("<", len(bm.Layers)-2), "roofs are drawn last")

				continue
			}
			roofs++
			Expect(l.Kind).To(Equal(scenes.MapLayerPolygon))
			Expect(l.Hidden).To(BeTrue())
			Expect(l.Points).To(HaveLen(4))
		}
		Expect(roofs).To(Equal(2))
		// The ridge at y 1920 with a width of 1152 covers 768 to 3072, the floor underneath
		first := bm.Layers[len(bm.Layers)-2]
		Expect(first.Points[2].Y).To(BeNumerically("~", (1920-1152)/256.0))
		Expect(first.Points[0].Y).To(BeNumerically("~", (1920+1152)/256.0))
	})

	It("keeps the position, rotation, scale and mirroring of props", func() {
		file := filepath.Join(GinkgoT().TempDir(), "p.dungeondraft_map")
		Expect(os.WriteFile(file, []byte(`{"header":{},"world":{"format":3,"width":4,"height":4,"levels":{"0":{
			"objects":[{"position":"Vector2( 512, 768 )","rotation":1.5707963,"scale":"Vector2( 2, 2 )","mirror":true,
			"texture":"res://textures/objects/a.png","layer":100,"custom_color":"ff112233"}]}}}}`), 0o600)).To(Succeed())

		m, err := dungeondraft.Open(file, dungeondraft.MaxFileSize, func(string) (int, int, bool) { return 256, 512, true })
		Expect(err).ToNot(HaveOccurred())
		bm, err := m.BattleMap("p", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(bm.Layers).To(HaveLen(1))
		group := bm.Layers[0].InstanceGroups[0]
		Expect(group.Asset).To(Equal("shared:/dungeondraft/objects/a.png"))
		Expect(group.Size.X).To(Equal(1.0))
		Expect(group.Size.Y).To(Equal(2.0))
		in := group.Instances[0]
		// Centered on (2, 3) cells
		Expect(in.X).To(Equal(1.5))
		Expect(in.Y).To(Equal(2.0))
		Expect(in.Rotation).To(BeNumerically("~", 90, 0.001))
		Expect(in.Scale.X).To(Equal(2.0))
		Expect(in.Mirror).To(BeTrue())
		Expect(in.Color).To(Equal("#112233"))
	})

	DescribeTable("refuses files that aren't a map it can convert",
		func(content string) {
			file := filepath.Join(GinkgoT().TempDir(), "x.dungeondraft_map")
			Expect(os.WriteFile(file, []byte(content), 0o600)).To(Succeed())

			_, err := dungeondraft.Open(file, dungeondraft.MaxFileSize, every)
			Expect(err).To(MatchError(dungeondraft.ErrInvalidMap))
		},
		Entry("not json", "hello"),
		Entry("other format", `{"world":{"format":2,"width":1,"height":1,"levels":{"0":{}}}}`),
		Entry("no size", `{"world":{"format":3,"levels":{"0":{}}}}`),
		Entry("no ground level", `{"world":{"format":3,"width":1,"height":1,"levels":{}}}`),
		Entry("broken vector", `{"world":{"format":3,"width":1,"height":1,"levels":{"0":{"objects":[{"position":"nope"}]}}}}`),
	)

	It("refuses files over the size limit", func() {
		_, err := dungeondraft.Open(tavern, 100, every)
		Expect(err).To(MatchError(dungeondraft.ErrInvalidMap))
	})
})
