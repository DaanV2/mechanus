package assets

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
)

// WriteShared stores a file in the shared folder, replacing the one that is there, and creating its folders. It is
// for assets that are ported from elsewhere, so unlike an upload it has no size limit. The name is a slash separated
// path below the shared folder, and can't leave it.
func (m *Manager) WriteShared(name string, content []byte) error {
	if !validName(name) || path.IsAbs(name) || path.Clean(name) != name {
		return fmt.Errorf("shared asset %q: %w", name, ErrInvalidAsset)
	}

	m.lock.Lock()
	defer m.lock.Unlock()

	if err := os.MkdirAll(filepath.Join(m.dir, sharedDir), 0o750); err != nil {
		return fmt.Errorf("creating the shared folder: %w", err)
	}
	root, err := m.openFolder(sharedDir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	if err := root.MkdirAll(path.Dir(name), 0o750); err != nil {
		return fmt.Errorf("creating folder of %q: %w", name, err)
	}

	// Written beside the file and moved in place, so a failure never leaves half a texture behind
	temp := path.Join(path.Dir(name), uploadPrefix+path.Base(name))
	if err := root.WriteFile(temp, content, 0o640); err != nil {
		return fmt.Errorf("writing %q: %w", name, err)
	}
	if err := root.Rename(temp, name); err != nil {
		return errors.Join(fmt.Errorf("moving %q in place: %w", name, err), root.Remove(temp))
	}

	return nil
}
