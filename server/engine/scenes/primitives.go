package scenes

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// BarVisibility says who sees the values of a resource bar.
type BarVisibility string

// Bar visibility constants.
const (
	BarEveryone BarVisibility = "everyone" // BarEveryone is seen by whoever sees the entity.
	BarOwner    BarVisibility = "owner"    // BarOwner is seen by the users who control the entity, and GMs.
	BarGM       BarVisibility = "gm"       // BarGM is seen by GMs only.
)

const (
	// MaxBarValue is the largest value of a bar, in both directions.
	MaxBarValue = 1_000_000
	// MaxRounds is the longest round counter of a condition.
	MaxRounds = 1000
	// maxDefinitions is the most bars, and the most conditions, a campaign may define.
	maxDefinitions = 50
	// maxDefinitionName is the longest name of a bar or condition, in bytes.
	maxDefinitionName = 64
)

var (
	// ErrInvalidDefinition is returned for a bar or condition definition that can not be saved.
	ErrInvalidDefinition = errors.New("invalid bar or condition definition")
	// ErrInvalidValue is returned for a bar value or round counter that is out of range.
	ErrInvalidValue = errors.New("invalid value")
	// ErrBarNotFound is returned for a bar the campaign does not define, or that the caller may not see.
	ErrBarNotFound = errors.New("bar not found")
	// ErrConditionNotFound is returned for a condition the campaign does not define.
	ErrConditionNotFound = errors.New("condition not found")
	// ErrEntityLinked is returned when the values of an entity are kept by its character.
	ErrEntityLinked = errors.New("the entity is linked to a character")

	iconName = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)
)

// BarDefinition is a resource bar a campaign defines, such as hit points.
type BarDefinition struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	Visibility BarVisibility `json:"visibility"`
}

// ConditionDefinition is a condition tag a campaign defines, such as poisoned.
type ConditionDefinition struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"` // Name of an icon that ships with the client
}

// Definitions are the bars and conditions of a campaign.
type Definitions struct {
	Bars       []BarDefinition       `json:"bars,omitempty"`
	Conditions []ConditionDefinition `json:"conditions,omitempty"`
}

// Bar returns the definition of a bar.
func (d Definitions) Bar(id string) (BarDefinition, bool) {
	i := slices.IndexFunc(d.Bars, func(b BarDefinition) bool { return b.ID == id })
	if i < 0 {
		return BarDefinition{}, false
	}

	return d.Bars[i], true
}

// HasCondition reports whether the condition is defined.
func (d Definitions) HasCondition(id string) bool {
	return slices.ContainsFunc(d.Conditions, func(c ConditionDefinition) bool { return c.ID == id })
}

// Check validates the definitions, which must have their IDs. Names are trimmed.
func (d Definitions) Check() error {
	if len(d.Bars) > maxDefinitions || len(d.Conditions) > maxDefinitions {
		return fmt.Errorf("%w: more than %d of one kind", ErrInvalidDefinition, maxDefinitions)
	}

	seen := map[string]bool{}
	check := func(id, name string) error {
		switch {
		case id == "" || seen[id]:
			return fmt.Errorf("%w: missing or repeated id %q", ErrInvalidDefinition, id)
		case strings.TrimSpace(name) == "" || len(name) > maxDefinitionName:
			return fmt.Errorf("%w: a name has 1 to %d characters", ErrInvalidDefinition, maxDefinitionName)
		}
		seen[id] = true

		return nil
	}
	for _, b := range d.Bars {
		if err := check(b.ID, b.Name); err != nil {
			return err
		}
		if b.Visibility != BarEveryone && b.Visibility != BarOwner && b.Visibility != BarGM {
			return fmt.Errorf("%w: unknown visibility %q", ErrInvalidDefinition, b.Visibility)
		}
	}
	for _, c := range d.Conditions {
		if err := check(c.ID, c.Name); err != nil {
			return err
		}
		if !iconName.MatchString(c.Icon) {
			return fmt.Errorf("%w: invalid icon %q", ErrInvalidDefinition, c.Icon)
		}
	}

	return nil
}

// BarValue is how full a bar of an entity is.
type BarValue struct {
	Current int `json:"current"`
	Max     int `json:"max"`
}

// Validate checks both numbers are within range. Current may be below zero or above max.
func (v BarValue) Validate() error {
	if v.Max < 0 || v.Max > MaxBarValue || v.Current < -MaxBarValue || v.Current > MaxBarValue {
		return fmt.Errorf("%w: %d / %d", ErrInvalidValue, v.Current, v.Max)
	}

	return nil
}

// EntityValues are the bars and conditions of one entity or character, by definition ID.
type EntityValues struct {
	Bars map[string]BarValue `json:"bars,omitempty"`
	// Conditions maps to the rounds left, 0 for a condition without a counter.
	Conditions map[string]int `json:"conditions,omitempty"`
}

// IsEmpty reports whether there are no values at all.
func (v EntityValues) IsEmpty() bool {
	return len(v.Bars) == 0 && len(v.Conditions) == 0
}

// Clone returns a copy that shares nothing with v.
func (v EntityValues) Clone() EntityValues {
	return EntityValues{Bars: maps.Clone(v.Bars), Conditions: maps.Clone(v.Conditions)}
}

// SetBar sets the value of a bar.
func (v *EntityValues) SetBar(id string, value BarValue) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if v.Bars == nil {
		v.Bars = map[string]BarValue{}
	}
	v.Bars[id] = value

	return nil
}

// RemoveBar takes a bar away.
func (v *EntityValues) RemoveBar(id string) {
	delete(v.Bars, id)
}

// SetCondition attaches a condition with a counter of rounds, 0 for none.
func (v *EntityValues) SetCondition(id string, rounds int) error {
	if rounds < 0 || rounds > MaxRounds {
		return fmt.Errorf("%w: %d rounds", ErrInvalidValue, rounds)
	}
	if v.Conditions == nil {
		v.Conditions = map[string]int{}
	}
	v.Conditions[id] = rounds

	return nil
}

// RemoveCondition takes a condition away.
func (v *EntityValues) RemoveCondition(id string) {
	delete(v.Conditions, id)
}

// NextRound lowers every round counter, and removes the conditions that run out. It reports whether anything changed.
func (v *EntityValues) NextRound() bool {
	changed := false
	for id, rounds := range v.Conditions {
		if rounds == 0 {
			continue // No counter
		}
		changed = true
		if rounds == 1 {
			delete(v.Conditions, id)
		} else {
			v.Conditions[id] = rounds - 1
		}
	}

	return changed
}

// ShownValues are the bars and conditions of an entity as one viewer sees them, in the order they are defined.
type ShownValues struct {
	Bars       []ShownBar
	Conditions []ShownCondition
}

// ShownBar is a bar of an entity.
type ShownBar struct {
	ID         string
	Name       string
	Visibility BarVisibility
	BarValue
}

// ShownCondition is a condition of an entity.
type ShownCondition struct {
	ID     string
	Name   string
	Icon   string
	Rounds int // 0 for a condition without a counter
}

// IsEmpty reports whether there is nothing to show.
func (s ShownValues) IsEmpty() bool {
	return len(s.Bars) == 0 && len(s.Conditions) == 0
}

// Show returns the values that are still defined and whose bar visibility passes see.
func (d Definitions) Show(v EntityValues, see func(BarVisibility) bool) ShownValues {
	var shown ShownValues
	for _, b := range d.Bars {
		if value, ok := v.Bars[b.ID]; ok && see(b.Visibility) {
			shown.Bars = append(shown.Bars, ShownBar{ID: b.ID, Name: b.Name, Visibility: b.Visibility, BarValue: value})
		}
	}
	for _, c := range d.Conditions {
		if rounds, ok := v.Conditions[c.ID]; ok {
			shown.Conditions = append(shown.Conditions, ShownCondition{ID: c.ID, Name: c.Name, Icon: c.Icon, Rounds: rounds})
		}
	}

	return shown
}

// ChangeValues changes the values the state keeps of an entity that isn't linked to a character.
func (s *State) ChangeValues(entityID string, change func(*EntityValues) error) error {
	es, ok := s.Entities[entityID]
	if !ok || es.Removed {
		return fmt.Errorf("%q: %w", entityID, ErrEntityNotFound)
	}
	if es.CharacterID != "" {
		return fmt.Errorf("%q: %w", entityID, ErrEntityLinked)
	}
	values := s.Values[entityID].Clone()
	if err := change(&values); err != nil {
		return err
	}
	if values.IsEmpty() {
		delete(s.Values, entityID)

		return nil
	}
	if s.Values == nil {
		s.Values = map[string]EntityValues{}
	}
	s.Values[entityID] = values

	return nil
}

// NextRound lowers the round counters of the entities that are present and not linked to a character.
func (s *State) NextRound() {
	for id, es := range s.Entities {
		if es.Removed || es.CharacterID != "" {
			continue
		}
		values := s.Values[id].Clone()
		if values.NextRound() {
			s.Values[id] = values
		}
	}
}
