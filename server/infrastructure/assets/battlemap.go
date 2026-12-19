package assets

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xjson"
)

// pendingFile is one of the files [Manager.WriteBattleMap] puts in place.
type pendingFile struct {
	path    string
	content []byte
	temp    string // Holds the content until it is moved in place
}

// SceneFolder returns the folder the assets of a scene are in.
func (m *Manager) SceneFolder(sceneID string) string {
	return filepath.Join(m.dir, scenesDir, sceneID)
}

// InSceneFolder reports whether a file is somewhere in the folder of a scene, also when it is reached through a
// link.
func (m *Manager) InSceneFolder(sceneID, file string) (bool, error) {
	folder, err := os.Stat(m.SceneFolder(sceneID))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("reading the folder of scene %q: %w", sceneID, err)
	}

	abs, err := filepath.Abs(file)
	if err != nil {
		return false, fmt.Errorf("resolving %q: %w", file, err)
	}
	paths := []string{abs}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		paths = append(paths, resolved)
	}

	for _, p := range paths {
		// Every folder above the file is compared, as one folder can be known by more than one name
		for dir := filepath.Dir(p); ; dir = filepath.Dir(dir) {
			if info, err := os.Stat(dir); err == nil && os.SameFile(info, folder) {
				return true, nil
			}
			if dir == filepath.Dir(dir) {
				break
			}
		}
	}

	return false, nil
}

// WriteBattleMap writes a battle map file and its image into the folder of a scene, for maps made elsewhere that
// are imported. Unlike the other changes, the scene doesn't have to be configured yet, and it has to be a scene:
// there is no battle map in the shared folder.
//
// The mode says what happens to the files that are there. Nothing is replaced or removed before the new files are
// checked and written, and when they can't be put in place the folder is left as it was.
func (m *Manager) WriteBattleMap(sceneID string, add scenes.BattleMapFiles) (*scenes.WrittenBattleMap, error) {
	if !validName(sceneID) || strings.Contains(sceneID, "/") {
		return nil, fmt.Errorf("scene %q: %w", sceneID, ErrInvalidAsset)
	}
	errs := []error{validateMapPath(add.MapPath)}
	if add.ImagePath != "" {
		errs = append(errs, validatePath(add.ImagePath))
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	if err := add.Map.Validate(); err != nil {
		return nil, err
	}
	data, err := xjson.MarshalIndent(add.Map)
	if err != nil {
		return nil, fmt.Errorf("encoding battle map: %w", err)
	}

	folder := path.Join(scenesDir, sceneID)
	if err := os.MkdirAll(filepath.Join(m.dir, folder), 0o750); err != nil {
		return nil, fmt.Errorf("creating %q: %w", folder, err)
	}
	root, err := m.openFolder(folder)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	// The image goes first, so there is never a map without its image
	var files []pendingFile
	if add.ImagePath != "" {
		files = append(files, pendingFile{path: add.ImagePath, content: add.Image, temp: uploadPrefix + rand.Text()})
	}
	files = append(files, pendingFile{path: add.MapPath, content: append(data, '\n'), temp: uploadPrefix + rand.Text()})

	// Checked before the content is written, and again when it is all there
	if err := checkWritable(root, files, add.Mode); err != nil {
		return nil, err
	}
	defer func() {
		for _, f := range files {
			_ = root.Remove(f.temp) // Gone already when the file was moved in place
		}
	}()
	for _, f := range files {
		if err := m.write(root, f.temp, bytes.NewReader(f.content)); err != nil {
			return nil, fmt.Errorf("saving %q: %w", f.path, err)
		}
	}

	m.lock.Lock()
	defer m.lock.Unlock()

	if err := checkWritable(root, files, add.Mode); err != nil {
		return nil, err
	}

	return m.place(root, sceneID, folder, files, add.Mode)
}

// place moves the written files to their paths. What is replaced or removed is set aside first, and put back when
// one of the files can't be moved. The caller holds the lock and has checked the paths.
func (m *Manager) place(root *os.Root, sceneID, folder string, files []pendingFile, mode scenes.WriteMode) (*scenes.WrittenBattleMap, error) {
	changes := &folderChanges{root: root, aside: uploadPrefix + rand.Text()}
	if err := root.Mkdir(changes.aside, 0o750); err != nil {
		return nil, fmt.Errorf("preparing %q: %w", folder, err)
	}
	fail := func(err error) (*scenes.WrittenBattleMap, error) {
		if undoErr := changes.revert(); undoErr != nil {
			err = errors.Join(err, fmt.Errorf("could not restore everything, see %q: %w",
				path.Join(folder, changes.aside), undoErr))
		}

		return nil, err
	}

	result := &scenes.WrittenBattleMap{}
	if mode == scenes.EmptyFolder {
		removed, err := changes.empty(files)
		if err != nil {
			return fail(fmt.Errorf("emptying %q: %w", folder, err))
		}
		result.Removed = removed
	}

	for _, f := range files {
		if _, err := root.Lstat(f.path); err == nil && mode == scenes.ReplaceExisting {
			if err := changes.setAside(f.path); err != nil {
				return fail(err)
			}
			result.Replaced = append(result.Replaced, f.path)
		}
		// Folders made for the file have to be gone before one that was set aside can take their name again
		made := missingFolders(root, f.path)
		changes.onRevert(func() error { return removeFolders(root, made) })
		if _, err := m.move(root, sceneID, folder, f.temp, f.path); err != nil {
			return fail(err)
		}
		changes.onRevert(func() error {
			m.store.forget(path.Join(folder, f.path))
			// Moved back, to be removed with the other temporary files
			return root.Rename(f.path, f.temp)
		})
	}

	if err := root.RemoveAll(changes.aside); err != nil {
		return nil, fmt.Errorf("the map is written, but old files are left in %q: %w", path.Join(folder, changes.aside), err)
	}

	return result, nil
}

// folderChanges changes the files of a folder so that it can be undone: what has to go is set aside instead of
// removed.
type folderChanges struct {
	root  *os.Root
	aside string // Folder holding what was set aside. Hidden, so a leftover is neither listed nor served
	undo  []func() error
}

func (c *folderChanges) onRevert(undo func() error) {
	c.undo = append(c.undo, undo)
}

// setAside moves a file or folder out of the way.
func (c *folderChanges) setAside(name string) error {
	to := path.Join(c.aside, rand.Text())
	if err := c.root.Rename(name, to); err != nil {
		return fmt.Errorf("moving %q out of the way: %w", name, err)
	}
	c.onRevert(func() error { return c.root.Rename(to, name) })

	return nil
}

// empty sets aside everything in the folder but the files waiting to be put in place, and returns what that was,
// folders ending in a slash.
func (c *folderChanges) empty(pending []pendingFile) ([]string, error) {
	entries, err := fs.ReadDir(c.root.FS(), ".")
	if err != nil {
		return nil, err
	}

	var result []string
	for _, entry := range entries {
		name := entry.Name()
		if name == c.aside || slices.ContainsFunc(pending, func(f pendingFile) bool { return f.temp == name }) {
			continue
		}
		if err := c.setAside(name); err != nil {
			return nil, err
		}
		// Leftovers of earlier writes are removed too, but weren't the user's files
		if strings.HasPrefix(name, uploadPrefix) {
			continue
		}
		if entry.IsDir() {
			name += "/"
		}
		result = append(result, name)
	}

	return result, nil
}

// revert undoes the changes, the last one first. What can't be put back stays where it was set aside.
func (c *folderChanges) revert() error {
	var errs []error
	for _, undo := range slices.Backward(c.undo) {
		errs = append(errs, undo())
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}

	return c.root.Remove(c.aside)
}

// missingFolders returns the folders leading to p that don't exist yet, the outermost first.
func missingFolders(root *os.Root, p string) []string {
	var result []string
	for dir := path.Dir(p); dir != "."; dir = path.Dir(dir) {
		if _, err := root.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
			result = append(result, dir)
		}
	}
	slices.Reverse(result)

	return result
}

// removeFolders removes empty folders, given outermost first. A folder that was never made is not an error.
func removeFolders(root *os.Root, folders []string) error {
	var errs []error
	for _, dir := range slices.Backward(folders) {
		if _, err := root.Lstat(dir); err == nil {
			errs = append(errs, root.Remove(dir))
		}
	}

	return errors.Join(errs...)
}

// checkWritable checks that the files can be put at their paths in the given mode.
func checkWritable(root *os.Root, files []pendingFile, mode scenes.WriteMode) error {
	check := checkFree
	switch mode {
	case scenes.EmptyFolder:
		return nil // Nothing will be in the way
	case scenes.ReplaceExisting:
		check = checkReplaceable
	case scenes.KeepExisting:
	}

	errs := make([]error, 0, len(files))
	for _, f := range files {
		errs = append(errs, check(root, f.path))
	}
	err := errors.Join(errs...)
	if errors.Is(err, ErrAssetExists) {
		return fmt.Errorf("%w: %w", scenes.ErrBattleMapExists, err)
	}

	return err
}

// checkReplaceable is [checkFree], but also accepts a file that is there to be replaced.
func checkReplaceable(root *os.Root, p string) error {
	err := checkFree(root, p)
	if !errors.Is(err, ErrAssetExists) {
		return err
	}
	if info, statErr := root.Lstat(p); statErr != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%q: %w: only a file can be replaced", p, ErrInvalidAsset)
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
