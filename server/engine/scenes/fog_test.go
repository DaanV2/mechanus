package scenes_test

import (
	"strings"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func square(x, y, size float64) []vectors.Vector2D {
	return []vectors.Vector2D{{X: x, Y: y}, {X: x + size, Y: y}, {X: x + size, Y: y + size}, {X: x, Y: y + size}}
}

var _ = Describe("Fog of war", func() {
	var st *scenes.State

	BeforeEach(func() {
		st = &scenes.State{}
	})

	It("hides a token by its center, unless it is above the fog", func() {
		Expect(st.AddFogShape(scenes.FogShape{Reveal: true, Points: square(0, 0, 2)})).To(Succeed())
		st.SetFogEnabled(true)
		size := vectors.Vector2D{X: 2, Y: 2}

		Expect(st.Fog.HidesToken(vectors.Vector2D{}, size, false)).To(BeFalse(), "center in the revealed area")
		Expect(st.Fog.HidesToken(vectors.Vector2D{X: 1.5}, size, false)).To(BeTrue(), "only a corner is revealed")
		Expect(st.Fog.HidesToken(vectors.Vector2D{X: 1.5}, size, true)).To(BeFalse(), "above the fog")

		var none *scenes.Fog
		Expect(none.HidesToken(vectors.Vector2D{}, size, false)).To(BeFalse())
	})

	It("hides nothing while off", func() {
		var none *scenes.Fog
		Expect(none.Hides(vectors.Vector2D{})).To(BeFalse())

		Expect(st.AddFogShape(scenes.FogShape{Points: square(0, 0, 2)})).To(Succeed())
		Expect(st.Fog.Hides(vectors.Vector2D{X: 1, Y: 1})).To(BeFalse())
	})

	It("covers everything but what the last shape over a point reveals", func() {
		st.SetFogEnabled(true)
		Expect(st.Fog.Hides(vectors.Vector2D{X: 1, Y: 1})).To(BeTrue())

		Expect(st.AddFogShape(scenes.FogShape{Reveal: true, Points: square(0, 0, 10)})).To(Succeed())
		Expect(st.AddFogShape(scenes.FogShape{Points: square(4, 4, 2)})).To(Succeed())

		Expect(st.Fog.Hides(vectors.Vector2D{X: 1, Y: 1})).To(BeFalse())
		Expect(st.Fog.Hides(vectors.Vector2D{X: 5, Y: 5})).To(BeTrue(), "hidden again")
		Expect(st.Fog.Hides(vectors.Vector2D{X: 20, Y: 1})).To(BeTrue(), "never revealed")

		st.ResetFog()
		Expect(st.Fog.Hides(vectors.Vector2D{X: 1, Y: 1})).To(BeTrue())
	})

	It("replaces an earlier shape with the same corners", func() {
		Expect(st.AddFogShape(scenes.FogShape{Reveal: true, Points: square(0, 0, 2)})).To(Succeed())
		Expect(st.AddFogShape(scenes.FogShape{Points: square(0, 0, 2)})).To(Succeed())

		Expect(st.Fog.Shapes).To(Equal([]scenes.FogShape{{Points: square(0, 0, 2)}}))
	})

	It("refuses shapes without an area, outside the map and beyond the limit", func() {
		Expect(st.AddFogShape(scenes.FogShape{Points: square(0, 0, 2)[:2]})).To(MatchError(scenes.ErrInvalidFog))
		Expect(st.AddFogShape(scenes.FogShape{Points: make([]vectors.Vector2D, scenes.MaxFogPoints+1)})).To(MatchError(scenes.ErrInvalidFog))
		Expect(st.AddFogShape(scenes.FogShape{Points: square(scenes.MaxCoordinate, 0, 2)})).To(MatchError(scenes.ErrInvalidFog))

		for i := range scenes.MaxFogShapes {
			Expect(st.AddFogShape(scenes.FogShape{Points: square(float64(i), 0, 1)})).To(Succeed())
		}
		Expect(st.AddFogShape(scenes.FogShape{Points: square(0, 5, 1)})).To(MatchError(scenes.ErrInvalidFog))
	})

	It("reads the rooms of a battle map, and refuses ones that can't be revealed", func() {
		parse := func(rooms string) (*scenes.BattleMap, error) {
			return scenes.ParseBattleMap(strings.NewReader(
				`{"version":0,"grid":{"cell_size":70,"columns":5,"rows":5},"layers":[],"rooms":[` + rooms + `]}`))
		}
		cellar := `{"id":"cellar","name":"Cellar","points":[{"x":0,"y":0},{"x":2,"y":0},{"x":0,"y":2}]}`

		m, err := parse(cellar)
		Expect(err).ToNot(HaveOccurred())
		Expect(m.Rooms).To(HaveLen(1))
		Expect(m.Rooms[0].Name).To(Equal("Cellar"))

		_, err = parse(cellar + "," + cellar)
		Expect(err).To(MatchError(ContainSubstring("duplicate id")))
		_, err = parse(`{"id":"line","points":[{"x":0,"y":0},{"x":2,"y":0}]}`)
		Expect(err).To(MatchError(scenes.ErrInvalidBattleMap))
	})
})
