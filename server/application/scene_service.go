package application

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/DaanV2/mechanus/server/application/services/journals"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	"go.opentelemetry.io/otel/trace"
)

// SceneLogger logs what happens to the scenes during play.
const SceneLogger logging.Prefixed = "scenes"

var (
	// ErrNoDriver is returned when a device uses an integration that has no registered driver.
	ErrNoDriver = errors.New("no driver registered for integration")
	// ErrNoActiveScene is returned when an operation requires an active scene.
	ErrNoActiveScene = errors.New("no active scene")
	// ErrNoCampaign is returned when a scene is activated or reset while no campaign is selected.
	ErrNoCampaign = errors.New("no campaign selected")
	// ErrNoBattleMap is returned when a screen device shows no battle map of the active scene.
	ErrNoBattleMap = errors.New("device shows no battle map of the active scene")
	// ErrDeviceUpdate wraps the errors of devices that could not be told about a change that did happen.
	ErrDeviceUpdate = errors.New("not every device could be updated")
)

// SceneConfigStore reads authored scene configuration. Backed by file storage.
type SceneConfigStore interface {
	GetSceneConfig(ctx context.Context, sceneID string) (*scenes.Config, error)
	// ListSceneConfigs returns all configured scenes, sorted by ID.
	ListSceneConfigs(ctx context.Context) ([]*scenes.Config, error)
	// ResolveSharedTokens fills in the shared tokens a configuration that wasn't read from here refers to.
	ResolveSharedTokens(ctx context.Context, cfg *scenes.Config)
}

// RoomConfigStore reads the configured room (devices and target bindings). Backed by file storage.
type RoomConfigStore interface {
	CurrentRoom(ctx context.Context) (*devices.Room, error)
}

// SessionStore persists which campaign is being played and where each campaign is. Backed by the database.
type SessionStore interface {
	// CurrentCampaign returns the campaign being played, empty when none is selected.
	CurrentCampaign(ctx context.Context) (string, error)
	SetCurrentCampaign(ctx context.Context, campaignID string) error
	// LoadSession returns the session of a campaign, one without a scene if it was never saved.
	LoadSession(ctx context.Context, campaignID string) (scenes.Session, error)
	SaveSession(ctx context.Context, session scenes.Session) error
}

// SceneStateStore persists runtime scene state per campaign and scene. Backed by the database.
type SceneStateStore interface {
	SessionStore

	// LoadSceneState returns the saved state of a scene in a campaign, or [scenes.ErrStateNotFound] if it was never saved.
	LoadSceneState(ctx context.Context, campaignID, sceneID string) (*scenes.State, error)
	SaveSceneState(ctx context.Context, campaignID string, state *scenes.State) error
}

// OutputDriver delivers instructions to the devices of one integration (hue, spotify, mqtt, the
// built-in screen client, ...). Implementations live in infrastructure.
type OutputDriver interface {
	// Integration returns the integration identifier this driver handles, see devices.Integration*.
	Integration() string
	// Apply instructs a single device. The instruction kind always matches the device kind. scene is the
	// scene the instruction comes from, e.g. to resolve scene relative asset paths, target the name it was
	// addressed to. Devices are instructed concurrently, one instruction at a time per device, so Apply
	// must be safe for concurrent use and return when ctx is done.
	Apply(ctx context.Context, scene scenes.Ref, target string, device *devices.Device, instruction scenes.Instruction) error
}

// SceneListener is told when the active scene or variant changed, after the devices were instructed.
// A failing listener has no influence on the change, so it handles its own errors.
type SceneListener interface {
	SceneChanged(ctx context.Context, transition *scenes.Transition)
}

// BattleMapDriver applies small battle map changes to a device without re-sending its whole
// instruction, so a moved token or camera doesn't reload the map. Devices of an integration without
// one see these changes with their next instruction.
type BattleMapDriver interface {
	// Integration returns the integration identifier this driver handles, see devices.Integration*.
	Integration() string
	// MoveEntity moves an entity's token, in grid units. Never called for hidden entities.
	MoveEntity(ctx context.Context, scene scenes.Ref, device *devices.Device, entityID string, position vectors.Vector2D) error
	// SetCamera moves the part of the battle map the device shows.
	SetCamera(ctx context.Context, scene scenes.Ref, device *devices.Device, camera scenes.Camera) error
	// SetFog replaces the fog of war of the battle map the device shows.
	SetFog(ctx context.Context, scene scenes.Ref, device *devices.Device, fog scenes.Fog) error
	// Ping shows a ping on the battle map the device shows.
	Ping(ctx context.Context, device *devices.Device, ping scenes.Ping) error
	// Measure shows somebody's ruler on the battle map the device shows.
	Measure(ctx context.Context, device *devices.Device, measurement scenes.Measurement) error
}

// SceneService loads, switches and exits scenes and instructs the devices in the room.
//
// Scenes are played by a campaign, see [SceneService.SwitchCampaign]: every campaign has its own state of a
// scene. Configuration is only ever read. The active scene's state is saved when the scene is loaded and
// when it is exited (by activating another scene, switching campaign or calling [SceneService.Exit]).
type SceneService struct {
	configs SceneConfigStore
	states  SceneStateStore
	rooms   RoomConfigStore
	drivers map[string]OutputDriver

	lock       sync.Mutex
	campaignID string // The campaign being played, empty until one is selected
	active     *scenes.Scene
	listeners  []SceneListener
	battleMaps map[string]BattleMapDriver
	journal    journals.Reader
	board      []scenes.JournalEntry // What the info boards of the active scene show of the journal
	rulers     RulerReader
	ruler      scenes.Ruler // How the campaign being played measures distance
	characters CharacterLookReader
	looks      map[string][]scenes.Look // Looks of the characters the entities of the active scene refer to, by character ID
}

// NewSceneService creates a new SceneService with the given drivers.
func NewSceneService(configs SceneConfigStore, states SceneStateStore, rooms RoomConfigStore, drivers ...OutputDriver) *SceneService {
	s := &SceneService{
		configs: configs,
		states:  states,
		rooms:   rooms,
		drivers: make(map[string]OutputDriver, len(drivers)),
	}
	for _, d := range drivers {
		s.drivers[d.Integration()] = d
	}

	return s
}

// AddListener registers a listener for scene and variant changes.
func (s *SceneService) AddListener(listener SceneListener) {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.listeners = append(s.listeners, listener)
}

// AddBattleMapDriver registers the driver for live battle map changes of its integration.
func (s *SceneService) AddBattleMapDriver(driver BattleMapDriver) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.battleMaps == nil {
		s.battleMaps = map[string]BattleMapDriver{}
	}
	s.battleMaps[driver.Integration()] = driver
}

// Active returns the active scene and variant, zero when no scene is active.
func (s *SceneService) Active() scenes.Ref {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return scenes.Ref{}
	}

	return s.active.Ref()
}

// Activate loads a scene of the current campaign and instructs the devices, [ErrNoCampaign] without one. The state of the scene being exited is saved
// first; if that fails the switch is aborted. The loaded scene resumes from its saved state, or
// starts fresh from its configuration. A non-empty variantID switches variant after loading.
// Activating the already active scene only switches variant (or does nothing for an empty variantID).
func (s *SceneService) Activate(ctx context.Context, sceneID, variantID string) (*scenes.Transition, error) {
	// Started before taking the lock, so waiting on another change shows up as well
	ctx, span := startSpan(ctx, "scenes.Activate", attrSceneID.String(sceneID), attrVariantID.String(variantID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.campaignID == "" {
		return nil, ErrNoCampaign
	}
	if s.active != nil && s.active.ID() == sceneID {
		return s.change(ctx, func(sc *scenes.Scene) error {
			if variantID == "" {
				return nil
			}

			return sc.SetVariant(variantID)
		})
	}

	next, err := s.load(ctx, sceneID)
	if err != nil {
		return nil, err
	}
	if variantID != "" {
		if err := next.SetVariant(variantID); err != nil {
			return nil, err
		}
	}
	var from scenes.Ref
	if s.active != nil {
		from = s.active.Ref()
	}
	relock := s.liftTouchLock(ctx)
	if err := s.exit(ctx); err != nil {
		relock()

		return nil, err
	}
	if err := s.save(ctx, next.State); err != nil {
		return nil, err
	}
	if err := s.saveSession(ctx, sceneID); err != nil {
		return nil, err
	}

	s.board = s.readBoard(ctx, s.campaignID)
	s.ruler = s.readRuler(ctx, s.campaignID)
	s.looks = s.readLooks(ctx, next)

	// No previous instructions: a new scene instructs every device, even where nothing would change.
	return s.transition(ctx, from, scenes.Instructions{}, next)
}

// SetVariant switches the variant of the active scene (empty for the default).
func (s *SceneService) SetVariant(ctx context.Context, variantID string) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.SetVariant", attrVariantID.String(variantID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error { return sc.SetVariant(variantID) })
}

// Adjust applies live instruction overrides to the active scene, e.g. the GM changing the volume.
func (s *SceneService) Adjust(ctx context.Context, overrides scenes.Instructions) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.Adjust")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error {
		sc.Adjust(overrides)

		return nil
	})
}

// ApplyAdjustment changes one target of the active scene, keeping the rest of its instruction. The change is
// made on the instructions as they are now, so two quick changes don't undo each other.
func (s *SceneService) ApplyAdjustment(ctx context.Context, adjustment scenes.Adjustment) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.ApplyAdjustment")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error { return sc.Apply(adjustment) })
}

// ClearAdjustment drops the live adjustment of one target of the active scene.
func (s *SceneService) ClearAdjustment(ctx context.Context, kind devices.Kind, target string) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.ClearAdjustment", attrDeviceKind.String(string(kind)), attrSceneTarget.String(target))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error { return sc.ClearAdjustment(kind, target) })
}

// ActiveTargets returns what can be adjusted in the active scene, zero when no scene is active.
func (s *SceneService) ActiveTargets() (scenes.Targets, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return scenes.Targets{}, nil
	}

	return s.active.Targets()
}

// Reset throws away what happened in a scene during play of the current campaign ([ErrNoCampaign] without
// one), so it starts again from its configuration: spawned entities are gone, moved, hidden and removed entities are back as
// authored, live adjustments and cameras are cleared, and the default variant is active.
//
// The active scene is reset in place and every device of the room is re-instructed, like a fresh
// activation. Another scene only has its saved state replaced, which its next activation picks up;
// the returned transition is then nil. Nothing changes when the fresh state can't be saved.
func (s *SceneService) Reset(ctx context.Context, sceneID string) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.Reset", attrSceneID.String(sceneID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.campaignID == "" {
		return nil, ErrNoCampaign
	}
	cfg, err := s.config(ctx, sceneID)
	if err != nil {
		return nil, err
	}
	next, err := scenes.Load(cfg, nil)
	if err != nil {
		xtrace.Fail(span, err)

		return nil, err
	}
	if err := s.save(ctx, next.State); err != nil {
		return nil, err
	}
	if s.active == nil || s.active.ID() != sceneID {
		return nil, nil //nolint:nilnil // Reset, but not active: no devices to instruct
	}

	// No previous instructions: the reset scene instructs every device, as cameras and overrides that
	// were sent live are gone too.
	s.board = s.readBoard(ctx, s.campaignID)
	s.ruler = s.readRuler(ctx, s.campaignID)
	s.looks = s.readLooks(ctx, next)

	return s.transition(ctx, s.active.Ref(), scenes.Instructions{}, next)
}

// SetEntityHidden hides an entity of the active scene from the screens, or reveals it.
func (s *SceneService) SetEntityHidden(ctx context.Context, entityID string, hidden bool) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.SetEntityHidden", attrEntityID.String(entityID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error { return sc.State.SetHidden(entityID, hidden) })
}

// SetEntityCharacter links an entity of the active scene to a character, or unlinks it with an empty ID.
// The caller has checked that the character exists.
func (s *SceneService) SetEntityCharacter(ctx context.Context, entityID, characterID, ownerID string) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.SetEntityCharacter", attrEntityID.String(entityID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error { return sc.State.SetCharacter(entityID, characterID, ownerID) })
}

// MovementLocked reports whether the GM froze token movement by players in the active scene.
func (s *SceneService) MovementLocked() bool {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.active != nil && s.active.State.MovementLocked
}

// TouchLocked reports whether the GM locked the touch screens in the active scene.
func (s *SceneService) TouchLocked() bool {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.active != nil && s.active.State.TouchLocked
}

// SetTouchLock makes paired devices ignore their touch screens in the active scene, or lets them use them again.
func (s *SceneService) SetTouchLock(ctx context.Context, locked bool) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.SetTouchLock")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error {
		sc.State.TouchLocked = locked

		return nil
	})
}

// SetEntityControllers replaces the users who may move an entity of the active scene.
func (s *SceneService) SetEntityControllers(ctx context.Context, entityID string, userIDs []string) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.SetEntityControllers", attrEntityID.String(entityID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error { return sc.State.SetControllers(entityID, userIDs) })
}

// SetMovementLock freezes or unfreezes token movement by players in the active scene.
func (s *SceneService) SetMovementLock(ctx context.Context, locked bool) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.SetMovementLock")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error {
		sc.State.MovementLocked = locked

		return nil
	})
}

// SpawnEntity adds an entity to the active scene during play, at position when given. Without a
// position, and not placed by the battle map, it isn't drawn on battle maps until it is moved.
func (s *SceneService) SpawnEntity(ctx context.Context, entity *scenes.Entity, position *vectors.Vector2D) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.SpawnEntity", attrEntityID.String(entity.ID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	// Checked first, so a refused spawn leaves no entity behind
	if position != nil {
		if err := scenes.ValidatePosition(*position); err != nil {
			return nil, err
		}
	}

	return s.change(ctx, func(sc *scenes.Scene) error {
		if err := sc.State.Spawn(entity); err != nil {
			return err
		}
		if position == nil {
			return nil
		}

		return sc.State.Move(entity.ID, *position)
	})
}

// PlaceCharacter adds a character to the active scene at position, with the character's token and controlled by
// its player. [scenes.ErrCharacterPlaced] when it is in the scene already.
func (s *SceneService) PlaceCharacter(ctx context.Context, characterID, ownerID, name string, position vectors.Vector2D) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.PlaceCharacter", attrEntityID.String(scenes.CharacterEntityID(characterID)))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	// Checked first, so a refused placement leaves no entity behind
	if err := scenes.ValidatePosition(position); err != nil {
		return nil, err
	}

	return s.change(ctx, func(sc *scenes.Scene) error {
		if sc.HasCharacter(characterID) {
			return fmt.Errorf("%q: %w", characterID, scenes.ErrCharacterPlaced)
		}
		id, err := sc.State.Place(characterID, ownerID, name)
		if err != nil {
			return err
		}
		s.looks = s.readLooks(ctx, sc)

		return sc.State.Move(id, position)
	})
}

// RemoveEntity removes an entity from the active scene (defeated, fled, ...).
func (s *SceneService) RemoveEntity(ctx context.Context, entityID string) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.RemoveEntity", attrEntityID.String(entityID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error { return sc.State.Remove(entityID) })
}

// MoveEntity moves an entity of the active scene on the battle map, in grid units. The screens
// showing a battle map of the scene get only the moved token, unless the entity had no position in
// the state yet: then those screens are re-instructed once, as the battle map may not have drawn it.
// A hidden entity is moved without telling any screen.
//
// An error wrapping [ErrDeviceUpdate] means the entity was moved but some devices could not be told.
func (s *SceneService) MoveEntity(ctx context.Context, entityID string, position vectors.Vector2D) error {
	ctx, span := startSpan(ctx, "scenes.MoveEntity", attrEntityID.String(entityID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.moveEntity(ctx, entityID, position)
}

// MoveControlledEntity is [SceneService.MoveEntity] on behalf of a player: it is refused when the GM
// locked movement or the user doesn't control the entity.
func (s *SceneService) MoveControlledEntity(ctx context.Context, userID, entityID string, position vectors.Vector2D) error {
	ctx, span := startSpan(ctx, "scenes.MoveEntity", attrEntityID.String(entityID))
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return ErrNoActiveScene
	}
	if err := s.active.State.CheckControl(userID, entityID); err != nil {
		return err
	}

	return s.moveEntity(ctx, entityID, position)
}

// moveEntity moves the entity, the caller holds the lock and has done the checks.
func (s *SceneService) moveEntity(ctx context.Context, entityID string, position vectors.Vector2D) error {
	if s.active == nil {
		return ErrNoActiveScene
	}
	if _, moved := s.active.Position(entityID); !moved {
		t, err := s.change(ctx, func(sc *scenes.Scene) error { return sc.State.Move(entityID, position) })

		return deviceUpdateError(t != nil, err)
	}

	if err := s.active.State.Move(entityID, position); err != nil {
		return err
	}
	if s.active.State.Entities[entityID].Hidden {
		return nil
	}
	targets, err := s.active.BattleMapTargets()
	if err != nil {
		return err
	}
	scene := s.active.Ref()

	return s.updateBattleMaps(ctx, targets, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.MoveEntity(ctx, scene, device, entityID, position)
	})
}

// SetCamera moves the camera of the battle maps a screen device shows in the active scene. Every
// device bound to the same targets follows. Returns [ErrNoBattleMap] when the device shows none.
//
// An error wrapping [ErrDeviceUpdate] means the camera was moved but some devices could not be told.
func (s *SceneService) SetCamera(ctx context.Context, deviceID string, camera scenes.Camera) error {
	ctx, span := startSpan(ctx, "scenes.SetCamera", attrDeviceID.String(deviceID))
	defer span.End()

	if err := camera.Validate(); err != nil {
		return err
	}

	s.lock.Lock()
	defer s.lock.Unlock()

	targets, err := s.battleMapTargetsOf(ctx, deviceID)
	if err != nil {
		return err
	}
	for _, target := range targets {
		if err := s.active.State.SetCamera(target, camera); err != nil {
			return err
		}
	}
	scene := s.active.Ref()

	return s.updateBattleMaps(ctx, targets, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.SetCamera(ctx, scene, device, camera)
	})
}

// ShowsBattleMap reports whether a screen device shows a battle map of the active scene.
func (s *SceneService) ShowsBattleMap(ctx context.Context, deviceID string) (bool, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	_, err := s.battleMapTargetsOf(ctx, deviceID)
	switch {
	case errors.Is(err, ErrNoBattleMap), errors.Is(err, ErrNoActiveScene):
		return false, nil
	case err != nil:
		return false, err
	default:
		return true, nil
	}
}

// ActiveEntities returns the entities present in the active scene, hidden ones included, nil when no
// scene is active.
func (s *SceneService) ActiveEntities() []ActiveEntity {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return nil
	}

	entities := s.active.Entities()
	result := make([]ActiveEntity, 0, len(entities))
	for i := range entities {
		ae := ActiveEntity{Entity: entities[i]}
		if pos, ok := s.active.Position(ae.ID); ok {
			ae.Position = &pos
		}
		result = append(result, ae)
	}

	return result
}

// ActiveEntity is an entity present in the active scene.
type ActiveEntity struct {
	scenes.Entity

	Position *vectors.Vector2D // Where it was moved to during play, nil when it stands where the battle map places it
}

// battleMapTargetsOf returns the targets of the active scene that show a battle map on the device.
func (s *SceneService) battleMapTargetsOf(ctx context.Context, deviceID string) ([]string, error) {
	if s.active == nil {
		return nil, ErrNoActiveScene
	}
	targets, err := s.active.BattleMapTargets()
	if err != nil {
		return nil, err
	}
	room, err := s.currentRoom(ctx)
	if err != nil {
		return nil, err
	}

	var result []string
	for _, target := range targets {
		for _, device := range room.DevicesFor(target, devices.KindScreen) {
			if device.ID == deviceID {
				result = append(result, target)

				break
			}
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("device %q: %w", deviceID, ErrNoBattleMap)
	}

	return result, nil
}

// updateBattleMaps hands a live change to the battle map driver of every screen device bound to the targets.
func (s *SceneService) updateBattleMaps(ctx context.Context, targets []string, update battleMapUpdate) error {
	room, err := s.currentRoom(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDeviceUpdate, err)
	}

	var errs []error
	seen := map[string]bool{}
	for _, target := range targets {
		for _, device := range room.DevicesFor(target, devices.KindScreen) {
			if seen[device.ID] {
				continue
			}
			seen[device.ID] = true

			driver, ok := s.battleMaps[device.Integration]
			if !ok {
				continue
			}
			if err := updateDevice(ctx, driver, device, update); err != nil {
				errs = append(errs, fmt.Errorf("device %q: %w", device.ID, err))
			}
		}
	}

	return deviceUpdateError(true, errors.Join(errs...))
}

// battleMapUpdate is a live change as it is handed to one device.
type battleMapUpdate func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error

// updateDevice hands a live change to one device, in a span of its own: like an instruction, a device that can't
// be told fails its own span, not the one of the change.
func updateDevice(ctx context.Context, driver BattleMapDriver, device *devices.Device, update battleMapUpdate) error {
	ctx, span := startSpan(ctx, "devices.Update",
		attrDeviceID.String(device.ID),
		attrDeviceIntegration.String(device.Integration),
	)
	defer span.End()

	started := time.Now()
	err := update(ctx, driver, device)
	recordInstruction(ctx, operationUpdate, device.Kind, device.Integration, started, err)
	xtrace.Fail(span, err)

	return err
}

// deviceUpdateError marks err as a device error when the change itself happened.
func deviceUpdateError(changed bool, err error) error {
	if err == nil || !changed {
		return err
	}

	return fmt.Errorf("%w: %w", ErrDeviceUpdate, err)
}

// Scenes returns the configuration of every scene that can be activated.
func (s *SceneService) Scenes(ctx context.Context) ([]*scenes.Config, error) {
	return s.configs.ListSceneConfigs(ctx)
}

// ActiveConfig returns the configuration and the reference of the active scene, nil when no scene is
// active. The configuration is shared and must not be modified.
func (s *SceneService) ActiveConfig() (*scenes.Config, scenes.Ref) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return nil, scenes.Ref{}
	}

	return s.active.Config, s.active.Ref()
}

// BeforeShutdown implements lifecycle.BeforeShutdown: saves the state of the active scene.
func (s *SceneService) BeforeShutdown(ctx context.Context) error {
	return s.Exit(ctx)
}

// Exit saves the state of the active scene and deactivates it. Call before shutdown.
func (s *SceneService) Exit(ctx context.Context) error {
	ctx, span := startSpan(ctx, "scenes.Exit")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.exit(ctx)
}

func (s *SceneService) load(ctx context.Context, sceneID string) (*scenes.Scene, error) {
	cfg, err := s.config(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	return s.loadState(ctx, s.campaignID, cfg)
}

// loadState loads a configured scene the way the campaign left it.
func (s *SceneService) loadState(ctx context.Context, campaignID string, cfg *scenes.Config) (*scenes.Scene, error) {
	state, err := s.savedState(ctx, campaignID, cfg.ID)
	if err != nil {
		return nil, err
	}

	scene, err := scenes.Load(cfg, state)
	if err != nil {
		xtrace.Fail(trace.SpanFromContext(ctx), err)
	}

	return scene, err
}

// savedState reads how the campaign left a scene, nil when it never played it.
func (s *SceneService) savedState(ctx context.Context, campaignID, sceneID string) (*scenes.State, error) {
	state, err := s.states.LoadSceneState(ctx, campaignID, sceneID)
	if errors.Is(err, scenes.ErrStateNotFound) {
		return nil, nil //nolint:nilnil // Never played
	}
	if err != nil {
		err = fmt.Errorf("loading state of scene %q: %w", sceneID, err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)

		return nil, err
	}

	return state, nil
}

// config reads the configuration of a scene. Asking for a scene that isn't configured is no failure of the
// server, so it leaves the span as it is.
func (s *SceneService) config(ctx context.Context, sceneID string) (*scenes.Config, error) {
	cfg, err := s.configs.GetSceneConfig(ctx, sceneID)
	if err != nil {
		err = fmt.Errorf("loading config of scene %q: %w", sceneID, err)
		if !errors.Is(err, scenes.ErrSceneNotFound) {
			xtrace.Fail(trace.SpanFromContext(ctx), err)
		}

		return nil, err
	}

	return cfg, nil
}

// save stores the state of a scene of the current campaign.
func (s *SceneService) save(ctx context.Context, state *scenes.State) error {
	if err := s.states.SaveSceneState(ctx, s.campaignID, state); err != nil {
		err = fmt.Errorf("saving state of scene %q: %w", state.SceneID, err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)

		return err
	}

	return nil
}

// currentRoom reads the room the devices are in.
func (s *SceneService) currentRoom(ctx context.Context) (*devices.Room, error) {
	room, err := s.rooms.CurrentRoom(ctx)
	if err != nil {
		err = fmt.Errorf("loading room: %w", err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)

		return nil, err
	}

	return room, nil
}

// liftTouchLock unlocks the touch screens in the scene that is switched away from, so coming back to it finds
// them unlocked. Call it before saving that scene, and what it returns when the switch doesn't happen after all.
func (s *SceneService) liftTouchLock(ctx context.Context) (relock func()) {
	if s.active == nil || !s.active.State.TouchLocked {
		return func() {}
	}
	state := s.active.State
	state.TouchLocked = false
	SceneLogger.From(ctx, "sceneId", s.active.ID()).Info("lifted the touch lock of the scene that is switched away from")

	return func() { state.TouchLocked = true }
}

func (s *SceneService) exit(ctx context.Context) error {
	if s.active == nil {
		return nil
	}
	if err := s.save(ctx, s.active.State); err != nil {
		return err
	}
	SceneLogger.From(ctx, "sceneId", s.active.ID()).Debug("saved the state of the exited scene")
	s.active = nil
	s.board, s.looks = nil, nil

	return nil
}

// change mutates the active scene and instructs the devices of what changed.
func (s *SceneService) change(ctx context.Context, mutate func(*scenes.Scene) error) (*scenes.Transition, error) {
	if s.active == nil {
		return nil, ErrNoActiveScene
	}
	from := s.active.Ref()
	prev, err := s.instructions(s.active)
	if err != nil {
		return nil, err
	}
	if err := mutate(s.active); err != nil {
		return nil, err
	}

	return s.transition(ctx, from, prev, s.active)
}

// transition makes next the active scene and dispatches the changes. Device errors are joined and
// returned; the scene is active regardless.
func (s *SceneService) transition(ctx context.Context, from scenes.Ref, prev scenes.Instructions, next *scenes.Scene) (*scenes.Transition, error) {
	ins, err := s.instructions(next)
	if err != nil {
		return nil, err
	}
	room, err := s.currentRoom(ctx)
	if err != nil {
		return nil, err
	}

	t := scenes.NewTransition(from, prev, next.Ref(), ins)
	s.active = next
	warnMissingHandouts(ctx, next.ID(), t.Changes)

	// TODO: handle t.Released, e.g. blank screens / stop music for targets the new scene no longer uses.
	err = s.dispatch(ctx, room, t.To, t.Changes)
	if t.From != t.To {
		for _, l := range s.listeners {
			l.SceneChanged(ctx, t)
		}
	}

	return t, err
}

// dispatch instructs every device concurrently, so a slow or unreachable device does not hold up the
// others. A device gets its instructions in order, one at a time.
func (s *SceneService) dispatch(ctx context.Context, room *devices.Room, scene scenes.Ref, ins scenes.Instructions) error {
	queues := deviceQueues(room, ins)
	errs := make([]error, len(queues))

	ctx, span := startSpan(ctx, "scenes.Dispatch",
		attrSceneID.String(scene.SceneID), attrVariantID.String(scene.VariantID), attrDeviceCount.Int(len(queues)))
	defer span.End()

	var wg sync.WaitGroup
	for i, queue := range queues {
		wg.Go(func() { errs[i] = s.applyQueue(ctx, scene, queue) })
	}
	wg.Wait()

	// Only this span fails, not the one of the change: the change happened, see [ErrDeviceUpdate]
	failed := errors.Join(errs...)
	xtrace.Fail(span, failed)

	return failed
}

func (s *SceneService) applyQueue(ctx context.Context, scene scenes.Ref, queue deviceQueue) error {
	driver, ok := s.drivers[queue.device.Integration]
	if !ok {
		// Instructions of a driver are logged by the DeviceMonitor, without one nobody else does
		SceneLogger.From(ctx, "deviceId", queue.device.ID, "integration", queue.device.Integration, "sceneId", scene.SceneID).
			Warn("could not instruct device", "error", ErrNoDriver)
		// Never sent, so these are failures without a duration
		for _, ti := range queue.instructions {
			instructionFailures.Add(ctx, 1, deviceAttributes(operationApply, ti.Instruction.Kind(), queue.device.Integration))
		}

		return fmt.Errorf("device %q (%s): %w", queue.device.ID, queue.device.Integration, ErrNoDriver)
	}

	var errs []error
	for _, ti := range queue.instructions {
		if err := driver.Apply(ctx, scene, ti.Target, queue.device, ti.Instruction); err != nil {
			errs = append(errs, fmt.Errorf("device %q: %w", queue.device.ID, err))
		}
	}

	return errors.Join(errs...)
}

// deviceQueue holds the instructions for a single device.
type deviceQueue struct {
	device       *devices.Device
	instructions []scenes.TargetedInstruction
}

// deviceQueues groups instructions by the device they are for, keeping the order of [scenes.Instructions.All].
func deviceQueues(room *devices.Room, ins scenes.Instructions) []deviceQueue {
	var queues []deviceQueue
	index := map[string]int{}
	for _, ti := range ins.All() {
		for _, device := range room.DevicesFor(ti.Target, ti.Instruction.Kind()) {
			i, ok := index[device.ID]
			if !ok {
				i = len(queues)
				index[device.ID] = i
				queues = append(queues, deviceQueue{device: device})
			}
			queues[i].instructions = append(queues[i].instructions, ti)
		}
	}

	return queues
}

// LayerGrouper is implemented by a [BattleMapDriver] that can read the layer groups of a battle map file.
type LayerGrouper interface {
	// LayerGroups returns the groups of the battle map file ref of a scene.
	LayerGroups(sceneID, ref string) ([]scenes.LayerGroup, error)
}

// ActiveLayerGroup is a group of layers of the battle map of the active scene, with whether it is drawn now.
type ActiveLayerGroup struct {
	Name    string
	Visible bool
}

// SetLayerGroup shows or hides a group of layers of the battle maps of the active scene on the screens.
func (s *SceneService) SetLayerGroup(ctx context.Context, group string, visible bool) (*scenes.Transition, error) {
	ctx, span := startSpan(ctx, "scenes.SetLayerGroup")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	return s.change(ctx, func(sc *scenes.Scene) error { return sc.State.SetLayerGroup(group, visible) })
}

// ActiveLayerGroups returns the layer groups of the battle map of the active scene and whether each is drawn: what
// the GM chose, or else what the map starts with. Nil when no battle map file is shown, or its groups can't be read.
func (s *SceneService) ActiveLayerGroups(ctx context.Context) []ActiveLayerGroup {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return nil
	}
	ins, err := s.active.Instructions()
	if err != nil {
		return nil
	}

	logger := SceneLogger.From(ctx, "sceneId", s.active.ID())
	for _, target := range slices.Sorted(maps.Keys(ins.Screens)) {
		screen := ins.Screens[target]
		if screen.View != scenes.ViewBattleMap || !scenes.IsBattleMapFile(screen.Asset) {
			continue
		}
		for _, driver := range s.battleMaps {
			grouper, ok := driver.(LayerGrouper)
			if !ok {
				continue
			}
			groups, err := grouper.LayerGroups(s.active.ID(), screen.Asset)
			if err != nil {
				logger.Warn("could not read the layer groups of the battle map", "asset", screen.Asset, "error", err)

				continue
			}
			result := make([]ActiveLayerGroup, 0, len(groups))
			for _, g := range groups {
				visible, chosen := s.active.State.LayerGroups[g.Name]
				result = append(result, ActiveLayerGroup{Name: g.Name, Visible: visible || (!chosen && !g.Hidden)})
			}

			return result
		}
	}

	return nil
}
