package scenestore

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/config/configfile"
)

// The GM's own shared tokens can also be changed in the app. They stay the same files: a change rewrites the
// file, without the comments it had. The files of content packs are never written.

var (
	// ErrTokenExists is returned when a token is created with the ID of another.
	ErrTokenExists = errors.New("there is a token with this id already")
	// ErrTokenNotFound is returned when there is no token of the GM's own with the ID.
	ErrTokenNotFound = errors.New("no such token")
)

// SharedToken is a shared token as it is listed.
type SharedToken struct {
	Ref   string // The ID entities refer to it with, with the pack it is in (see [resources.JoinID])
	Pack  string // Empty for the GM's own
	Token scenes.Token
}

// ListTokens returns the shared tokens that can be used, sorted by reference. Files that can't be loaded are
// left out, see [ConfigStore.Errors].
func (c *ConfigStore) ListTokens(ctx context.Context) ([]SharedToken, error) {
	var result []SharedToken
	for _, pack := range append([]string{""}, c.listPacks(ctx)...) {
		files := byTokenID(c.tokenFiles(ctx, pack))
		for _, id := range slices.Sorted(maps.Keys(files)) {
			token, _, err := loadToken(files[id], pack, id)
			if err != nil || token == nil {
				continue
			}
			ref := id
			if pack != "" {
				ref = resources.JoinID(pack, id)
			}
			result = append(result, SharedToken{Ref: ref, Pack: pack, Token: *token})
		}
	}

	return result, nil
}

// SaveToken writes one of the GM's own shared tokens: a new one with create, else an existing one.
func (c *ConfigStore) SaveToken(ctx context.Context, token *scenes.Token, create bool) error {
	if err := validateSharedToken(token, ""); err != nil {
		return err
	}

	c.writeLock.Lock()
	defer c.writeLock.Unlock()

	files := byTokenID(c.tokenFiles(ctx, ""))[token.ID]
	root, err := c.tokensRoot()
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	name := token.ID + ".yaml"
	switch {
	case create:
		if len(files) > 0 || anyTokenFile(root, token.ID) {
			return fmt.Errorf("%q: %w", token.ID, ErrTokenExists)
		}
		if err := root.MkdirAll(path.Dir(name), 0o750); err != nil {
			return fmt.Errorf("creating the folder of token %q: %w", token.ID, err)
		}
	case len(files) == 0:
		return fmt.Errorf("%q: %w", token.ID, ErrTokenNotFound)
	case len(files) > 1 || !configfile.IsConfigFile(files[0].id):
		return fmt.Errorf("%q: %w: fix the files of this token by hand", token.ID, ErrDuplicateID)
	default:
		name = files[0].id
	}

	// The ID is left out, the path of the file says it
	data, err := configfile.Encode(name, TokenMigrations.Current(), struct {
		Name  string        `json:"name"`
		Looks []scenes.Look `json:"looks"`
	}{Name: token.Name, Looks: token.Looks})
	if err != nil {
		return fmt.Errorf("encoding token %q: %w", token.ID, err)
	}

	return replaceTokenFile(root, name, data)
}

// DeleteToken removes the file of one of the GM's own shared tokens.
func (c *ConfigStore) DeleteToken(ctx context.Context, id string) error {
	c.writeLock.Lock()
	defer c.writeLock.Unlock()

	files := byTokenID(c.tokenFiles(ctx, ""))[id]
	if len(files) == 0 {
		return fmt.Errorf("%q: %w", id, ErrTokenNotFound)
	}
	root, err := c.tokensRoot()
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	for _, f := range files {
		if err := root.Remove(f.id); err != nil {
			return fmt.Errorf("deleting token %q: %w", id, err)
		}
	}

	return nil
}

// tokensRoot opens the GM's tokens folder, confining writes to it.
func (c *ConfigStore) tokensRoot() (*os.Root, error) {
	dir := filepath.Join(c.dir, tokensFolder)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("creating the tokens folder: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("opening the tokens folder: %w", err)
	}

	return root, nil
}

// anyTokenFile reports whether there is a file for the ID, also one that differs in case on a file system that
// doesn't tell those apart.
func anyTokenFile(root *os.Root, id string) bool {
	return slices.ContainsFunc(configfile.Extensions(), func(ext string) bool {
		_, err := root.Lstat(id + ext)

		return !errors.Is(err, fs.ErrNotExist)
	})
}

// replaceTokenFile writes a file in one go, so it is never read half written.
func replaceTokenFile(root *os.Root, name string, data []byte) error {
	temp := path.Join(path.Dir(name), "."+path.Base(name)+".tmp")
	if err := root.WriteFile(temp, data, 0o640); err != nil {
		return fmt.Errorf("writing %q: %w", name, err)
	}
	if err := root.Rename(temp, name); err != nil {
		return errors.Join(fmt.Errorf("writing %q: %w", name, err), root.Remove(temp))
	}

	return nil
}
