// Package primitives changes and reads the resource bars and condition tags of a game. It decides who may see and
// change what, and where a value is kept: by the character of an entity, else by the active scene.
package primitives

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/application/services/primitives")

// Service changes and reads bars and conditions.
type Service struct {
	scenes     *appscenes.SceneService
	characters *characters.Service
	campaigns  *campaigns.Service
}

// NewService creates a new Service.
func NewService(sceneService *appscenes.SceneService, characterService *characters.Service, campaignService *campaigns.Service) *Service {
	return &Service{scenes: sceneService, characters: characterService, campaigns: campaignService}
}

// Entity is an entity of the active scene with the bars and conditions the caller may see.
type Entity struct {
	appscenes.ActiveEntity

	Controlled bool // Whether the caller is one of its controllers
	Shown      scenes.ShownValues
}

// Entities returns the entities of the active scene with what the caller may see of their values, and the definitions
// of the campaign. A GM gets every entity, anyone else only the ones they control, without bars for GMs only.
func (s *Service) Entities(ctx context.Context, caller campaigns.Caller) ([]Entity, scenes.Definitions, error) {
	campaignID, _, entities := s.scenes.Playing()
	if campaignID == "" {
		return nil, scenes.Definitions{}, nil
	}
	definitions, err := s.campaigns.Definitions(ctx, campaignID)
	if err != nil {
		return nil, scenes.Definitions{}, err
	}
	if !caller.GM {
		definitions.Bars = slices.DeleteFunc(slices.Clone(definitions.Bars), func(b scenes.BarDefinition) bool { return b.Visibility == scenes.BarGM })
	}

	result := []Entity{}
	for i := range entities {
		e := entities[i]
		controlled := slices.Contains(e.ControlledBy, caller.UserID)
		if !caller.GM && !controlled {
			continue
		}
		values := e.Values
		if e.CharacterID != "" {
			if values, err = s.characters.CharacterValues(ctx, e.CharacterID); err != nil {
				return nil, scenes.Definitions{}, fmt.Errorf("reading the values of character %q: %w", e.CharacterID, err)
			}
		}
		shown := definitions.Show(values, func(scenes.BarVisibility) bool { return true })
		result = append(result, Entity{ActiveEntity: e, Controlled: controlled, Shown: shown})
	}

	return result, definitions, nil
}

// SetBar sets the value of a bar of an entity, or takes the bar away with a nil value.
func (s *Service) SetBar(ctx context.Context, caller campaigns.Caller, entityID, barID string, value *scenes.BarValue) error {
	return s.change(ctx, caller, entityID, func(definitions scenes.Definitions) error {
		// A bar the caller may not see is answered like one that doesn't exist
		if bar, ok := definitions.Bar(barID); !ok || (!caller.GM && bar.Visibility == scenes.BarGM) {
			return fmt.Errorf("%q: %w", barID, scenes.ErrBarNotFound)
		}

		return nil
	}, func(values *scenes.EntityValues) error {
		if value == nil {
			values.RemoveBar(barID)

			return nil
		}

		return values.SetBar(barID, *value)
	})
}

// SetCondition attaches a condition to an entity with a counter of rounds (0 for none), or takes it away with a nil
// counter.
func (s *Service) SetCondition(ctx context.Context, caller campaigns.Caller, entityID, conditionID string, rounds *int) error {
	return s.change(ctx, caller, entityID, func(definitions scenes.Definitions) error {
		if !definitions.HasCondition(conditionID) {
			return fmt.Errorf("%q: %w", conditionID, scenes.ErrConditionNotFound)
		}

		return nil
	}, func(values *scenes.EntityValues) error {
		if rounds == nil {
			values.RemoveCondition(conditionID)

			return nil
		}

		return values.SetCondition(conditionID, *rounds)
	})
}

// change applies a change to the values of an entity of the active scene, where they are kept. check refuses what the
// campaign does not define.
func (s *Service) change(ctx context.Context, caller campaigns.Caller, entityID string, check func(scenes.Definitions) error, apply func(*scenes.EntityValues) error) error {
	ctx, span := tracer.Start(ctx, "primitives.Change", trace.WithAttributes(semconv.EntityID.String(entityID)))
	defer span.End()
	campaignID, ref, entities := s.scenes.Playing()
	if ref.SceneID == "" {
		return appscenes.ErrNoActiveScene
	}
	i := slices.IndexFunc(entities, func(e appscenes.ActiveEntity) bool { return e.ID == entityID })
	// An entity that doesn't exist is one a player doesn't control, so hidden entities can't be probed for
	if !caller.GM && (i < 0 || !slices.Contains(entities[i].ControlledBy, caller.UserID)) {
		return fmt.Errorf("%q: %w", entityID, scenes.ErrNotController)
	}
	if i < 0 {
		return fmt.Errorf("%q: %w", entityID, scenes.ErrEntityNotFound)
	}
	definitions, err := s.campaigns.Definitions(ctx, campaignID)
	if err != nil {
		xtrace.Fail(span, err)

		return err
	}
	if err := check(definitions); err != nil {
		return err
	}

	if id := entities[i].CharacterID; id != "" {
		err := s.characters.ChangeValues(ctx, []string{id}, func(values *scenes.EntityValues) (bool, error) {
			return true, apply(values)
		})
		if err != nil && !errors.Is(err, scenes.ErrInvalidValue) {
			xtrace.Fail(span, err)
		}

		return err
	}
	userID := ""
	if !caller.GM {
		userID = caller.UserID
	}
	_, err = s.scenes.ChangeEntityValues(ctx, ref.SceneID, entityID, userID, apply)

	return err
}

// NextRound lowers every round counter in the active scene. Conditions that run out are removed.
func (s *Service) NextRound(ctx context.Context) error {
	ctx, span := tracer.Start(ctx, "primitives.NextRound")
	defer span.End()

	_, ref, entities := s.scenes.Playing()
	if ref.SceneID == "" {
		return appscenes.ErrNoActiveScene
	}
	// Once per character, also when two entities are linked to it
	var ids []string
	for i := range entities {
		if id := entities[i].CharacterID; id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	// The characters first, as that can fail and then nothing has changed
	if len(ids) > 0 {
		err := s.characters.ChangeValues(ctx, ids, func(values *scenes.EntityValues) (bool, error) {
			return values.NextRound(), nil
		})
		if err != nil {
			err = fmt.Errorf("lowering the round counters of characters: %w", err)
			xtrace.Fail(span, err)

			return err
		}
	}
	_, err := s.scenes.NextRound(ctx)

	return err
}

// Definitions returns the bars and conditions of a campaign.
func (s *Service) Definitions(ctx context.Context, campaignID string) (scenes.Definitions, error) {
	return s.campaigns.Definitions(ctx, campaignID)
}

// SetDefinitions replaces the bars and conditions of a campaign. One without an id is new and gets one, any other id
// must be in use already.
func (s *Service) SetDefinitions(ctx context.Context, campaignID string, next scenes.Definitions) (scenes.Definitions, error) {
	current, err := s.campaigns.Definitions(ctx, campaignID)
	if err != nil {
		return scenes.Definitions{}, err
	}
	for i := range next.Bars {
		if id := next.Bars[i].ID; id == "" {
			next.Bars[i].ID = uuid.NewString()
		} else if _, ok := current.Bar(id); !ok {
			return scenes.Definitions{}, fmt.Errorf("%w: unknown bar id %q", scenes.ErrInvalidDefinition, id)
		}
	}
	for i := range next.Conditions {
		if id := next.Conditions[i].ID; id == "" {
			next.Conditions[i].ID = uuid.NewString()
		} else if !current.HasCondition(id) {
			return scenes.Definitions{}, fmt.Errorf("%w: unknown condition id %q", scenes.ErrInvalidDefinition, id)
		}
	}
	if err := s.campaigns.SetDefinitions(ctx, campaignID, next); err != nil {
		return scenes.Definitions{}, err
	}

	return next, nil
}
