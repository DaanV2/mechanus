package assets

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// ErrPackNotFound is returned when a content pack is not installed.
var ErrPackNotFound = errors.New("content pack not found")

// Location is how [Manager] is told where assets are: the ID of a scene, empty for the GM's shared folder. The shared
// folder of a content pack is the pack's ID with an empty scene, see [scenes.JoinID]. A scene of a pack carries the
// pack in its ID, so pack only has to be given for a pack's shared folder.
func Location(pack, sceneID string) (string, error) {
	if pack == "" {
		return sceneID, nil
	}
	if !scenes.ValidID(pack) {
		return "", fmt.Errorf("pack %q: %w", pack, ErrInvalidAsset)
	}
	if sceneID == "" {
		return scenes.JoinID(pack, ""), nil
	}
	if of, _ := scenes.SplitID(sceneID); of != pack {
		return "", fmt.Errorf("scene %q is not of pack %q: %w", sceneID, pack, ErrInvalidAsset)
	}

	return sceneID, nil
}

// splitLocation splits a location into its pack and scene, see [Location].
func splitLocation(location string) (pack, scene string, err error) {
	pack, scene = scenes.SplitID(location)
	if strings.Contains(location, scenes.PackSeparator) && !scenes.ValidID(pack) {
		return "", "", fmt.Errorf("%q: %w", location, ErrInvalidAsset)
	}
	if scene != "" && (!validName(scene) || strings.Contains(scene, "/")) {
		return "", "", fmt.Errorf("scene %q: %w", location, ErrInvalidAsset)
	}

	return pack, scene, nil
}

// sharedFolder returns the shared folder of a pack, or of the GM when pack is empty.
func sharedFolder(pack string) string {
	if pack == "" {
		return sharedDir
	}

	return path.Join(scenes.PacksFolder, pack, sharedDir)
}

// sceneFolder returns the folder of a scene of a pack, or of the GM when pack is empty.
func sceneFolder(pack, scene string) string {
	if pack == "" {
		return path.Join(scenesDir, scene)
	}

	return path.Join(scenes.PacksFolder, pack, scenesDir, scene)
}

// filePaths maps a reference in the configuration of a scene to the paths in the asset file system it can mean, the
// first that exists is meant.
//
// The configuration of a pack's scene comes from someone else, so what it refers to can't leave the folder the
// reference starts in, and can't be in another pack. Its shared assets are the pack's own, or else the GM's.
func filePaths(sceneID, ref string) ([]string, error) {
	pack, scene := scenes.SplitID(sceneID)
	if strings.Contains(sceneID, scenes.PackSeparator) && !scenes.ValidID(pack) {
		return nil, fmt.Errorf("scene %q: %w", sceneID, ErrInvalidAsset)
	}

	var (
		paths []string
		err   error
	)
	other, rest, namesPack := cutPackShared(ref)
	switch {
	case namesPack:
		if pack != "" && other != pack {
			return nil, fmt.Errorf("%q: %w: a pack can't refer to another pack", ref, ErrInvalidAsset)
		}
		paths, err = below(rest, sharedFolder(other))
	case strings.HasPrefix(ref, scenes.SharedAssetPrefix):
		rest = strings.TrimPrefix(ref, scenes.SharedAssetPrefix)
		if pack == "" {
			paths = []string{path.Join(sharedDir, rest)}
		} else {
			paths, err = below(rest, sharedFolder(pack), sharedDir)
		}
	default:
		if scene == "" || !fs.ValidPath(scene) || strings.Contains(scene, "/") {
			return nil, fmt.Errorf("scene %q: %w", sceneID, ErrInvalidAsset)
		}
		if pack == "" {
			paths = []string{path.Join(sceneFolder("", scene), ref)}
		} else {
			paths, err = below(ref, sceneFolder(pack, scene))
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%q: %w", ref, err)
	}
	for _, p := range paths {
		if !servable(p) {
			return nil, fmt.Errorf("%q: %w", ref, ErrInvalidAsset)
		}
	}

	return paths, nil
}

// cutPackShared splits a reference to the shared folder of a named pack, such as goblin-caves:shared:/barrel.png.
func cutPackShared(ref string) (pack, rest string, ok bool) {
	pack, rest, ok = strings.Cut(ref, scenes.PackSeparator+scenes.SharedAssetPrefix)
	if !ok || !scenes.ValidID(pack) {
		return "", "", false
	}

	return pack, rest, true
}

// below joins a path to each of the folders, refusing one that would end up outside its folder.
func below(p string, folders ...string) ([]string, error) {
	result := make([]string, 0, len(folders))
	for _, folder := range folders {
		joined := path.Join(folder, p)
		if !strings.HasPrefix(joined, folder+"/") {
			return nil, ErrInvalidAsset
		}
		result = append(result, joined)
	}

	return result, nil
}

// linkFree reports whether the file at p can be used: a pack comes from someone else, so links inside a pack are
// not followed. The folder of the pack itself may be a link, and paths outside the packs aren't checked. What isn't
// there is no link.
func linkFree(root fs.FS, p string) bool {
	parts := strings.Split(p, "/")
	if parts[0] != scenes.PacksFolder {
		return true
	}
	for i := 3; i <= len(parts); i++ {
		info, err := fs.Lstat(root, strings.Join(parts[:i], "/"))
		if errors.Is(err, fs.ErrNotExist) {
			return true
		}
		// Windows reports junctions as irregular files, not as links
		if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
			return false
		}
	}

	return true
}

// Packs returns the IDs of the installed content packs, sorted.
func (m *Manager) Packs() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(m.dir, scenes.PacksFolder))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("listing content packs: %w", err)
	}

	var result []string
	for _, entry := range entries {
		if scenes.ValidID(entry.Name()) && m.hasPack(entry.Name()) {
			result = append(result, entry.Name())
		}
	}

	return result, nil
}

// hasPack reports whether a pack is installed.
func (m *Manager) hasPack(pack string) bool {
	info, err := os.Stat(filepath.Join(m.dir, scenes.PacksFolder, pack))

	return err == nil && info.IsDir()
}

// checkLinks refuses paths of a pack that go through a link, see [linkFree].
func (m *Manager) checkLinks(folder string, paths ...string) error {
	root := os.DirFS(m.dir)
	for _, p := range paths {
		if !linkFree(root, path.Join(folder, p)) {
			return fmt.Errorf("%q: %w: a pack can't have links", p, ErrInvalidAsset)
		}
	}

	return nil
}
