package authoring

import (
	"context"
	"fmt"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/application/services/authoring")

// ConfigAuthor reads scene and room configuration for editing and writes it back. A revision identifies the content
// that was read: writing with another one fails with [scenes.ErrConfigChanged], writing with an empty one creates.
type ConfigAuthor interface {
	ReadSceneConfig(ctx context.Context, sceneID string) (*scenes.Config, string, error)
	WriteSceneConfig(ctx context.Context, cfg *scenes.Config, revision string) (string, error)
	DeleteSceneConfig(ctx context.Context, sceneID, revision string) error
	ReadRoomConfig(ctx context.Context) (*devices.Room, string, error)
	WriteRoomConfig(ctx context.Context, room *devices.Room, revision string) (string, error)
}

// PlayedScenes drops a scene from play: it refuses the one being played, calls remove, and forgets what was saved
// of the scene.
type PlayedScenes interface {
	Remove(ctx context.Context, sceneID string, remove func(context.Context) error) error
}

// Service creates, edits and deletes the authored scenes and room.
type Service struct {
	configs ConfigAuthor
	played  PlayedScenes
}

// NewService creates a new Service.
func NewService(configs ConfigAuthor, played PlayedScenes) *Service {
	return &Service{configs: configs, played: played}
}

// Scene returns the configuration of a scene and its revision.
func (s *Service) Scene(ctx context.Context, sceneID string) (*scenes.Config, string, error) {
	return s.configs.ReadSceneConfig(ctx, sceneID)
}

// Room returns the authored room, without the paired devices, and its revision.
func (s *Service) Room(ctx context.Context) (*devices.Room, string, error) {
	return s.configs.ReadRoomConfig(ctx)
}

// SaveScene validates the configuration and writes it to its file, returning the new revision. The active scene keeps
// what it was activated with.
func (s *Service) SaveScene(ctx context.Context, cfg *scenes.Config, revision string) (string, error) {
	ctx, span := tracer.Start(ctx, "authoring.SaveScene", trace.WithAttributes(semconv.SceneID.String(cfg.ID)))
	defer span.End()

	if err := cfg.Validate(); err != nil {
		return "", err
	}
	result, err := s.configs.WriteSceneConfig(ctx, cfg, revision)
	if err != nil {
		xtrace.Fail(span, err)

		return "", fmt.Errorf("saving scene %q: %w", cfg.ID, err)
	}

	return result, nil
}

// DeleteScene removes the file of a scene that still has the given revision, and what was saved of it during play.
func (s *Service) DeleteScene(ctx context.Context, sceneID, revision string) error {
	ctx, span := tracer.Start(ctx, "authoring.DeleteScene", trace.WithAttributes(semconv.SceneID.String(sceneID)))
	defer span.End()

	err := s.played.Remove(ctx, sceneID, func(ctx context.Context) error {
		return s.configs.DeleteSceneConfig(ctx, sceneID, revision)
	})
	if err != nil {
		xtrace.Fail(span, err)

		return fmt.Errorf("deleting scene %q: %w", sceneID, err)
	}

	return nil
}

// SaveRoom validates the room and writes it to its file, returning the new revision.
func (s *Service) SaveRoom(ctx context.Context, room *devices.Room, revision string) (string, error) {
	ctx, span := tracer.Start(ctx, "authoring.SaveRoom")
	defer span.End()

	if err := room.Validate(); err != nil {
		return "", err
	}
	result, err := s.configs.WriteRoomConfig(ctx, room, revision)
	if err != nil {
		xtrace.Fail(span, err)

		return "", fmt.Errorf("saving the room: %w", err)
	}

	return result, nil
}
