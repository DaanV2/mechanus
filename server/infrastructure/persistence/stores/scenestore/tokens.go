package scenestore

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/config/configfile"
)

// Shared tokens are config files in <dir>/tokens, one token per file, in folders nested as the GM likes. The ID of a
// token is its path below that folder without the extension, such as monsters/goblin. A content pack adds its own in
// <dir>/packs/<pack id>/tokens, known as <pack id>:<token id>.

const tokensFolder = "tokens"

// TokenMigrations upgrades older token files, see [configfile.Migrations].
var TokenMigrations = configfile.Migrations{}

// scanTokens reads every shared token file and returns the errors by file.
func (c *ConfigStore) scanTokens(ctx context.Context) map[string]error {
	errs := map[string]error{}
	for _, pack := range append([]string{""}, c.listPacks(ctx)...) {
		for id, files := range byTokenID(c.tokenFiles(ctx, pack)) {
			if _, file, err := loadToken(files, pack, id); err != nil {
				errs[file] = err
			}
		}
	}

	return errs
}

// ResolveSharedTokens implements application.SceneConfigStore: it reads the shared tokens the entities of the
// scene refer to into the configuration. A token that can't be found or loaded is left out, its entities are drawn
// as placeholders.
func (c *ConfigStore) ResolveSharedTokens(ctx context.Context, cfg *scenes.Config) {
	own, _ := resources.SplitID(cfg.ID)
	folders := map[string]map[string][]configFile{} // Pack -> ID -> files
	for i := range cfg.Entities {
		ref := cfg.Entities[i].Token
		if ref == "" {
			continue
		}
		if _, ok := cfg.SceneToken(ref); ok {
			continue
		}
		if _, ok := cfg.SharedTokens[ref]; ok {
			continue
		}

		pack, id := resources.SplitID(ref)
		if pack == "" {
			pack = own // A plain ID in a pack's scene means the pack's token
		}
		files, ok := folders[pack]
		if !ok {
			files = byTokenID(c.tokenFiles(ctx, pack))
			folders[pack] = files
		}
		token, file, err := loadToken(files[id], pack, id)
		if err != nil || token == nil {
			logger := ConfigLogger.From(ctx, "sceneId", cfg.ID, "token", ref)
			if err != nil {
				logger = logger.With("file", file, "error", err)
			}
			logger.Warn("shared token not available, its entities are drawn as placeholders")

			continue
		}
		if cfg.SharedTokens == nil {
			cfg.SharedTokens = map[string]scenes.Token{}
		}
		cfg.SharedTokens[ref] = *token
	}
}

// loadToken decodes the file of a shared token, of the GM's own when pack is empty. No files means there is no
// such token (nil, no error).
func loadToken(files []configFile, pack, id string) (*scenes.Token, string, error) {
	return loadOne(files, TokenMigrations, func(token *scenes.Token) error {
		if token.ID == "" {
			token.ID = id
		}
		if token.ID != id {
			return fmt.Errorf("declares id %q, expected the path of the file %q: %w", token.ID, id, ErrInvalidID)
		}

		return validateSharedToken(token, pack)
	})
}

// validateSharedToken checks a shared token of a pack, or of the GM when pack is empty.
func validateSharedToken(token *scenes.Token, pack string) error {
	if err := token.Validate(); err != nil {
		return err
	}
	for _, look := range token.Looks {
		if !resources.IsSharedAsset(look.Asset) {
			return fmt.Errorf("%w: look %q: a shared token can only use %s assets", scenes.ErrInvalidToken, look.Name, resources.SharedAssetPrefix)
		}
		other, _, namesPack := resources.CutPackShared(look.Asset)
		if namesPack && pack != "" && other != pack {
			return fmt.Errorf("%w: look %q: a pack can't refer to another pack", scenes.ErrInvalidToken, look.Name)
		}
	}

	return nil
}

// checkTokenReferences refuses a scene of a pack that refers to the token of another pack.
func checkTokenReferences(cfg *scenes.Config, pack string) error {
	if pack == "" {
		return nil
	}
	for i := range cfg.Entities {
		if other, _ := resources.SplitID(cfg.Entities[i].Token); other != "" && other != pack {
			return fmt.Errorf("%w: entity %q: a pack can't refer to another pack", scenes.ErrInvalidEntity, cfg.Entities[i].ID)
		}
	}

	return nil
}

// byTokenID groups token file candidates by the ID they are for.
func byTokenID(files []configFile) map[string][]configFile {
	result := map[string][]configFile{}
	for _, f := range files {
		id := strings.TrimSuffix(f.id, path.Ext(f.id))
		result[id] = append(result[id], f)
	}

	return result
}

// tokenFiles returns the config file candidates of the shared tokens of a pack, or of the GM when pack is empty,
// from all folders. Links in a pack are not followed.
func (c *ConfigStore) tokenFiles(ctx context.Context, pack string) []configFile {
	folder := tokensFolder
	if pack != "" {
		if !resources.ValidID(pack) {
			return nil
		}
		folder = path.Join(resources.PacksFolder, pack, tokensFolder)
		if info, err := os.Lstat(filepath.Join(c.dir, filepath.FromSlash(folder))); err != nil || !info.IsDir() {
			return nil
		}
	}

	dir := filepath.Join(c.dir, filepath.FromSlash(folder))
	var result []configFile
	err := fs.WalkDir(os.DirFS(dir), ".", func(p string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil && p == ".":
			return err
		case err != nil:
			ConfigLogger.From(ctx).Warn("could not list a tokens folder, skipping it", "folder", path.Join(folder, p), "error", err)

			return fs.SkipDir
		case entry.IsDir():
			if p != "." && strings.HasPrefix(entry.Name(), ".") {
				return fs.SkipDir
			}
		case isCandidate(entry.Name()) && (pack == "" || entry.Type().IsRegular()):
			result = append(result, configFile{abs: filepath.Join(dir, filepath.FromSlash(p)), rel: path.Join(folder, p), id: p})
		}

		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		ConfigLogger.From(ctx).Warn("could not list the tokens folder", "folder", dir, "error", err)

		return nil
	}

	return result
}
