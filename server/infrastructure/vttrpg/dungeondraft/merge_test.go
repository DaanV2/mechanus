package dungeondraft_test

import (
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/dungeondraft"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// group is a group of one cell large instances of a texture, at the given columns.
func group(texture string, columns ...float64) scenes.InstanceGroup {
	g := scenes.InstanceGroup{ID: texture + "-0", Asset: "shared:/" + texture + ".png", Size: &vectors.Vector2D{X: 1, Y: 1}}
	for _, x := range columns {
		g.Instances = append(g.Instances, scenes.Instance{X: x})
	}

	return g
}

func entities(id string, groups ...scenes.InstanceGroup) scenes.MapLayer {
	return scenes.MapLayer{ID: id, Kind: scenes.MapLayerEntities, InstanceGroups: groups}
}

// drawnGroups is the asset and number of instances of every group of a layer, in draw order.
func drawnGroups(layer *scenes.MapLayer) []any {
	result := make([]any, 0, 2*len(layer.InstanceGroups))
	for _, g := range layer.InstanceGroups {
		result = append(result, g.Asset, len(g.Instances))
	}

	return result
}

var _ = Describe("merging entities layers", func() {
	It("draws one texture of neighbouring layers as one group", func() {
		layers := dungeondraft.MergeEntities([]scenes.MapLayer{
			entities("objects-100", group("barrel", 0), group("table", 2)),
			entities("objects-200", group("barrel", 4), group("chair", 6)),
		})

		Expect(layers).To(HaveLen(1))
		Expect(drawnGroups(&layers[0])).To(Equal([]any{"shared:/barrel.png", 2, "shared:/table.png", 1, "shared:/chair.png", 1}))
		ids := make([]string, 0, len(layers[0].InstanceGroups))
		for _, g := range layers[0].InstanceGroups {
			ids = append(ids, g.ID)
		}
		Expect(ids).To(HaveExactElements("barrel-0", "table-0", "chair-2"))
	})

	It("keeps a group of its own when it covers what was drawn after the other one", func() {
		layers := dungeondraft.MergeEntities([]scenes.MapLayer{
			entities("objects-100", group("barrel", 0), group("table", 2)),
			// This barrel is on the table
			entities("objects-200", group("barrel", 2.5)),
		})

		Expect(layers).To(HaveLen(1))
		Expect(drawnGroups(&layers[0])).To(Equal([]any{"shared:/barrel.png", 1, "shared:/table.png", 1, "shared:/barrel.png", 1}))
		Expect(layers[0].InstanceGroups[2].ID).To(Equal("barrel-2"))
	})

	It("looks at the size an instance is drawn with", func() {
		large := group("barrel", 4)
		large.Instances[0].Scale = &vectors.Vector2D{X: 4, Y: 1}

		layers := dungeondraft.MergeEntities([]scenes.MapLayer{
			entities("objects-100", group("barrel", 0), group("table", 2)),
			entities("objects-200", large),
		})

		Expect(layers[0].InstanceGroups).To(HaveLen(3))
	})

	It("doesn't merge layers with something drawn between them", func() {
		layers := dungeondraft.MergeEntities([]scenes.MapLayer{
			entities("objects-100", group("barrel", 0)),
			{ID: "floor", Kind: scenes.MapLayerPolygon},
			entities("objects-300", group("barrel", 4)),
		})

		Expect(layers).To(HaveLen(3))
	})
})
