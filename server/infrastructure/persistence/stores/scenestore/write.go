package scenestore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/config/configfile"
)

// The store's writing side, used by the editor. A file is identified by the hash of its content, the revision, so a
// write never replaces a file that changed since it was read, such as one edited by hand.

const (
	// newFileExtension is the format of the files the store creates, existing ones keep theirs.
	newFileExtension = ".yaml"
	newFileMode      = 0o640
)

// reservedNames can't be used as a file name on Windows, with any extension.
var reservedNames = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)$`)

// ReadSceneConfig implements authoring.ConfigAuthor: it reads the file of a scene for editing, together with its
// revision.
func (c *ConfigStore) ReadSceneConfig(ctx context.Context, sceneID string) (*scenes.Config, string, error) {
	pack, id, err := splitSceneID(sceneID)
	if err != nil {
		return nil, "", err
	}

	var files []configFile
	if pack == "" {
		files = c.filesFor(ctx, scenesFolder, id)
	} else {
		files = withID(c.packSceneFiles(ctx, pack), id)
	}
	// Taken before decoding: a change in between makes saving fail instead of overwriting it
	revision, err := revisionOf(files)
	if err != nil {
		return nil, "", err
	}
	cfg, file, err := loadScene(files, pack, id)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %s: %w", scenes.ErrConfigUnreadable, file, err)
	}
	if cfg == nil {
		return nil, "", fmt.Errorf("%q: %w", sceneID, scenes.ErrSceneNotFound)
	}

	return cfg, revision, nil
}

// WriteSceneConfig implements authoring.ConfigAuthor: it replaces the file of a scene that still has the given
// revision, or creates one when the revision is empty. It returns the new revision.
func (c *ConfigStore) WriteSceneConfig(ctx context.Context, cfg *scenes.Config, revision string) (string, error) {
	if strings.Contains(cfg.ID, resources.PackSeparator) {
		return "", fmt.Errorf("scene %q of a content pack: %w", cfg.ID, scenes.ErrConfigReadOnly)
	}

	return c.write(ctx, scenesFolder, cfg.ID, SceneMigrations, cfg, revision)
}

// DeleteSceneConfig implements authoring.ConfigAuthor: it removes the file of a scene that still has the given
// revision. The folder with the scene's assets stays.
func (c *ConfigStore) DeleteSceneConfig(ctx context.Context, sceneID, revision string) error {
	if strings.Contains(sceneID, resources.PackSeparator) {
		return fmt.Errorf("scene %q of a content pack: %w", sceneID, scenes.ErrConfigReadOnly)
	}
	if err := validateID(sceneID); err != nil {
		return err
	}

	c.writeLock.Lock()
	defer c.writeLock.Unlock()

	files := c.filesFor(ctx, scenesFolder, sceneID)
	switch {
	case len(files) == 0:
		return fmt.Errorf("%q: %w", sceneID, scenes.ErrSceneNotFound)
	case len(files) > 1:
		return fmt.Errorf("%w: %w: %q", scenes.ErrConfigUnreadable, ErrDuplicateID, sceneID)
	}
	current, err := revisionOf(files)
	if err != nil {
		return err
	}
	if current != revision {
		return fmt.Errorf("%q: %w", sceneID, scenes.ErrConfigChanged)
	}
	// Of a linked file only the link is removed
	if err := os.Remove(files[0].abs); err != nil {
		return fmt.Errorf("deleting %q: %w", sceneID, err)
	}

	return nil
}

// ReadRoomConfig implements authoring.ConfigAuthor: it reads the room file for editing, together with its
// revision. Without a file it returns an empty room and no revision.
func (c *ConfigStore) ReadRoomConfig(ctx context.Context) (*devices.Room, string, error) {
	files := c.filesFor(ctx, roomsFolder, c.roomID)
	revision, err := revisionOf(files)
	if err != nil {
		return nil, "", err
	}
	// Decoded anew, so the caller can't change the room [ConfigStore.CurrentRoom] keeps
	room, file, err := c.loadRoom(files)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %s: %w", scenes.ErrConfigUnreadable, file, err)
	}
	if room == nil {
		room = devices.NewRoom(c.roomID, "")
	}

	return room, revision, nil
}

// WriteRoomConfig implements authoring.ConfigAuthor, see [ConfigStore.WriteSceneConfig].
func (c *ConfigStore) WriteRoomConfig(ctx context.Context, room *devices.Room, revision string) (string, error) {
	room.ID = c.roomID
	result, err := c.write(ctx, roomsFolder, c.roomID, RoomMigrations, room, revision)

	// The size and time of the new file can match what was read before
	c.lock.Lock()
	c.room = roomRead{}
	c.lock.Unlock()

	return result, err
}

// write encodes v into the config file of an ID, through a temporary file so a reader never sees half of it.
func (c *ConfigStore) write(ctx context.Context, folder, id string, migrations configfile.Migrations, v any, revision string) (string, error) {
	if err := validateID(id); err != nil {
		return "", err
	}
	if reservedNames.MatchString(id) {
		return "", fmt.Errorf("%q is reserved by Windows: %w", id, ErrInvalidID)
	}

	c.writeLock.Lock()
	defer c.writeLock.Unlock()

	var files []configFile
	for _, f := range c.listFolder(ctx, folder) {
		existing := configfile.ID(f.rel)
		switch {
		case existing == id:
			files = append(files, f)
		case strings.EqualFold(existing, id):
			// The same file on Windows and macOS
			return "", fmt.Errorf("%q differs only in capitals from %q: %w", id, existing, scenes.ErrConfigExists)
		}
	}

	target := filepath.Join(c.dir, folder, id+newFileExtension)
	mode := fs.FileMode(newFileMode)
	switch {
	case len(files) > 1:
		return "", fmt.Errorf("%w: %w: %q", scenes.ErrConfigUnreadable, ErrDuplicateID, id)
	case len(files) == 1 && revision == "":
		return "", fmt.Errorf("%q: %w", id, scenes.ErrConfigExists)
	case len(files) == 0 && revision != "":
		return "", fmt.Errorf("%q: %w", id, scenes.ErrConfigChanged)
	case len(files) == 1:
		current, err := revisionOf(files)
		if err != nil {
			return "", err
		}
		if current != revision {
			return "", fmt.Errorf("%q: %w", id, scenes.ErrConfigChanged)
		}
		// A linked file stays a link
		if target, err = filepath.EvalSymlinks(files[0].abs); err != nil {
			return "", err
		}
		info, err := os.Stat(target)
		if err != nil {
			return "", err
		}
		mode = info.Mode().Perm()
	}

	data, err := configfile.Encode(target, migrations.Current(), v)
	if err != nil {
		return "", fmt.Errorf("encoding %q: %w", id, err)
	}
	// Nothing is written that could not be loaded again
	if err := configfile.Decode(target, data, migrations, new(map[string]any)); err != nil {
		return "", fmt.Errorf("%w: %q would not load again: %w", scenes.ErrInvalidConfig, id, err)
	}
	if err := replaceFile(target, data, mode); err != nil {
		return "", fmt.Errorf("writing %q: %w", id, err)
	}

	return hashOf(data), nil
}

// replaceFile writes data next to name, under a name that isn't read as a config file, and renames it over name.
func replaceFile(name string, data []byte, mode fs.FileMode) (err error) {
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(name), ".save-*")
	if err != nil {
		return err
	}
	defer func() {
		if remove := os.Remove(tmp.Name()); remove != nil && !errors.Is(remove, fs.ErrNotExist) {
			err = errors.Join(err, remove)
		}
	}()

	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), name)
}

// revisionOf hashes the config file of an ID, empty when it has none or more than one (which loading reports).
func revisionOf(files []configFile) (string, error) {
	if len(files) != 1 {
		return "", nil
	}
	//nolint:gosec // the path is built from the config dir and a directory listing
	data, err := os.ReadFile(files[0].abs)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	return hashOf(data), nil
}

func hashOf(data []byte) string {
	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:])
}
