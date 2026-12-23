package grpc

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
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
	"github.com/charmbracelet/log"
)

var _ scenesv1connect.SceneServiceHandler = &SceneServiceHandler{}

var (
	// ErrCharacterNotFound is returned when an entity is linked to a character that does not exist.
	ErrCharacterNotFound = errors.New("character not found")
)

const (
	SceneLogger logging.Prefixed = "grpc-scenes"
)

// DeviceStatuses reports the health / connection status of the devices in the room, see [appdevices.Monitor].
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
	sessions     *appscenes.SessionHandler
	devices      DeviceStatuses
	configErrors ConfigErrors
	characters   *characters.Service
	users        *users.Service
	campaigns    *campaigns.Service
}

// NewSceneServiceHandler creates a new SceneServiceHandler.
func NewSceneServiceHandler(sceneService *appscenes.SceneService, sessions *appscenes.SessionHandler, deviceStatuses DeviceStatuses, configErrors ConfigErrors, characterService *characters.Service, userService *users.Service, camps *campaigns.Service) *SceneServiceHandler {
	return &SceneServiceHandler{
		scenes:       sceneService,
		sessions:     sessions,
		devices:      deviceStatuses,
		configErrors: configErrors,
		characters:   characterService,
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

	change, err := s.sessions.SwitchCampaign(ctx, campaignID)
	if err != nil {
		return nil, failedChange(logger, "could not switch campaign", err)
	}
	logger.Info("switched campaign", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.SwitchCampaignResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.Activate(ctx, sceneID, variantID)
	if err != nil {
		return nil, failedChange(logger, "could not activate scene", err)
	}
	logger.Info("activated scene", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.ActivateSceneResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.SetVariant(ctx, variantID)
	if err != nil {
		return nil, failedChange(logger, "could not switch variant", err)
	}
	logger.Info("switched variant", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.SetVariantResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
}

// GetActive implements scenesv1connect.SceneServiceHandler.
func (s *SceneServiceHandler) GetActive(ctx context.Context, _ *connect.Request[scenesv1.GetActiveSceneRequest]) (*connect.Response[scenesv1.GetActiveSceneResponse], error) {
	if _, err := requireRole(ctx, roles.GM); err != nil {
		return nil, err
	}

	playing := s.scenes.Snapshot(ctx)

	return connect.NewResponse(&scenesv1.GetActiveSceneResponse{Active: toActiveScene(playing.Scene), CampaignId: playing.CampaignID}), nil
}

// active returns the active scene as it is now, nil when no scene is active.
func (s *SceneServiceHandler) active(ctx context.Context) *scenesv1.ActiveScene {
	return toActiveScene(s.scenes.Snapshot(ctx).Scene)
}

func toActiveScene(scene *appscenes.ActiveScene) *scenesv1.ActiveScene {
	if scene == nil {
		return nil
	}

	active := &scenesv1.ActiveScene{
		Scene:          toScene(scene.Config),
		VariantId:      scene.Ref.VariantID,
		Entities:       toEntities(scene.Entities),
		LayerGroups:    toLayerGroups(scene.LayerGroups),
		MovementLocked: scene.MovementLocked,
		TouchLocked:    scene.TouchLocked,
	}
	if board := scene.InfoBoard; board != nil {
		active.InfoBoard = &scenesv1.ActiveInfoBoard{CampaignId: board.CampaignID, HandoutId: board.Handouts}
	}
	addTargets(active, scene.Targets)

	return active
}

// toDeviceErrors returns the errors of the devices that could not be told about a change that was made.
func toDeviceErrors(change appscenes.Change) []string {
	result := make([]string, 0, len(change.DeviceErrors))
	for _, err := range change.DeviceErrors {
		result = append(result, err.Error())
	}

	return result
}

// failedChange logs why a change was not made, and returns the error to answer with.
func failedChange(logger *log.Logger, message string, err error) error {
	logger.Helper()
	failed := sceneError(err)
	logger.Log(failureLevel(failed), message, "error", err)

	return failed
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

	change, err := s.scenes.SetEntityHidden(ctx, entityID, hidden)
	if err != nil {
		return nil, failedChange(logger, "could not hide / reveal entity", err)
	}
	logger.Info("changed entity visibility", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.SetEntityHiddenResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.SetEntityCharacter(ctx, entityID, characterID, ownerID)
	if err != nil {
		return nil, failedChange(logger, "could not link entity to character", err)
	}
	logger.Info("linked entity to character", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.SetEntityCharacterResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.SetEntityControllers(ctx, entityID, controllerIDs)
	if err != nil {
		return nil, failedChange(logger, "could not set entity controllers", err)
	}
	logger.Info("set entity controllers", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.SetEntityControllersResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.SetMovementLock(ctx, locked)
	if err != nil {
		return nil, failedChange(logger, "could not set movement lock", err)
	}
	logger.Info("set movement lock", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.SetMovementLockResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.SetTouchLock(ctx, locked)
	if err != nil {
		return nil, failedChange(logger, "could not set touch lock", err)
	}
	logger.Info("set touch lock", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.SetTouchLockResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.SpawnEntity(ctx, entity, position)
	if err != nil {
		return nil, failedChange(logger, "could not spawn entity", err)
	}
	logger.Info("spawned entity", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.SpawnEntityResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.RemoveEntity(ctx, entityID)
	if err != nil {
		return nil, failedChange(logger, "could not remove entity", err)
	}
	logger.Info("removed entity", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.RemoveEntityResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.MoveEntity(ctx, entityID, position)
	if err != nil {
		return nil, failedChange(logger, "could not move entity", err)
	}
	logger.Debug("moved entity", "x", position.X, "y", position.Y, "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.MoveEntityResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.Reset(ctx, sceneID)
	if err != nil {
		return nil, failedChange(logger, "could not reset scene", err)
	}
	logger.Info("reset scene", "active", change.Transition != nil, "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.ResetSceneResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.SetLayerGroup(ctx, group, visible)
	if err != nil {
		return nil, failedChange(logger, "could not show / hide layer group", err)
	}
	logger.Info("changed layer group visibility", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.SetLayerGroupVisibleResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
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

	change, err := s.scenes.PlaceCharacter(ctx, character.ID, character.OwnerID, character.Name, position)
	if err != nil {
		return nil, failedChange(logger, "could not place character", err)
	}
	logger.Info("placed character", "deviceErrors", len(change.DeviceErrors))

	return connect.NewResponse(&scenesv1.PlaceCharacterResponse{Active: s.active(ctx), DeviceErrors: toDeviceErrors(change)}), nil
}
