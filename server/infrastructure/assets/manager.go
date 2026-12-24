package assets

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/config/paths"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
)

// ManagerLogger is the logger prefix of the asset manager.
const ManagerLogger logging.Prefixed = "assets"

// uploadPrefix starts the name of a file that is still being uploaded; it is hidden, so it is never listed.
const uploadPrefix = ".upload-"

var (
	// ErrUnsupportedType is returned for files that aren't an image or video the system knows.
	ErrUnsupportedType = errors.New("unsupported file type, use an image (avif, gif, jpg, png, svg, webp) or a video (mp4, webm)")
	// ErrAssetNotFound is returned when there is no asset at a path.
	ErrAssetNotFound = errors.New("asset not found")
	// ErrAssetExists is returned when an upload or rename would replace a file.
	ErrAssetExists = errors.New("there already is a file with this name")
	// ErrAssetTooLarge is returned for uploads over the size limit.
	ErrAssetTooLarge = errors.New("file is too large")
)

// SceneLookup finds configured scenes: assets can only be managed for a scene that exists.
type SceneLookup interface {
	GetSceneConfig(ctx context.Context, sceneID string) (*scenes.Config, error)
}

// Asset is a managed asset file.
type Asset struct {
	Resolved

	SceneID   string // Empty for a shared asset
	Pack      string // The content pack the asset is from, empty for the GM's own
	Path      string // Relative to the scene's folder or the shared folder, with forward slashes
	Reference string // How scene config refers to it
	Size      int64
	ModTime   time.Time
}

// Manager lists and changes the asset files of scenes and the shared folders. It manages images and videos:
// everything else in those folders is left alone, apart from [Manager.WriteBattleMap] importing battle maps.
// Safe for concurrent use.
//
// Every method takes the location of the asset, see [Location]: the scene it belongs to, empty for the shared folder,
// and paths relative to that folder. File access is confined to the folder, also through symbolic links.
type Manager struct {
	dir           string // The app config dir
	store         *Store
	scenes        SceneLookup
	maxUploadSize int64

	// lock serializes changes, so a name that was checked to be free is still free when the file gets it
	lock sync.Mutex
}

// NewManager creates a manager of the assets below dir, which has to be the folder store serves from.
func NewManager(dir string, store *Store, sceneLookup SceneLookup, maxUploadSize int64) *Manager {
	return &Manager{dir: dir, store: store, scenes: sceneLookup, maxUploadSize: maxUploadSize}
}

// NewAppManager creates a manager of the assets in the app config folder, see [NewAppStore].
func NewAppManager(store *Store, sceneLookup SceneLookup, maxUploadSize int64) (*Manager, error) {
	dir, err := paths.GetAppConfigDir()
	if err != nil {
		return nil, fmt.Errorf("asset folder: %w", err)
	}

	return NewManager(dir, store, sceneLookup, maxUploadSize), nil
}

// MaxUploadSize is the size of the largest file that can be saved, in bytes.
func (m *Manager) MaxUploadSize() int64 {
	return m.maxUploadSize
}

// List returns the assets of a scene or the shared folder, sorted by path.
func (m *Manager) List(ctx context.Context, sceneID string) ([]*Asset, error) {
	return m.ListBelow(ctx, sceneID, ".")
}

// ListBelow is [Manager.List] for the assets in one folder of the location, none when that folder isn't there.
func (m *Manager) ListBelow(ctx context.Context, sceneID, dir string) ([]*Asset, error) {
	if err := validateListed(dir); err != nil {
		return nil, err
	}
	folder, err := m.folder(ctx, sceneID)
	if err != nil {
		return nil, err
	}
	root, err := m.openFolder(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return []*Asset{}, nil // Nothing was added yet
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	result := []*Asset{}
	err = fs.WalkDir(root.FS(), dir, func(p string, entry fs.DirEntry, err error) error {
		switch {
		case ctx.Err() != nil:
			return ctx.Err()
		case p == dir && errors.Is(err, fs.ErrNotExist):
			return fs.SkipAll
		case err != nil && p == dir:
			return err
		case err != nil:
			ManagerLogger.From(ctx).Warn("could not list asset folder, skipping it", "folder", path.Join(folder, p), "error", err)

			return fs.SkipDir
		case p != dir && strings.HasPrefix(entry.Name(), "."):
			if entry.IsDir() {
				return fs.SkipDir
			}

			return nil
		case !entry.Type().IsRegular() || !isAssetPath(p):
			return nil
		}

		info, err := entry.Info()
		if err == nil {
			var asset *Asset
			asset, err = m.describe(sceneID, p, info)
			if err == nil {
				result = append(result, asset)
			}
		}
		if err != nil {
			// Removed or unreadable, the other assets are still listed
			ManagerLogger.From(ctx).Warn("could not read asset, skipping it", "file", path.Join(folder, p), "error", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing %q: %w", folder, err)
	}

	return result, nil
}

// validateListed checks the folder of a location that is listed, "." for all of it.
func validateListed(dir string) error {
	if dir == "." {
		return nil
	}

	return validateNames(dir)
}

// BattleMaps returns how scene config refers to the battle map files of a location, sorted.
func (m *Manager) BattleMaps(ctx context.Context, sceneID string) ([]string, error) {
	folder, err := m.folder(ctx, sceneID)
	if err != nil {
		return nil, err
	}
	root, err := m.openFolder(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil // Nothing was added yet
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	pack, scene, err := splitLocation(sceneID)
	if err != nil {
		return nil, err
	}
	result := []string{}
	err = fs.WalkDir(root.FS(), ".", func(p string, entry fs.DirEntry, err error) error {
		switch {
		case ctx.Err() != nil:
			return ctx.Err()
		case err != nil && p == ".":
			return err
		case err != nil:
			ManagerLogger.From(ctx).Warn("could not list asset folder, skipping it", "folder", path.Join(folder, p), "error", err)

			return fs.SkipDir
		case p != "." && strings.HasPrefix(entry.Name(), "."):
			if entry.IsDir() {
				return fs.SkipDir
			}
		case entry.Type().IsRegular() && strings.HasSuffix(strings.ToLower(p), scenes.BattleMapExtension):
			result = append(result, reference(pack, scene, p))
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing battle maps: %w", err)
	}
	slices.Sort(result)

	return result, nil
}

// reference is how scene config refers to the file at p of a location.
func reference(pack, scene, p string) string {
	if scene != "" {
		return p
	}
	// A shared file, referred to with the pack it is in
	if pack != "" {
		return resources.JoinID(pack, resources.SharedAssetPrefix+p)
	}

	return resources.SharedAssetPrefix + p
}

// Save stores a new asset with the given content. An existing file is not replaced.
//
// The content is written to a hidden file first and renamed when complete, so a screen never loads, and caches,
// half a file.
func (m *Manager) Save(ctx context.Context, sceneID, p string, content io.Reader) (*Asset, error) {
	if err := validatePath(p); err != nil {
		return nil, err
	}
	folder, err := m.folder(ctx, sceneID)
	if err != nil {
		return nil, err
	}
	if err := m.checkLinks(folder, p); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(m.dir, folder), 0o750); err != nil {
		return nil, fmt.Errorf("creating %q: %w", folder, err)
	}
	root, err := m.openFolder(folder)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	// Checked before the content is read, and again when it is all there
	if err := checkFree(root, p); err != nil {
		return nil, err
	}

	temp := uploadPrefix + rand.Text()
	defer func() { _ = root.Remove(temp) }() // Gone already when the upload succeeded
	if err := m.write(root, temp, content); err != nil {
		return nil, fmt.Errorf("saving %q: %w", p, err)
	}

	m.lock.Lock()
	defer m.lock.Unlock()

	if err := checkFree(root, p); err != nil {
		return nil, err
	}

	return m.move(root, sceneID, folder, temp, p)
}

// Rename gives an asset a new path within the same folder. An existing file is not replaced.
func (m *Manager) Rename(ctx context.Context, sceneID, from, to string) (*Asset, error) {
	if err := errors.Join(validatePath(from), validatePath(to)); err != nil {
		return nil, err
	}
	folder, root, err := m.existingFolder(ctx, sceneID, from)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	if err := m.checkLinks(folder, from, to); err != nil {
		return nil, err
	}

	m.lock.Lock()
	defer m.lock.Unlock()

	source, err := assetFile(root, from)
	if err != nil {
		return nil, err
	}
	if from == to {
		return m.describe(sceneID, from, source)
	}
	if err := checkFree(root, to); err != nil {
		// Changing the case of a name finds the file itself, on file systems that ignore case
		target, statErr := root.Lstat(to)
		if !strings.EqualFold(from, to) || statErr != nil || !os.SameFile(source, target) {
			return nil, err
		}
	}

	return m.move(root, sceneID, folder, from, to)
}

// Delete removes an asset, it is no longer listed or served.
func (m *Manager) Delete(ctx context.Context, sceneID, p string) error {
	if err := validatePath(p); err != nil {
		return err
	}
	folder, root, err := m.existingFolder(ctx, sceneID, p)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	if err := m.checkLinks(folder, p); err != nil {
		return err
	}

	m.lock.Lock()
	defer m.lock.Unlock()

	if _, err := assetFile(root, p); err != nil {
		return err
	}
	if err := root.Remove(p); err != nil {
		return fmt.Errorf("deleting %q: %w", p, err)
	}
	m.store.forget(path.Join(folder, p))

	return nil
}

// folder returns the asset folder of a location, relative to the app config dir. The scene or pack has to exist.
func (m *Manager) folder(ctx context.Context, location string) (string, error) {
	pack, scene, err := splitLocation(location)
	if err != nil {
		return "", err
	}

	folder := sharedFolder(pack)
	if scene != "" {
		if _, err := m.scenes.GetSceneConfig(ctx, location); err != nil {
			return "", fmt.Errorf("assets of scene: %w", err)
		}
		folder = sceneFolder(pack, scene)
	} else if pack != "" && !m.hasPack(pack) {
		return "", fmt.Errorf("pack %q: %w", pack, ErrPackNotFound)
	}
	// Also the folder itself can't be a link, when it is in a pack
	if err := m.checkLinks(folder, "."); err != nil {
		return "", err
	}

	return folder, nil
}

// openFolder opens an asset folder, confining file access to it. The folder itself may be a symbolic link.
func (m *Manager) openFolder(folder string) (*os.Root, error) {
	root, err := os.OpenRoot(filepath.Join(m.dir, folder))
	if err != nil {
		return nil, fmt.Errorf("opening %q: %w", folder, err)
	}

	return root, nil
}

// existingFolder opens the folder of an existing asset, a missing folder means the asset isn't there.
func (m *Manager) existingFolder(ctx context.Context, sceneID, p string) (string, *os.Root, error) {
	folder, err := m.folder(ctx, sceneID)
	if err != nil {
		return "", nil, err
	}
	root, err := m.openFolder(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil, fmt.Errorf("%q: %w", p, ErrAssetNotFound)
	}

	return folder, root, err
}

// write stores the content in a new file, refusing empty content and content over the size limit.
func (m *Manager) write(root *os.Root, name string, content io.Reader) error {
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return err
	}

	// One byte more than allowed tells a file at the limit from one over it
	size, err := io.Copy(f, io.LimitReader(content, m.maxUploadSize+1))
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	switch {
	case size > m.maxUploadSize:
		return fmt.Errorf("%w: the limit is %d bytes", ErrAssetTooLarge, m.maxUploadSize)
	case size == 0:
		return fmt.Errorf("%w: the file is empty", ErrInvalidAsset)
	}

	return nil
}

// move renames a file to the path of an asset, creating its folders. The caller holds the lock and has checked
// that the path is free.
func (m *Manager) move(root *os.Root, sceneID, folder, from, to string) (*Asset, error) {
	if err := root.MkdirAll(path.Dir(to), 0o750); err != nil {
		return nil, fmt.Errorf("creating the folder of %q: %w", to, err)
	}
	if err := root.Rename(from, to); err != nil {
		return nil, fmt.Errorf("renaming to %q: %w", to, err)
	}
	// A file with the same size and time as the one that was here before must not keep its hash
	m.store.forget(path.Join(folder, from))
	m.store.forget(path.Join(folder, to))

	info, err := root.Lstat(to)
	if err != nil {
		return nil, fmt.Errorf("reading %q: %w", to, err)
	}

	return m.describe(sceneID, to, info)
}

func (m *Manager) describe(sceneID, p string, info fs.FileInfo) (*Asset, error) {
	pack, scene, err := splitLocation(sceneID)
	if err != nil {
		return nil, err
	}
	ref, of := reference(pack, scene, p), sceneID
	if scene == "" {
		of = ""
	}
	resolved, err := m.store.Resolve(of, ref)
	if err != nil {
		return nil, err
	}

	return &Asset{
		Resolved:  *resolved,
		SceneID:   of,
		Pack:      pack,
		Path:      p,
		Reference: ref,
		Size:      info.Size(),
		ModTime:   info.ModTime(),
	}, nil
}

// checkFree reports whether a file can be put at p: nothing is there, and the folders leading to it are folders
// inside the asset folder, or don't exist yet.
func checkFree(root *os.Root, p string) error {
	parts := strings.Split(p, "/")
	for i := 1; i < len(parts); i++ {
		folder := strings.Join(parts[:i], "/")
		info, err := root.Stat(folder)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%q: %w: %w", folder, ErrInvalidAsset, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("%q: %w: it is a file, not a folder", folder, ErrInvalidAsset)
		}
	}

	_, err := root.Lstat(p)
	switch {
	case err == nil:
		return fmt.Errorf("%q: %w", p, ErrAssetExists)
	case errors.Is(err, fs.ErrNotExist):
		return nil
	default:
		return fmt.Errorf("%q: %w: %w", p, ErrInvalidAsset, err)
	}
}

// assetFile returns the file of an existing asset; a folder or a link isn't one.
func assetFile(root *os.Root, p string) (fs.FileInfo, error) {
	info, err := root.Lstat(p)
	if err != nil {
		// Missing, or behind a link that leaves the folder
		return nil, fmt.Errorf("%q: %w: %w", p, ErrAssetNotFound, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%q: %w", p, ErrAssetNotFound)
	}

	return info, nil
}
