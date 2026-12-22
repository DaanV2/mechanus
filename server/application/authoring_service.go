package application

import (
	"context"
	"fmt"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
)

// ConfigAuthor reads scene and room configuration for editing and writes it back. A revision identifies the content
// that was read: writing with another one fails with [scenes.ErrConfigChanged], writing with an empty one creates.
type ConfigAuthor interface {
	ReadSceneConfig(ctx context.Context, sceneID string) (*scenes.Config, string, error)
	WriteSceneConfig(ctx context.Context, cfg *scenes.Config, revision string) (string, error)
	ReadRoomConfig(ctx context.Context) (*devices.Room, string, error)
	WriteRoomConfig(ctx context.Context, room *devices.Room, revision string) (string, error)
}

// AuthoringService creates and edits the authored scenes and room.
type AuthoringService struct {
	configs ConfigAuthor
}

// NewAuthoringService creates a new AuthoringService.
func NewAuthoringService(configs ConfigAuthor) *AuthoringService {
	return &AuthoringService{configs: configs}
}

// Scene returns the configuration of a scene and its revision.
func (s *AuthoringService) Scene(ctx context.Context, sceneID string) (*scenes.Config, string, error) {
	return s.configs.ReadSceneConfig(ctx, sceneID)
}

// Room returns the authored room, without the paired devices, and its revision.
func (s *AuthoringService) Room(ctx context.Context) (*devices.Room, string, error) {
	return s.configs.ReadRoomConfig(ctx)
}

// SaveScene validates the configuration and writes it to its file, returning the new revision. The active scene keeps
// what it was activated with.
func (s *AuthoringService) SaveScene(ctx context.Context, cfg *scenes.Config, revision string) (string, error) {
	ctx, span := startSpan(ctx, "authoring.SaveScene", attrSceneID.String(cfg.ID))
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

// SaveRoom validates the room and writes it to its file, returning the new revision.
func (s *AuthoringService) SaveRoom(ctx context.Context, room *devices.Room, revision string) (string, error) {
	ctx, span := startSpan(ctx, "authoring.SaveRoom")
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
