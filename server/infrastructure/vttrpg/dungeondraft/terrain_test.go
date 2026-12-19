package dungeondraft_test

import (
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/dungeondraft"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// mask reads rows of # (set) and . (empty).
func mask(rows ...string) (cells []bool, w, h int) {
	var result []bool
	for _, row := range rows {
		for _, c := range row {
			result = append(result, c == '#')
		}
	}

	return result, len(rows[0]), len(rows)
}

var _ = Describe("maskRegions", func() {
	It("outlines a rectangle with 4 corners", func() {
		regions := dungeondraft.MaskRegions(mask("###", "###"))
		Expect(regions).To(HaveLen(1))
		Expect(regions[0].Outline).To(ConsistOf([2]int{0, 0}, [2]int{3, 0}, [2]int{3, 2}, [2]int{0, 2}))
		Expect(regions[0].Holes).To(BeEmpty())
	})

	It("finds the hole in a ring", func() {
		regions := dungeondraft.MaskRegions(mask("###", "#.#", "###"))
		Expect(regions).To(HaveLen(1))
		Expect(regions[0].Holes).To(HaveLen(1))
		Expect(regions[0].Holes[0]).To(ConsistOf([2]int{1, 1}, [2]int{2, 1}, [2]int{2, 2}, [2]int{1, 2}))
	})

	It("separates areas, and keeps an island in a hole apart from the ring around it", func() {
		regions := dungeondraft.MaskRegions(mask("#.#", "...", "#.#"))
		Expect(regions).To(HaveLen(4))

		regions = dungeondraft.MaskRegions(mask("#####", "#...#", "#.#.#", "#...#", "#####"))
		Expect(regions).To(HaveLen(2))
		holes := 0
		for _, r := range regions {
			holes += len(r.Holes)
		}
		Expect(holes).To(Equal(1))
	})

	It("keeps pixels that touch diagonally apart", func() {
		regions := dungeondraft.MaskRegions(mask("#.", ".#"))
		Expect(regions).To(HaveLen(2))
	})

	It("finds nothing in an empty mask", func() {
		Expect(dungeondraft.MaskRegions(mask("...", "..."))).To(BeEmpty())
	})
})
