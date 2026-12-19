package dungeondraft

import "slices"

// corner is a corner of a mask pixel.
type corner struct{ x, y int }

// region is the outline of an area of a mask, and the holes in it. Corners are in pixels from the top left.
type region struct {
	outline []corner
	holes   [][]corner
}

// maskRegions finds the outlines of the areas of set pixels in a mask of w x h pixels, the pixel (x, y) being
// mask[y*w+x].
func maskRegions(mask []bool, w, h int) []region {
	set := func(x, y int) bool { return x >= 0 && y >= 0 && x < w && y < h && mask[y*w+x] }

	// Every side of a set pixel that faces an empty one, walked so the set pixel is on the right
	next := map[corner][]corner{}
	edge := func(from, to corner) { next[from] = append(next[from], to) }
	for y := range h {
		for x := range w {
			if !set(x, y) {
				continue
			}
			if !set(x, y-1) {
				edge(corner{x, y}, corner{x + 1, y})
			}
			if !set(x+1, y) {
				edge(corner{x + 1, y}, corner{x + 1, y + 1})
			}
			if !set(x, y+1) {
				edge(corner{x + 1, y + 1}, corner{x, y + 1})
			}
			if !set(x-1, y) {
				edge(corner{x, y + 1}, corner{x, y})
			}
		}
	}

	var loops [][]corner
	for start := range next {
		for len(next[start]) > 0 {
			from, to := start, take(next, start, corner{})
			points := []corner{from}
			for to != start {
				points = append(points, to)
				// Two edges leave a corner where two set pixels touch diagonally
				from, to = to, take(next, to, corner{x: to.x - from.x, y: to.y - from.y})
			}
			loops = append(loops, simplify(points))
		}
	}

	return assemble(loops)
}

// take removes an edge leaving a corner. With two to choose from, it takes the one turning the most to the right of
// the direction travelled, which keeps pixels that only touch diagonally apart.
func take(next map[corner][]corner, from, direction corner) corner {
	options := next[from]
	pick, best := 0, -2
	for i, o := range options {
		// In y-down coordinates a positive cross product is a turn to the right
		if cross := direction.x*(o.y-from.y) - direction.y*(o.x-from.x); cross > best {
			pick, best = i, cross
		}
	}
	chosen := options[pick]
	next[from] = slices.Delete(options, pick, pick+1)

	return chosen
}

// simplify drops the corners that lie on a straight line.
func simplify(points []corner) []corner {
	var result []corner
	for i, p := range points {
		before, after := points[(i+len(points)-1)%len(points)], points[(i+1)%len(points)]
		straight := (p.x-before.x)*(after.y-p.y) == (p.y-before.y)*(after.x-p.x)
		if !straight {
			result = append(result, p)
		}
	}

	return result
}

// area is twice the signed area of a loop: positive for the outline of an area (set pixels on the right), negative
// for a hole.
func area(points []corner) int {
	sum := 0
	for i, p := range points {
		q := points[(i+1)%len(points)]
		sum += p.x*q.y - q.x*p.y
	}

	return sum
}

// assemble makes regions of loops: every outline with the holes inside it.
func assemble(loops [][]corner) []region {
	var regions []region
	var holes [][]corner
	for _, l := range loops {
		if len(l) < 3 {
			continue
		}
		if area(l) > 0 {
			regions = append(regions, region{outline: l})
		} else {
			holes = append(holes, l)
		}
	}

	for _, hole := range holes {
		// The pixel next to the first side of the hole is inside the area the hole is in
		a, b := hole[0], hole[1]
		x, y := sideOfEdge(a, b)

		owner, ownerArea := -1, 0
		for i, r := range regions {
			if inside(r.outline, x, y) && (owner < 0 || area(r.outline) < ownerArea) {
				owner, ownerArea = i, area(r.outline)
			}
		}
		if owner >= 0 {
			regions[owner].holes = append(regions[owner].holes, hole)
		}
	}

	return regions
}

// sideOfEdge returns the center of the pixel on the right of an axis aligned edge.
func sideOfEdge(a, b corner) (x, y float64) {
	mx, my := float64(a.x+b.x)/2, float64(a.y+b.y)/2
	// Right of the direction travelled, in y-down coordinates: (dx, dy) turns to (-dy, dx)
	dx, dy := b.x-a.x, b.y-a.y
	switch {
	case dx > 0:
		return mx, my + 0.5
	case dx < 0:
		return mx, my - 0.5
	case dy > 0:
		return mx - 0.5, my
	default:
		return mx + 0.5, my
	}
}

// inside reports whether a point that isn't on the outline is inside it.
func inside(outline []corner, x, y float64) bool {
	in := false
	for i, p := range outline {
		q := outline[(i+1)%len(outline)]
		if (float64(p.y) > y) != (float64(q.y) > y) {
			cross := float64(p.x) + (y-float64(p.y))*float64(q.x-p.x)/float64(q.y-p.y)
			if x < cross {
				in = !in
			}
		}
	}

	return in
}
