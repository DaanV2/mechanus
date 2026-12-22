package vectors

// Vector2D represents a two-dimensional vector with X and Y coordinates.
type Vector2D struct {
	X float64 `json:"x"` // X coordinate
	Y float64 `json:"y"` // Y coordinate
}

// InPolygon reports whether the point lies inside the polygon with the given corners, by the even-odd rule.
func (v Vector2D) InPolygon(corners []Vector2D) bool {
	inside := false
	for i, a := range corners {
		b := corners[(i+1)%len(corners)]
		// The edge crosses the point's height, and does so right of the point
		if (a.Y > v.Y) != (b.Y > v.Y) && v.X < a.X+(v.Y-a.Y)/(b.Y-a.Y)*(b.X-a.X) {
			inside = !inside
		}
	}

	return inside
}
