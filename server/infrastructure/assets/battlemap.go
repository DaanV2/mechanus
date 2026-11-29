package assets

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// NewBattleMap is a battle map to add to the folder of a scene, with the image it shows. Both paths are relative
// to the scene's folder, the way the map refers to the image.
type NewBattleMap struct {
	MapPath   string // Where the map file goes, ending in [scenes.BattleMapExtension]
	Map       *scenes.BattleMap
	ImagePath string
	Image     []byte
}

// AddBattleMap writes a battle map file and its image into the folder of a scene, for maps made elsewhere that
// are imported. Unlike the other changes, the scene doesn't have to be configured yet, and it has to be a scene:
// there is no battle map in the shared folder. An existing file is not replaced: when either file is there, or
// can't be written, neither is added.
func (m *Manager) AddBattleMap(sceneID string, add NewBattleMap) error {
	if !validName(sceneID) || strings.Contains(sceneID, "/") {
		return fmt.Errorf("scene %q: %w", sceneID, ErrInvalidAsset)
	}
	if err := errors.Join(validateMapPath(add.MapPath), validatePath(add.ImagePath)); err != nil {
		return err
	}
	if err := add.Map.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(add.Map, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding battle map: %w", err)
	}

	folder := path.Join(scenesDir, sceneID)
	if err := os.MkdirAll(filepath.Join(m.dir, folder), 0o750); err != nil {
		return fmt.Errorf("creating %q: %w", folder, err)
	}
	root, err := m.openFolder(folder)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	// The image goes first, so there is never a map without its image
	files := []struct {
		path, temp string
		content    []byte
	}{
		{path: add.ImagePath, temp: uploadPrefix + rand.Text(), content: add.Image},
		{path: add.MapPath, temp: uploadPrefix + rand.Text(), content: append(data, '\n')},
	}
	checkAll := func() error {
		return errors.Join(checkFree(root, add.ImagePath), checkFree(root, add.MapPath))
	}

	// Checked before the content is written, and again when it is all there
	if err := checkAll(); err != nil {
		return err
	}
	defer func() {
		for _, f := range files {
			_ = root.Remove(f.temp) // Gone already when the file was moved in place
		}
	}()
	for _, f := range files {
		if err := m.write(root, f.temp, bytes.NewReader(f.content)); err != nil {
			return fmt.Errorf("saving %q: %w", f.path, err)
		}
	}

	m.lock.Lock()
	defer m.lock.Unlock()

	if err := checkAll(); err != nil {
		return err
	}
	for i, f := range files {
		if _, err := m.move(root, sceneID, folder, f.temp, f.path); err != nil {
			for _, added := range files[:i] {
				_ = root.Remove(added.path)
			}

			return err
		}
	}

	return nil
}

// validateMapPath checks the path of a battle map file, by the same naming rules as [validatePath].
func validateMapPath(p string) error {
	if !scenes.IsBattleMapFile(p) {
		return fmt.Errorf("path %q: %w: a battle map file ends in %s", p, ErrInvalidAsset, scenes.BattleMapExtension)
	}

	return validateNames(p)
}
