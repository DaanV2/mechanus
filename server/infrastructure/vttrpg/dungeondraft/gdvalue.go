package dungeondraft

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// gdVector is a Godot Vector2, which the map file stores as the string "Vector2( 1, 2 )".
type gdVector struct{ X, Y float64 }

// UnmarshalJSON reads a Vector2 string.
func (v *gdVector) UnmarshalJSON(data []byte) error {
	values, err := gdNumbers(data, "Vector2")
	if err != nil {
		return err
	}
	if len(values) != 2 {
		return fmt.Errorf("%w: a Vector2 has 2 numbers, got %d", ErrInvalidMap, len(values))
	}
	v.X, v.Y = values[0], values[1]

	return nil
}

// gdArray is a Godot pool array (PoolByteArray, PoolIntArray, PoolRealArray, PoolVector2Array), stored as a string
// with its numbers: "PoolIntArray( 1, 2, 3 )".
type gdArray []float64

// UnmarshalJSON reads a pool array string.
func (a *gdArray) UnmarshalJSON(data []byte) error {
	values, err := gdNumbers(data, "Pool")
	*a = values

	return err
}

// points reads the array as the x, y pairs of a PoolVector2Array.
func (a gdArray) points() []gdVector {
	result := make([]gdVector, 0, len(a)/2)
	for i := 0; i+1 < len(a); i += 2 {
		result = append(result, gdVector{X: a[i], Y: a[i+1]})
	}

	return result
}

// gdNumbers reads the numbers of a Godot value string, such as "Vector2( 1, 2 )" or "PoolIntArray( 1, 2 )".
func gdNumbers(data []byte, kind string) ([]float64, error) {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("%w: expected a %s string: %w", ErrInvalidMap, kind, err)
	}
	if !strings.HasPrefix(s, kind) {
		return nil, fmt.Errorf("%w: expected a %s, got %q", ErrInvalidMap, kind, shorten(s))
	}
	open, closing := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if open < 0 || closing < open {
		return nil, fmt.Errorf("%w: %q is not a %s", ErrInvalidMap, shorten(s), kind)
	}

	body := strings.TrimSpace(s[open+1 : closing])
	if body == "" {
		return nil, nil
	}
	parts := strings.Split(body, ",")
	values := make([]float64, 0, len(parts))
	for _, part := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return nil, fmt.Errorf("%w: %q: %w", ErrInvalidMap, shorten(s), err)
		}
		values = append(values, f)
	}

	return values, nil
}

func shorten(s string) string {
	const limit = 40
	if len(s) > limit {
		return s[:limit] + "..."
	}

	return s
}
