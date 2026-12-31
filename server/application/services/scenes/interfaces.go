package scenes

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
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
	// LoadSceneState returns the saved state of a scene in a campaign, or [scenes.ErrStateNotFound] if it was never saved.
	LoadSceneState(ctx context.Context, campaignID, sceneID string) (*scenes.State, error)
	SaveSceneState(ctx context.Context, campaignID string, state *scenes.State) error
	// DeleteScene removes everything saved of a scene, in every campaign.
	DeleteScene(ctx context.Context, sceneID string) error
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

// BattleMapReader reads the battle map files scenes refer to. Backed by file storage.
type BattleMapReader interface {
	// LoadBattleMap returns the battle map file ref of a scene.
	LoadBattleMap(sceneID, ref string) (*scenes.BattleMap, error)
}

// FileError is a config file that could not be loaded. The scene or room it defines is skipped.
type FileError struct {
	File    string // Path relative to the app config dir, e.g. scenes/cave.yaml
	Message string
}
