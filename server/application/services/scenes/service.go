package scenes

import (
	"context"
	"errors"
	"fmt"
	"sync"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/lifecycle"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry/semconv"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	"go.opentelemetry.io/otel/trace"
)

var (
	// ErrNoDriver is returned when a device uses an integration that has no registered driver.
	ErrNoDriver = errors.New("no driver registered for integration")
	// ErrNoActiveScene is returned when an operation requires an active scene.
	ErrNoActiveScene = errors.New("no active scene")
	// ErrNoCampaign is returned when a scene is activated or reset while no campaign is selected.
	ErrNoCampaign = errors.New("no campaign selected")
	// ErrNoBattleMap is returned when a screen device shows no battle map of the active scene.
	ErrNoBattleMap = errors.New("device shows no battle map of the active scene")
)

var _ lifecycle.AfterInitialize = &SceneService{}

// SceneService loads, switches and exits scenes. The [SessionHandler] keeps which campaign is being played, the
// [Composer] works out what the devices have to do for a scene, the [Dispatcher] tells them.
//
// Scenes are played by a campaign, see [SceneService.SwitchCampaign]: every campaign has its own state of a
// scene. Configuration is only ever read. The active scene's state is saved when the scene is loaded, while it
// is played (see [Autosaver]) and when it is exited (by activating another scene, switching campaign or calling
// [SceneService.Exit]).
type SceneService struct {
	configs SceneConfigStore
	states  SceneStateStore
	maps    BattleMapReader

	sessions *SessionHandler // Only changed while holding the lock, so the campaign and the scene fit together

	composer   *Composer
	dispatcher *Dispatcher

	events      *appevents.SceneEvents
	transitions sceneEvents

	lock   sync.Mutex
	active *scenes.Scene
	sent   scenes.Instructions // What the devices were last told, with the live changes since. Empty without a scene
}

// SceneServiceDependencies is what a [SceneService] is made of. Everything is required, except where noted.
type SceneServiceDependencies struct {
	Configs    SceneConfigStore
	States     SceneStateStore
	Sessions   *SessionHandler
	Events     *appevents.SceneEvents
	Maps       BattleMapReader // Optional: without it the layer groups of maps are not known
	Composer   *Composer
	Dispatcher *Dispatcher
}

// NewSceneService creates a new SceneService.
func NewSceneService(deps *SceneServiceDependencies) *SceneService {
	return &SceneService{
		configs:     deps.Configs,
		states:      deps.States,
		sessions:    deps.Sessions,
		maps:        deps.Maps,
		composer:    deps.Composer,
		dispatcher:  deps.Dispatcher,
		events:      deps.Events,
		transitions: sceneEvents{hooks: &deps.Events.AfterSceneChange},
	}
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
// first. When anything fails before the devices are told, the scene that was active still is. The loaded scene resumes from its saved state, or
// starts fresh from its configuration. A non-empty variantID switches variant after loading.
// Activating the already active scene only switches variant (or does nothing for an empty variantID).
func (s *SceneService) Activate(ctx context.Context, sceneID, variantID string) (Change, error) {
	// Started before taking the lock, so waiting on another change shows up as well
	ctx, span := startSpan(ctx, "scenes.Activate", semconv.SceneID.String(sceneID), semconv.VariantID.String(variantID))
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		if s.sessions.CurrentCampaign() == "" {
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
		staged, err := s.stage(ctx, s.sessions.CurrentCampaign(), next)
		if err != nil {
			return nil, err
		}
		var from scenes.Ref
		if s.active != nil {
			from = s.active.Ref()
		}
		err = s.leave(ctx, func() error {
			if err := s.save(ctx, next.State); err != nil {
				return err
			}

			// Last: until then the scene being left is the one that is resumed after a restart
			return s.sessions.saveScene(ctx, sceneID)
		})
		if err != nil {
			return nil, err
		}

		// No previous instructions: a new scene instructs every device, even where nothing would change.
		return s.swap(ctx, from, scenes.Instructions{}, staged), nil
	})
}

// SetVariant switches the variant of the active scene (empty for the default).
func (s *SceneService) SetVariant(ctx context.Context, variantID string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetVariant", semconv.VariantID.String(variantID))
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error { return sc.SetVariant(variantID) })
}

// Adjust applies live instruction overrides to the active scene, e.g. the GM changing the volume.
func (s *SceneService) Adjust(ctx context.Context, overrides scenes.Instructions) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.Adjust")
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error {
		sc.Adjust(overrides)

		return nil
	})
}

// ApplyAdjustment changes one target of the active scene, keeping the rest of its instruction. The change is
// made on the instructions as they are now, so two quick changes don't undo each other.
func (s *SceneService) ApplyAdjustment(ctx context.Context, adjustment scenes.Adjustment) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.ApplyAdjustment")
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error { return sc.Apply(adjustment) })
}

// ClearAdjustment drops the live adjustment of one target of the active scene.
func (s *SceneService) ClearAdjustment(ctx context.Context, kind devices.Kind, target string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.ClearAdjustment", semconv.DeviceKind.String(string(kind)), semconv.SceneTarget.String(target))
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error { return sc.ClearAdjustment(kind, target) })
}

// Reset throws away what happened in a scene during play of the current campaign ([ErrNoCampaign] without
// one), so it starts again from its configuration: spawned entities are gone, moved, hidden and removed entities are back as
// authored, live adjustments and cameras are cleared, and the default variant is active.
//
// The active scene is reset in place and every device of the room is re-instructed, like a fresh
// activation. Another scene only has its saved state replaced, which its next activation picks up;
// there is no transition then.
func (s *SceneService) Reset(ctx context.Context, sceneID string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.Reset", semconv.SceneID.String(sceneID))
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		if s.sessions.CurrentCampaign() == "" {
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
		if s.active == nil || s.active.ID() != sceneID {
			return &pending{}, s.save(ctx, next.State) // Not active: no devices to instruct
		}
		staged, err := s.stage(ctx, s.sessions.CurrentCampaign(), next)
		if err != nil {
			return nil, err
		}
		if err := s.save(ctx, next.State); err != nil {
			return nil, err
		}

		// No previous instructions: the reset scene instructs every device, as cameras and overrides that
		// were sent live are gone too.
		return s.swap(ctx, s.active.Ref(), scenes.Instructions{}, staged), nil
	})
}

// SetEntityHidden hides an entity of the active scene from the screens, or reveals it.
func (s *SceneService) SetEntityHidden(ctx context.Context, entityID string, hidden bool) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetEntityHidden", semconv.EntityID.String(entityID))
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error { return sc.State.SetHidden(entityID, hidden) })
}

// SetEntityCharacter links an entity of the active scene to a character, or unlinks it with an empty ID.
// The caller has checked that the character exists.
func (s *SceneService) SetEntityCharacter(ctx context.Context, entityID, characterID, ownerID string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetEntityCharacter", semconv.EntityID.String(entityID))
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error { return sc.State.SetCharacter(entityID, characterID, ownerID) })
}

// SetTouchLock makes paired devices ignore their touch screens in the active scene, or lets them use them again.
func (s *SceneService) SetTouchLock(ctx context.Context, locked bool) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetTouchLock")
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error {
		sc.State.TouchLocked = locked

		return nil
	})
}

// SetEntityControllers replaces the users who may move an entity of the active scene.
func (s *SceneService) SetEntityControllers(ctx context.Context, entityID string, userIDs []string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetEntityControllers", semconv.EntityID.String(entityID))
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error { return sc.State.SetControllers(entityID, userIDs) })
}

// SetMovementLock freezes or unfreezes token movement by players in the active scene.
func (s *SceneService) SetMovementLock(ctx context.Context, locked bool) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetMovementLock")
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error {
		sc.State.MovementLocked = locked

		return nil
	})
}

// SpawnEntity adds an entity to the active scene during play, at position when given. Without a
// position, and not placed by the battle map, it isn't drawn on battle maps until it is moved.
func (s *SceneService) SpawnEntity(ctx context.Context, entity *scenes.Entity, position *vectors.Vector2D) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SpawnEntity", semconv.EntityID.String(entity.ID))
	defer span.End()

	// Checked first, so a refused spawn leaves no entity behind
	if position != nil {
		if err := scenes.ValidatePosition(*position); err != nil {
			return Change{}, err
		}
	}

	return s.update(ctx, func(sc *scenes.Scene) error {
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
func (s *SceneService) PlaceCharacter(ctx context.Context, characterID, ownerID, name string, position vectors.Vector2D) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.PlaceCharacter", semconv.EntityID.String(scenes.CharacterEntityID(characterID)))
	defer span.End()

	// Checked first, so a refused placement leaves no entity behind
	if err := scenes.ValidatePosition(position); err != nil {
		return Change{}, err
	}

	return s.update(ctx, func(sc *scenes.Scene) error {
		if sc.HasCharacter(characterID) {
			return fmt.Errorf("%q: %w", characterID, scenes.ErrCharacterPlaced)
		}
		id, err := sc.State.Place(characterID, ownerID, name)
		if err != nil {
			return err
		}

		return sc.State.Move(id, position)
	})
}

// RemoveEntity removes an entity from the active scene (defeated, fled, ...).
func (s *SceneService) RemoveEntity(ctx context.Context, entityID string) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.RemoveEntity", semconv.EntityID.String(entityID))
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error { return sc.State.Remove(entityID) })
}

// MoveEntity moves an entity of the active scene on the battle map, in grid units. The screens
// showing a battle map of the scene get only the moved token, unless the entity had no position in
// the state yet: then those screens are re-instructed once, as the battle map may not have drawn it.
// A hidden entity is moved without telling any screen.
func (s *SceneService) MoveEntity(ctx context.Context, entityID string, position vectors.Vector2D) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.MoveEntity", semconv.EntityID.String(entityID))
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		if s.active == nil {
			return nil, ErrNoActiveScene
		}

		return s.moveEntity(ctx, nil, entityID, position)
	})
}

// MoveEntityOn is [SceneService.MoveEntity] made on a screen device, [ErrNoBattleMap] when that shows none.
func (s *SceneService) MoveEntityOn(ctx context.Context, deviceID, entityID string, position vectors.Vector2D) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.MoveEntity", semconv.DeviceID.String(deviceID), semconv.EntityID.String(entityID))
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		room, _, err := s.battleMapTargetsOf(ctx, nil, deviceID)
		if err != nil {
			return nil, err
		}

		return s.moveEntity(ctx, room, entityID, position)
	})
}

// MoveControlledEntity is [SceneService.MoveEntityOn] on behalf of a player: it is refused when the GM
// locked movement or the user doesn't control the entity.
func (s *SceneService) MoveControlledEntity(ctx context.Context, deviceID, userID, entityID string, position vectors.Vector2D) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.MoveEntity", semconv.DeviceID.String(deviceID), semconv.EntityID.String(entityID))
	defer span.End()

	return s.tell(ctx, func() (*pending, error) {
		room, _, err := s.battleMapTargetsOf(ctx, nil, deviceID)
		if err != nil {
			return nil, err
		}
		if err := s.active.State.CheckControl(userID, entityID); err != nil {
			return nil, err
		}

		return s.moveEntity(ctx, room, entityID, position)
	})
}

// moveEntity moves an entity of the active scene, the caller holds the lock and has done the checks. The room is read
// when it is nil and a screen has to know.
func (s *SceneService) moveEntity(ctx context.Context, room *devices.Room, entityID string, position vectors.Vector2D) (*pending, error) {
	if s.active.State.Entities[entityID].Hidden {
		return &pending{change: Change{SceneChanged: true}, battleMapOnly: true}, s.active.State.Move(entityID, position)
	}
	if room == nil {
		var err error
		if room, err = s.room(ctx); err != nil {
			return nil, err
		}
	}
	if _, moved := s.active.Position(entityID); !moved {
		p, err := s.changeIn(ctx, room, func(sc *scenes.Scene) error { return sc.State.Move(entityID, position) })
		if err != nil {
			return nil, err
		}
		p.battleMapOnly = true

		return p, nil
	}

	if err := s.active.State.Move(entityID, position); err != nil {
		return nil, err
	}
	targets, err := s.keepLive()
	if err != nil {
		return nil, err
	}
	scene := s.active.Ref()

	return s.changedMaps(ctx, room, targets, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.MoveEntity(ctx, scene, device, entityID, position)
	}), nil
}

// SetCamera moves the camera of the battle maps a screen device shows in the active scene. Every
// device bound to the same targets follows. Returns [ErrNoBattleMap] when the device shows none.
func (s *SceneService) SetCamera(ctx context.Context, deviceID string, camera scenes.Camera) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetCamera", semconv.DeviceID.String(deviceID))
	defer span.End()

	if err := camera.Validate(); err != nil {
		return Change{}, err
	}

	return s.tell(ctx, func() (*pending, error) { return s.setCamera(ctx, nil, deviceID, camera) })
}

// setCamera moves the camera, the caller holds the lock and has done the checks. The room is read when it is nil.
func (s *SceneService) setCamera(ctx context.Context, room *devices.Room, deviceID string, camera scenes.Camera) (*pending, error) {
	room, targets, err := s.battleMapTargetsOf(ctx, room, deviceID)
	if err != nil {
		return nil, err
	}
	for _, target := range targets {
		if err := s.active.State.SetCamera(target, camera); err != nil {
			return nil, err
		}
	}
	if _, err := s.keepLive(); err != nil {
		return nil, err
	}
	scene := s.active.Ref()

	return s.changedMaps(ctx, room, targets, func(ctx context.Context, driver BattleMapDriver, device *devices.Device) error {
		return driver.SetCamera(ctx, scene, device, camera)
	}), nil
}

// battleMapTargetsOf returns the targets of the active scene that show a battle map on the device, and the room it
// is in. The room is read when it is nil.
func (s *SceneService) battleMapTargetsOf(ctx context.Context, room *devices.Room, deviceID string) (*devices.Room, []string, error) {
	if s.active == nil {
		return nil, nil, ErrNoActiveScene
	}
	targets, err := s.active.BattleMapTargets()
	if err != nil {
		return nil, nil, err
	}
	if room == nil {
		if room, err = s.room(ctx); err != nil {
			return nil, nil, err
		}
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
		return nil, nil, fmt.Errorf("device %q: %w", deviceID, ErrNoBattleMap)
	}

	return room, result, nil
}

// changedMaps queues a live change that was made to the active scene for the screens bound to the targets.
func (s *SceneService) changedMaps(ctx context.Context, room *devices.Room, targets []string, update battleMapUpdate) *pending {
	return &pending{
		change:        Change{SceneChanged: true},
		battleMapOnly: true,
		delivery:      s.dispatcher.Update(ctx, room, targets, update),
	}
}

// room reads the room for a change that is about to be made: read it before changing anything, as it can fail. A
// change goes on when its request ends, so this does too.
func (s *SceneService) room(ctx context.Context) (*devices.Room, error) {
	return s.dispatcher.Room(context.WithoutCancel(ctx))
}

// Scenes returns the configuration of every scene that can be activated.
func (s *SceneService) Scenes(ctx context.Context) ([]*scenes.Config, error) {
	return s.configs.ListSceneConfigs(ctx)
}

// BeforeShutdown implements lifecycle.BeforeShutdown: saves the state of the active scene, and gives the devices the
// time ctx has left to handle what they were last told.
func (s *SceneService) BeforeShutdown(ctx context.Context) error {
	err := s.Exit(ctx)
	if werr := s.dispatcher.Wait(ctx); werr != nil {
		SceneLogger.From(ctx).Warn("shutting down while devices still have instructions waiting", "error", werr)
	}

	return err
}

// Exit saves the state of the active scene and deactivates it. Call before shutdown.
func (s *SceneService) Exit(ctx context.Context) error {
	ctx, span := startSpan(ctx, "scenes.Exit")
	defer span.End()

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.active == nil {
		return nil
	}
	if err := s.save(ctx, s.active.State); err != nil {
		return err
	}
	SceneLogger.From(ctx, "sceneId", s.active.ID()).Debug("saved the state of the exited scene")
	s.active, s.sent = nil, scenes.Instructions{}

	return nil
}

func (s *SceneService) load(ctx context.Context, sceneID string) (*scenes.Scene, error) {
	cfg, err := s.config(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	return s.loadState(ctx, s.sessions.CurrentCampaign(), cfg)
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
	if err := s.states.SaveSceneState(ctx, s.sessions.CurrentCampaign(), state); err != nil {
		err = fmt.Errorf("saving state of scene %q: %w", state.SceneID, err)
		xtrace.Fail(trace.SpanFromContext(ctx), err)

		return err
	}

	return nil
}

// leave saves the active scene, if there is one, to switch away from it, and then does the rest of the switch that
// can fail. The scene is saved with its touch screens unlocked, so coming back to it finds them that way. When
// anything fails it is still the active scene, as it was.
func (s *SceneService) leave(ctx context.Context, rest func() error) error {
	if s.active == nil {
		return rest()
	}
	state := s.active.State
	locked := state.TouchLocked
	state.TouchLocked = false

	err := s.save(ctx, state)
	if err == nil {
		err = rest()
	}
	if err != nil {
		state.TouchLocked = locked

		return err
	}
	if locked {
		SceneLogger.From(ctx, "sceneId", state.SceneID).Info("lifted the touch lock of the scene that is switched away from")
	}

	return nil
}

// change mutates the active scene and queues what changed for the devices. The caller holds the lock.
func (s *SceneService) change(ctx context.Context, mutate func(*scenes.Scene) error) (*pending, error) {
	if s.active == nil {
		return nil, ErrNoActiveScene
	}
	room, err := s.room(ctx)
	if err != nil {
		return nil, err
	}

	return s.changeIn(ctx, room, mutate)
}

// changeIn is [SceneService.change] of a scene that is active, in a room that was read already.
func (s *SceneService) changeIn(ctx context.Context, room *devices.Room, mutate func(*scenes.Scene) error) (*pending, error) {
	from := s.active.Ref()
	if err := mutate(s.active); err != nil {
		return nil, err
	}
	// Only fails for a variant that isn't configured, which no mutation can switch to
	ins, err := s.composer.Compose(ctx, s.sessions.CurrentCampaign(), s.active)
	if err != nil {
		return nil, err
	}

	return s.swap(ctx, from, s.sent, &stagedScene{scene: s.active, instructions: ins, room: room}), nil
}

// stagedScene is a scene that is ready to become the active one: what can fail about telling the devices was done.
type stagedScene struct {
	scene        *scenes.Scene
	instructions scenes.Instructions
	room         *devices.Room
}

// stage prepares a scene to be played by the campaign, without changing anything yet.
func (s *SceneService) stage(ctx context.Context, campaignID string, next *scenes.Scene) (*stagedScene, error) {
	ins, err := s.composer.Compose(ctx, campaignID, next)
	if err != nil {
		return nil, err
	}
	room, err := s.room(ctx)
	if err != nil {
		return nil, err
	}

	return &stagedScene{scene: next, instructions: ins, room: room}, nil
}

// swap makes the staged scene the active one and queues what differs from prev for the devices. It can't fail, so
// save everything before it. The scene is active, also when a device fails later. The caller holds the lock.
func (s *SceneService) swap(ctx context.Context, from scenes.Ref, prev scenes.Instructions, next *stagedScene) *pending {
	t := scenes.NewTransition(from, prev, next.scene.Ref(), next.instructions)
	t.CampaignID = s.sessions.CurrentCampaign()
	s.active, s.sent = next.scene, next.instructions
	warnMissingHandouts(ctx, next.scene.ID(), t.Changes)

	// TODO: handle t.Released, e.g. blank screens / stop music for targets the new scene no longer uses.
	p := &pending{
		change:   Change{Transition: t, SceneChanged: true},
		delivery: s.dispatcher.Instruct(ctx, next.room, t.To, t.Changes),
	}
	if t.From != t.To {
		p.event = s.transitions.add(ctx, t)
	}

	return p
}

// SetLayerGroup shows or hides a group of layers of the battle maps of the active scene on the screens.
func (s *SceneService) SetLayerGroup(ctx context.Context, group string, visible bool) (Change, error) {
	ctx, span := startSpan(ctx, "scenes.SetLayerGroup")
	defer span.End()

	return s.update(ctx, func(sc *scenes.Scene) error { return sc.State.SetLayerGroup(group, visible) })
}
