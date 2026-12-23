package grpc

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	scenesv1 "github.com/DaanV2/mechanus/server/proto/scenes/v1"
	"github.com/DaanV2/mechanus/server/proto/scenes/v1/scenesv1connect"
)

var _ scenesv1connect.SceneServiceHandler = &SceneServiceHandler{}

var (
	// ErrCharacterNotFound is returned when an entity is linked to a character that does not exist.
	ErrCharacterNotFound = errors.New("character not found")
)

const (
	SceneLogger logging.Prefixed = "grpc-scenes"
)

// DeviceStatuses reports the health / connection status of the devices in the room, see [application.DeviceMonitor].
type DeviceStatuses interface {
	Statuses(ctx context.Context) ([]devices.Status, error)
}

// ConfigErrors reports authored config files that could not be loaded, see [scenestore.ConfigStore.Errors].
type ConfigErrors interface {
	Errors() []scenestore.FileError
}

// SceneServiceHandler implements the scenes gRPC service, the GM's control over the active scene.
type SceneServiceHandler struct {
	scenes       *appscenes.SceneService
	devices      DeviceStatuses
	configErrors ConfigErrors
	characters   *application.CharacterService
	users        *users.Service
	campaigns    *campaigns.Service
}

// NewSceneServiceHandler creates a new SceneServiceHandler.
func NewSceneServiceHandler(sceneService *appscenes.SceneService, deviceStatuses DeviceStatuses, configErrors ConfigErrors, characters *application.CharacterService, userService *users.Service, camps *campaigns.Service) *SceneServiceHandler {
	return &SceneServiceHandler{
		scenes:       sceneService,
		devices:      deviceStatuses,
		configErrors: configErrors,
		characters:   characters,
		users:        userService,
		campaigns:    camps,
	}
}

// List implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) List(ctx context.Context, _ *connect.Request[scenesv1.ListScenesRequest]) (*connect.Response[scenesv1.ListScenesResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return s.list(ctx)
}

// list returns the authored scenes and the errors of their files, the caller has done the checks.
func (s *SceneServiceHandler) list(ctx context.Context) (*connect.Response[scenesv1.ListScenesResponse], error) {
	cfgs, err := s.scenes.Scenes(ctx)
	if err != nil {
		// Broken scene files are skipped, the readable ones are still listed
		SceneLogger.From(ctx).Warn("some scene configs could not be read", "error", err)
	}

	result := make([]*scenesv1.Scene, 0, len(cfgs))
	for _, cfg := range cfgs {
		result = append(result, toScene(cfg))
	}

	fileErrs := s.configErrors.Errors()
	configErrs := make([]*scenesv1.ConfigFileError, 0, len(fileErrs))
	for _, e := range fileErrs {
		configErrs = append(configErrs, &scenesv1.ConfigFileError{File: e.File, Message: e.Message})
	}

	return connect.NewResponse(&scenesv1.ListScenesResponse{Scenes: result, ConfigErrors: configErrs}), nil
}

// SwitchCampaign implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SwitchCampaign(ctx context.Context, req *connect.Request[scenesv1.SwitchCampaignRequest]) (*connect.Response[scenesv1.SwitchCampaignResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	campaignID := strings.TrimSpace(req.Msg.GetCampaignId())
	if campaignID == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, appscenes.ErrNoCampaign)
	}
	if _, err := s.campaigns.Get(ctx, campaignID); err != nil {
		if persistence.IsNotExist(err) {
			return nil, connect.NewError(connect.CodeNotFound, ErrCampaignNotFound)
		}
		SceneLogger.From(ctx, "campaignId", campaignID).Error("could not read the campaign", "error", err)

		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return s.switchCampaign(ctx, campaignID)
}

// switchCampaign starts playing the campaign, the caller has done the checks.
func (s *SceneServiceHandler) switchCampaign(ctx context.Context, campaignID string) (*connect.Response[scenesv1.SwitchCampaignResponse], error) {
	logger := SceneLogger.From(ctx, "campaignId", campaignID)

	t, err := s.scenes.SwitchCampaign(ctx, campaignID)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not switch campaign", "error", err)

		return nil, failed
	}
	logger.Info("switched campaign", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SwitchCampaignResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// Activate implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) Activate(ctx context.Context, req *connect.Request[scenesv1.ActivateSceneRequest]) (*connect.Response[scenesv1.ActivateSceneResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return s.activate(ctx, strings.TrimSpace(req.Msg.GetSceneId()), req.Msg.GetVariantId())
}

// activate makes the scene the active one, the caller has done the checks.
func (s *SceneServiceHandler) activate(ctx context.Context, sceneID, variantID string) (*connect.Response[scenesv1.ActivateSceneResponse], error) {
	logger := SceneLogger.From(ctx, "sceneId", sceneID, "variantId", variantID)

	t, err := s.scenes.Activate(ctx, sceneID, variantID)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not activate scene", "error", err)

		return nil, failed
	}
	logger.Info("activated scene", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.ActivateSceneResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// SetVariant implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SetVariant(ctx context.Context, req *connect.Request[scenesv1.SetVariantRequest]) (*connect.Response[scenesv1.SetVariantResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return s.setVariant(ctx, req.Msg.GetVariantId())
}

// setVariant switches the variant of the active scene, the caller has done the checks.
func (s *SceneServiceHandler) setVariant(ctx context.Context, variantID string) (*connect.Response[scenesv1.SetVariantResponse], error) {
	logger := SceneLogger.From(ctx, "variantId", variantID)

	t, err := s.scenes.SetVariant(ctx, variantID)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not switch variant", "error", err)

		return nil, failed
	}
	logger.Info("switched variant", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SetVariantResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// GetActive implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) GetActive(ctx context.Context, _ *connect.Request[scenesv1.GetActiveSceneRequest]) (*connect.Response[scenesv1.GetActiveSceneResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return connect.NewResponse(&scenesv1.GetActiveSceneResponse{Active: s.active(ctx), CampaignId: s.scenes.CurrentCampaign()}), nil
}

// active returns the active scene as it is now, nil when no scene is active.
func (s *SceneServiceHandler) active(ctx context.Context) *scenesv1.ActiveScene {
	cfg, ref := s.scenes.ActiveConfig()
	if cfg == nil {
		return nil
	}

	active := &scenesv1.ActiveScene{Scene: toScene(cfg), VariantId: ref.VariantID, Entities: toEntities(s.scenes.ActiveEntities()), LayerGroups: toLayerGroups(s.scenes.ActiveLayerGroups(ctx)), MovementLocked: s.scenes.MovementLocked(), TouchLocked: s.scenes.TouchLocked()}
	if board := s.scenes.ActiveInfoBoard(); board != nil {
		active.InfoBoard = &scenesv1.ActiveInfoBoard{CampaignId: board.CampaignID, HandoutId: board.Handouts}
	}
	targets, err := s.scenes.ActiveTargets()
	if err != nil {
		SceneLogger.From(ctx, "sceneId", ref.SceneID).Error("could not read the targets of the active scene", "error", err)
	}
	addTargets(active, targets)

	return active
}

// splitDeviceErrors separates device errors from failures of the change itself: when a transition is
// returned the change happened, and any error only means some devices could not be instructed.
func splitDeviceErrors(t *scenes.Transition, err error) ([]string, error) {
	if err == nil {
		return nil, nil
	}
	if t == nil {
		return nil, err
	}

	var result []string
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range joined.Unwrap() {
			result = append(result, e.Error())
		}
	} else {
		result = append(result, err.Error())
	}

	return result, nil
}

func sceneError(err error) error {
	switch {
	case errors.Is(err, appscenes.ErrHandoutNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, scenes.ErrSceneNotFound), errors.Is(err, scenes.ErrVariantNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, scenes.ErrEntityNotFound), errors.Is(err, scenes.ErrTargetNotFound), errors.Is(err, scenes.ErrPresetNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, scenes.ErrEntityExists), errors.Is(err, scenes.ErrCharacterPlaced):
		return connect.NewError(connect.CodeAlreadyExists, err)
	case errors.Is(err, scenestore.ErrInvalidID), errors.Is(err, scenes.ErrInvalidEntity), errors.Is(err, scenes.ErrInvalidPosition), errors.Is(err, scenes.ErrInvalidLayerGroup), errors.Is(err, scenes.ErrInvalidAdjustment):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, appscenes.ErrNoActiveScene), errors.Is(err, appscenes.ErrNoCampaign):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	default:
		return connect.NewError(connect.CodeInternal, err)
	}
}

func toScene(cfg *scenes.Config) *scenesv1.Scene {
	variants := make([]*scenesv1.Variant, 0, len(cfg.Variants))
	for _, v := range cfg.Variants {
		variants = append(variants, &scenesv1.Variant{Id: v.ID, Name: v.Name, Tags: v.Tags})
	}

	pack, _ := resources.SplitID(cfg.ID)

	return &scenesv1.Scene{
		Id:             cfg.ID,
		Name:           cfg.Name,
		Description:    cfg.Description,
		Variants:       variants,
		DefaultVariant: cfg.DefaultVariant,
		Pack:           pack,
	}
}

// SetEntityHidden implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SetEntityHidden(ctx context.Context, req *connect.Request[scenesv1.SetEntityHiddenRequest]) (*connect.Response[scenesv1.SetEntityHiddenResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return s.setEntityHidden(ctx, req.Msg.GetEntityId(), req.Msg.GetHidden())
}

// setEntityHidden hides or reveals the entity, the caller has done the checks.
func (s *SceneServiceHandler) setEntityHidden(ctx context.Context, entityID string, hidden bool) (*connect.Response[scenesv1.SetEntityHiddenResponse], error) {
	logger := SceneLogger.From(ctx, "entityId", entityID, "hidden", hidden)

	t, err := s.scenes.SetEntityHidden(ctx, entityID, hidden)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not hide / reveal entity", "error", err)

		return nil, failed
	}
	logger.Info("changed entity visibility", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SetEntityHiddenResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// SetEntityCharacter implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SetEntityCharacter(ctx context.Context, req *connect.Request[scenesv1.SetEntityCharacterRequest]) (*connect.Response[scenesv1.SetEntityCharacterResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	characterID := req.Msg.GetCharacterId()
	ownerID := ""
	if characterID != "" {
		character, err := s.characters.Get(ctx, characterID)
		if err != nil {
			if persistence.IsNotExist(err) {
				return nil, connect.NewError(connect.CodeNotFound, ErrCharacterNotFound)
			}

			return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("retrieving character %q: %w", characterID, err))
		}
		ownerID = character.OwnerID
	}

	return s.setEntityCharacter(ctx, req.Msg.GetEntityId(), characterID, ownerID)
}

// setEntityCharacter links the entity to the character, the caller has done the checks.
func (s *SceneServiceHandler) setEntityCharacter(ctx context.Context, entityID, characterID, ownerID string) (*connect.Response[scenesv1.SetEntityCharacterResponse], error) {
	logger := SceneLogger.From(ctx, "entityId", entityID, "characterId", characterID)

	t, err := s.scenes.SetEntityCharacter(ctx, entityID, characterID, ownerID)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not link entity to character", "error", err)

		return nil, failed
	}
	logger.Info("linked entity to character", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SetEntityCharacterResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// SetEntityControllers implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SetEntityControllers(ctx context.Context, req *connect.Request[scenesv1.SetEntityControllersRequest]) (*connect.Response[scenesv1.SetEntityControllersResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	for _, id := range req.Msg.GetUserIds() {
		// An empty ID would match any user in a lookup by primary key
		if id == "" {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("empty user id"))
		}
		if _, err := s.users.Get(ctx, id); err != nil {
			if persistence.IsNotExist(err) {
				return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("unknown user %q", id))
			}

			return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("retrieving user %q: %w", id, err))
		}
	}

	return s.setEntityControllers(ctx, req.Msg.GetEntityId(), req.Msg.GetUserIds())
}

// setEntityControllers replaces the controllers, the caller has done the checks.
func (s *SceneServiceHandler) setEntityControllers(ctx context.Context, entityID string, controllerIDs []string) (*connect.Response[scenesv1.SetEntityControllersResponse], error) {
	logger := SceneLogger.From(ctx, "entityId", entityID, "controllerIds", controllerIDs)

	t, err := s.scenes.SetEntityControllers(ctx, entityID, controllerIDs)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not set entity controllers", "error", err)

		return nil, failed
	}
	logger.Info("set entity controllers", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SetEntityControllersResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// SetMovementLock implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SetMovementLock(ctx context.Context, req *connect.Request[scenesv1.SetMovementLockRequest]) (*connect.Response[scenesv1.SetMovementLockResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return s.setMovementLock(ctx, req.Msg.GetLocked())
}

// setMovementLock locks or unlocks movement, the caller has done the checks.
func (s *SceneServiceHandler) setMovementLock(ctx context.Context, locked bool) (*connect.Response[scenesv1.SetMovementLockResponse], error) {
	logger := SceneLogger.From(ctx, "locked", locked)

	t, err := s.scenes.SetMovementLock(ctx, locked)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not set movement lock", "error", err)

		return nil, failed
	}
	logger.Info("set movement lock", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SetMovementLockResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// SetTouchLock implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SetTouchLock(ctx context.Context, req *connect.Request[scenesv1.SetTouchLockRequest]) (*connect.Response[scenesv1.SetTouchLockResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return s.setTouchLock(ctx, req.Msg.GetLocked())
}

// setTouchLock locks or unlocks the touch screens, the caller has done the checks.
func (s *SceneServiceHandler) setTouchLock(ctx context.Context, locked bool) (*connect.Response[scenesv1.SetTouchLockResponse], error) {
	logger := SceneLogger.From(ctx, "locked", locked)

	t, err := s.scenes.SetTouchLock(ctx, locked)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not set touch lock", "error", err)

		return nil, failed
	}
	logger.Info("set touch lock", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SetTouchLockResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// SpawnEntity implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SpawnEntity(ctx context.Context, req *connect.Request[scenesv1.SpawnEntityRequest]) (*connect.Response[scenesv1.SpawnEntityResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	entity := &scenes.Entity{
		ID:     strings.TrimSpace(req.Msg.GetEntityId()),
		Kind:   fromEntityKind(req.Msg.GetKind()),
		Name:   strings.TrimSpace(req.Msg.GetName()),
		Hidden: req.Msg.GetHidden(),
	}
	var position *vectors.Vector2D
	if p := req.Msg.GetPosition(); p != nil {
		position = &vectors.Vector2D{X: p.GetX(), Y: p.GetY()}
	}

	return s.spawnEntity(ctx, entity, position)
}

// spawnEntity adds the entity to the active scene, the caller has done the checks.
func (s *SceneServiceHandler) spawnEntity(ctx context.Context, entity *scenes.Entity, position *vectors.Vector2D) (*connect.Response[scenesv1.SpawnEntityResponse], error) {
	logger := SceneLogger.From(ctx, "entityId", entity.ID)

	t, err := s.scenes.SpawnEntity(ctx, entity, position)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not spawn entity", "error", err)

		return nil, failed
	}
	logger.Info("spawned entity", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SpawnEntityResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// RemoveEntity implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) RemoveEntity(ctx context.Context, req *connect.Request[scenesv1.RemoveEntityRequest]) (*connect.Response[scenesv1.RemoveEntityResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return s.removeEntity(ctx, req.Msg.GetEntityId())
}

// removeEntity takes the entity out of the active scene, the caller has done the checks.
func (s *SceneServiceHandler) removeEntity(ctx context.Context, entityID string) (*connect.Response[scenesv1.RemoveEntityResponse], error) {
	logger := SceneLogger.From(ctx, "entityId", entityID)

	t, err := s.scenes.RemoveEntity(ctx, entityID)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not remove entity", "error", err)

		return nil, failed
	}
	logger.Info("removed entity", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.RemoveEntityResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// MoveEntity implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) MoveEntity(ctx context.Context, req *connect.Request[scenesv1.MoveEntityRequest]) (*connect.Response[scenesv1.MoveEntityResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	p := req.Msg.GetPosition()
	if p == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%w: no position", scenes.ErrInvalidPosition))
	}

	return s.moveEntity(ctx, req.Msg.GetEntityId(), vectors.Vector2D{X: p.GetX(), Y: p.GetY()})
}

// moveEntity moves the entity of the active scene, the caller has done the checks.
func (s *SceneServiceHandler) moveEntity(ctx context.Context, entityID string, position vectors.Vector2D) (*connect.Response[scenesv1.MoveEntityResponse], error) {
	logger := SceneLogger.From(ctx, "entityId", entityID)

	var deviceErrs []string
	err := s.scenes.MoveEntity(ctx, entityID, position)
	if errors.Is(err, appscenes.ErrDeviceUpdate) {
		deviceErrs, err = []string{err.Error()}, nil
	}
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not move entity", "error", err)

		return nil, failed
	}
	logger.Debug("moved entity", "x", position.X, "y", position.Y)

	return connect.NewResponse(&scenesv1.MoveEntityResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

// Reset implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) Reset(ctx context.Context, req *connect.Request[scenesv1.ResetSceneRequest]) (*connect.Response[scenesv1.ResetSceneResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return s.reset(ctx, strings.TrimSpace(req.Msg.GetSceneId()))
}

// reset returns the scene to its authored state, the caller has done the checks.
func (s *SceneServiceHandler) reset(ctx context.Context, sceneID string) (*connect.Response[scenesv1.ResetSceneResponse], error) {
	logger := SceneLogger.From(ctx, "sceneId", sceneID)

	t, err := s.scenes.Reset(ctx, sceneID)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not reset scene", "error", err)

		return nil, failed
	}
	logger.Info("reset scene", "active", t != nil, "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.ResetSceneResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

func toEntityKind(kind scenes.EntityKind) scenesv1.EntityKind {
	switch kind {
	case scenes.EntityPlayer:
		return scenesv1.EntityKind_ENTITY_KIND_PLAYER
	case scenes.EntityNPC:
		return scenesv1.EntityKind_ENTITY_KIND_NPC
	case scenes.EntityEnemy:
		return scenesv1.EntityKind_ENTITY_KIND_ENEMY
	case scenes.EntityObject:
		return scenesv1.EntityKind_ENTITY_KIND_OBJECT
	default:
		return scenesv1.EntityKind_ENTITY_KIND_UNSPECIFIED
	}
}

// fromEntityKind returns the scene entity kind, empty (and so refused by a spawn) for an unspecified kind.
func fromEntityKind(kind scenesv1.EntityKind) scenes.EntityKind {
	switch kind {
	case scenesv1.EntityKind_ENTITY_KIND_PLAYER:
		return scenes.EntityPlayer
	case scenesv1.EntityKind_ENTITY_KIND_NPC:
		return scenes.EntityNPC
	case scenesv1.EntityKind_ENTITY_KIND_ENEMY:
		return scenes.EntityEnemy
	case scenesv1.EntityKind_ENTITY_KIND_OBJECT:
		return scenes.EntityObject
	case scenesv1.EntityKind_ENTITY_KIND_UNSPECIFIED:
	}

	return ""
}

func toEntities(entities []appscenes.ActiveEntity) []*scenesv1.Entity {
	result := make([]*scenesv1.Entity, 0, len(entities))
	for i := range entities {
		e := &entities[i]
		pe := &scenesv1.Entity{Id: e.ID, Kind: toEntityKind(e.Kind), Name: e.Name, Hidden: e.Hidden, CharacterId: e.CharacterID, ControlledBy: e.ControlledBy}
		if e.Position != nil {
			pe.Position = &scenesv1.Position{X: e.Position.X, Y: e.Position.Y}
		}
		result = append(result, pe)
	}

	return result
}

// SetLayerGroupVisible implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) SetLayerGroupVisible(ctx context.Context, req *connect.Request[scenesv1.SetLayerGroupVisibleRequest]) (*connect.Response[scenesv1.SetLayerGroupVisibleResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	return s.setLayerGroupVisible(ctx, req.Msg.GetGroup(), req.Msg.GetVisible())
}

// setLayerGroupVisible shows or hides the layer group, the caller has done the checks.
func (s *SceneServiceHandler) setLayerGroupVisible(ctx context.Context, group string, visible bool) (*connect.Response[scenesv1.SetLayerGroupVisibleResponse], error) {
	logger := SceneLogger.From(ctx, "group", group, "visible", visible)

	t, err := s.scenes.SetLayerGroup(ctx, group, visible)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not show / hide layer group", "error", err)

		return nil, failed
	}
	logger.Info("changed layer group visibility", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.SetLayerGroupVisibleResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}

func toLayerGroups(groups []appscenes.ActiveLayerGroup) []*scenesv1.LayerGroup {
	result := make([]*scenesv1.LayerGroup, 0, len(groups))
	for _, g := range groups {
		result = append(result, &scenesv1.LayerGroup{Name: g.Name, Visible: g.Visible})
	}

	return result
}

// PlaceCharacter implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) PlaceCharacter(ctx context.Context, req *connect.Request[scenesv1.PlaceCharacterRequest]) (*connect.Response[scenesv1.PlaceCharacterResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	character, err := s.characters.Get(ctx, req.Msg.GetCharacterId())
	if err != nil {
		if persistence.IsNotExist(err) {
			return nil, connect.NewError(connect.CodeNotFound, ErrCharacterNotFound)
		}

		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("retrieving character %q: %w", req.Msg.GetCharacterId(), err))
	}
	p := req.Msg.GetPosition()

	return s.placeCharacter(ctx, character, vectors.Vector2D{X: p.GetX(), Y: p.GetY()})
}

// placeCharacter puts the character on the map, the caller has done the checks.
func (s *SceneServiceHandler) placeCharacter(ctx context.Context, character *models.Character, position vectors.Vector2D) (*connect.Response[scenesv1.PlaceCharacterResponse], error) {
	logger := SceneLogger.From(ctx, "characterId", character.ID, "ownerId", character.OwnerID)

	t, err := s.scenes.PlaceCharacter(ctx, character.ID, character.OwnerID, character.Name, position)
	deviceErrs, err := splitDeviceErrors(t, err)
	if err != nil {
		failed := sceneError(err)
		logger.Log(failureLevel(failed), "could not place character", "error", err)

		return nil, failed
	}
	logger.Info("placed character", "deviceErrors", len(deviceErrs))

	return connect.NewResponse(&scenesv1.PlaceCharacterResponse{Active: s.active(ctx), DeviceErrors: deviceErrs}), nil
}
