package scenes

import (
	"errors"
	"fmt"
	"math"

	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
)

// DiagonalRule is how a ruler counts the squares of a battle map.
type DiagonalRule string

// Diagonal rule constants.
const (
	DiagonalOneSquare   DiagonalRule = "one-square"  // DiagonalOneSquare counts every diagonal step as one square, the default.
	DiagonalAlternating DiagonalRule = "alternating" // DiagonalAlternating counts diagonal steps as 1, 2, 1, 2, ...
	DiagonalStraight    DiagonalRule = "straight"    // DiagonalStraight measures the straight line.
)

// DefaultFeetPerSquare is the size of a grid square when a campaign doesn't say.
const DefaultFeetPerSquare = 5

// MaxFeetPerSquare is the largest grid square, a mile.
const MaxFeetPerSquare = 5280

// ErrInvalidRuler is returned for distance settings or a ruler that don't make sense.
var ErrInvalidRuler = errors.New("invalid ruler")

// Ruler is how the campaign being played measures distance.
type Ruler struct {
	Diagonal      DiagonalRule
	FeetPerSquare float64
}

// NewRuler returns the ruler of the settings, where empty and 0 are the defaults.
func NewRuler(rule DiagonalRule, feetPerSquare float64) Ruler {
	if rule == "" {
		rule = DiagonalOneSquare
	}
	if feetPerSquare == 0 {
		feetPerSquare = DefaultFeetPerSquare
	}

	return Ruler{Diagonal: rule, FeetPerSquare: feetPerSquare}
}

// Validate checks the settings.
func (r Ruler) Validate() error {
	switch r.Diagonal {
	case DiagonalOneSquare, DiagonalAlternating, DiagonalStraight:
	default:
		return fmt.Errorf("%w: unknown diagonal rule %q", ErrInvalidRuler, r.Diagonal)
	}
	if math.IsNaN(r.FeetPerSquare) || r.FeetPerSquare <= 0 || r.FeetPerSquare > MaxFeetPerSquare {
		return fmt.Errorf("%w: a square is more than 0 and at most %d feet", ErrInvalidRuler, MaxFeetPerSquare)
	}

	return nil
}

// Ping points at a spot of a battle map.
type Ping struct {
	Position    vectors.Vector2D
	InitiatorID string
	Name        string
}

// MaxMeasureIDLength bounds the ID a screen gives its ruler.
const MaxMeasureIDLength = 64

// Measurement is a ruler somebody shows to others.
type Measurement struct {
	ID         string // Chosen by the screen, one per drag
	Start, End vectors.Vector2D
	Done       bool // The ruler was let go
	Name       string
}
