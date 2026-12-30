package dungeondraft

// Region is the outline of an area and its holes, for tests.
type Region struct {
	Outline [][2]int
	Holes   [][][2]int
}

// MaskRegions exposes maskRegions to the tests.
func MaskRegions(mask []bool, w, h int) []Region {
	conv := func(points []corner) [][2]int {
		result := make([][2]int, 0, len(points))
		for _, p := range points {
			result = append(result, [2]int{p.x, p.y})
		}

		return result
	}

	result := make([]Region, 0, 4)
	for _, r := range maskRegions(mask, w, h) {
		out := Region{Outline: conv(r.outline)}
		for _, hole := range r.holes {
			out.Holes = append(out.Holes, conv(hole))
		}
		result = append(result, out)
	}

	return result
}

// MergeEntities is exported for the tests: the tavern only has props on one layer.
var MergeEntities = mergeEntities
