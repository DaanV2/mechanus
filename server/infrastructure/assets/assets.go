package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/config/paths"
)

const (
	// RoutePrefix is the URL path assets are served under.
	RoutePrefix = "/assets/"
	// VersionQuery is the query parameter holding the content hash.
	VersionQuery = "v"

	scenesDir = "scenes"
	sharedDir = "shared"
)

var (
	// ErrInvalidAsset is returned for references that point outside the asset folders.
	ErrInvalidAsset = errors.New("invalid asset reference")
)

// Resolved is an asset reference resolved to something a screen can load.
type Resolved struct {
	URL       string // URL the client loads the asset from
	MediaType string // MIME type guessed from the extension, empty when unknown
}

// Store resolves asset references and serves the asset files. Safe for concurrent use.
type Store struct {
	root fs.FS

	lock   sync.Mutex
	hashes map[string]hashEntry // file path -> content hash, invalidated on size / modtime change
}

type hashEntry struct {
	size    int64
	modTime time.Time
	hash    string
}

// NewStore creates a store serving assets from the given file system, laid out as described in the
// package documentation.
func NewStore(root fs.FS) *Store {
	return &Store{root: root, hashes: map[string]hashEntry{}}
}

// NewAppStore creates a store serving assets from the app config folder.
func NewAppStore() (*Store, error) {
	dir, err := paths.GetAppConfigDir()
	if err != nil {
		return nil, fmt.Errorf("asset folder: %w", err)
	}

	return NewStore(os.DirFS(dir)), nil
}

// Resolve turns an asset reference from the configuration of the given scene into a URL a screen can load.
//
//   - A path relative to the scene's folder, `maps/cave.webp`, is a scene asset, in
//     `<app config dir>/scenes/<scene id>/`.
//   - `shared:/monsters/goblins/goblin.png` is a shared asset, in `<app config dir>/shared/`.
//   - Absolute http(s) URLs are passed through untouched.
//
// A content pack has both folders below `<app config dir>/packs/<pack id>/`. In the configuration of a
// pack's scene, `shared:/` means the pack's shared folder, or the GM's when the pack doesn't have the file.
// The GM's own configuration can use a pack's shared assets with `<pack id>:shared:/`.
//
// Resolved URLs carry a content hash (`?v=<hash>`), so screens can cache them for as long as the file
// does not change.
//
//documentit:markdown docs/architecture/communication/assets.md "## References"
func (s *Store) Resolve(sceneID, ref string) (*Resolved, error) {
	if ref == "" {
		return nil, fmt.Errorf("empty reference: %w", ErrInvalidAsset)
	}
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return &Resolved{URL: ref, MediaType: mediaType(ref)}, nil
	}

	candidates, err := filePaths(sceneID, ref)
	if err != nil {
		return nil, err
	}
	var p, hash string
	for _, p = range candidates {
		// A pack without the file falls back to the GM's
		if hash, err = s.hash(p); !errors.Is(err, fs.ErrNotExist) {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("asset %q of scene %q: %w", ref, sceneID, err)
	}

	u := url.URL{Path: RoutePrefix + p, RawQuery: url.Values{VersionQuery: {hash}}.Encode()}

	return &Resolved{URL: u.String(), MediaType: mediaType(p)}, nil
}

// Open opens the file an asset reference of the given scene points to, for files the server reads
// itself such as battle maps. Absolute URLs are not supported.
func (s *Store) Open(sceneID, ref string) (fs.File, error) {
	candidates, err := filePaths(sceneID, ref)
	if err != nil {
		return nil, err
	}
	var f fs.File
	for _, p := range candidates {
		if !linkFree(s.root, p) {
			return nil, fmt.Errorf("asset %q of scene %q: %w", ref, sceneID, ErrInvalidAsset)
		}
		if f, err = s.root.Open(p); !errors.Is(err, fs.ErrNotExist) {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("asset %q of scene %q: %w", ref, sceneID, err)
	}

	return f, nil
}

// LoadBattleMap reads the battle map file an asset reference of the given scene points to.
func (s *Store) LoadBattleMap(sceneID, ref string) (*scenes.BattleMap, error) {
	f, err := s.Open(sceneID, ref)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	m, err := scenes.ParseBattleMap(f)
	if err != nil {
		return nil, fmt.Errorf("%q: %w", ref, err)
	}

	return m, nil
}

// servable reports whether a file path may be served: only files inside a scene's folder or the
// shared folder, of the GM or of a content pack. This keeps scene configs (scenes/<id>.dat) and everything
// else private.
func servable(p string) bool {
	if !fs.ValidPath(p) {
		return false
	}
	parts := strings.Split(p, "/")
	switch parts[0] {
	case sharedDir:
		return len(parts) >= 2
	case scenesDir:
		return len(parts) >= 3
	case resources.PacksFolder:
		// The same two folders, below the pack's own
		return len(parts) >= 4 && resources.ValidID(parts[1]) && parts[2] != resources.PacksFolder && servable(strings.Join(parts[2:], "/"))
	default:
		return false
	}
}

func (s *Store) hash(p string) (string, error) {
	if !linkFree(s.root, p) {
		return "", fmt.Errorf("%q is a link: %w", p, ErrInvalidAsset)
	}
	info, err := fs.Stat(s.root, p)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("%q is a folder: %w", p, ErrInvalidAsset)
	}

	s.lock.Lock()
	entry, ok := s.hashes[p]
	s.lock.Unlock()
	if ok && entry.size == info.Size() && entry.modTime.Equal(info.ModTime()) {
		return entry.hash, nil
	}

	f, err := s.root.Open(p)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	sum := hex.EncodeToString(h.Sum(nil))[:16]

	s.lock.Lock()
	s.hashes[p] = hashEntry{size: info.Size(), modTime: info.ModTime(), hash: sum}
	s.lock.Unlock()

	return sum, nil
}

// isBattleMap reports whether the file at p is a battle map file. A file system can know a file by more names
// than its own: Windows ignores trailing dots and spaces, and has short names such as CAVEMA~1.JSO. So besides the
// name that was asked for, the file is compared with the battle maps in its folder.
func (s *Store) isBattleMap(p string, info fs.FileInfo) bool {
	named := func(name string) bool { return strings.HasSuffix(strings.ToLower(name), scenes.BattleMapExtension) }
	if named(p) {
		return true
	}

	dir := path.Dir(p)
	entries, err := fs.ReadDir(s.root, dir)
	if err != nil {
		return true // Can't tell, so it isn't served
	}

	return slices.ContainsFunc(entries, func(entry fs.DirEntry) bool {
		if !named(entry.Name()) {
			return false
		}
		battleMap, err := fs.Stat(s.root, path.Join(dir, entry.Name()))

		return err == nil && os.SameFile(info, battleMap)
	})
}

// forget drops the cached content hash of a file that was changed or removed.
func (s *Store) forget(p string) {
	s.lock.Lock()
	defer s.lock.Unlock()

	delete(s.hashes, p)
}

// ServeHTTP serves asset files below [RoutePrefix]. Requests carrying a version hash are cacheable
// forever, as a changed file gets a new hash.
func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := strings.CutPrefix(r.URL.Path, RoutePrefix)
	if !ok || !servable(p) || !linkFree(s.root, p) {
		http.NotFound(w, r)

		return
	}

	// Battle map files are read by the server, they name where hidden entities are
	info, err := fs.Stat(s.root, p)
	if err != nil || info.IsDir() || s.isBattleMap(p, info) {
		http.NotFound(w, r)

		return
	}

	// Assets are uploaded files on the origin of the web client: opened on their own, they must not run scripts
	// (an SVG can hold them) or be taken for another type
	w.Header().Set("Content-Security-Policy", "sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if t := mediaType(p); t != "" {
		w.Header().Set("Content-Type", t)
	}

	if r.URL.Query().Get(VersionQuery) != "" {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}

	http.ServeFileFS(w, r, s.root, p) //nolint:gosec // G703 p is checked by servable: a valid fs path inside the asset folders
}

// HasImage reports whether the reference of a shared asset is an image that exists, see [scenes.ImageLibrary].
func (s *Store) HasImage(ref string) bool {
	resolved, err := s.Resolve("", ref)

	return err == nil && strings.HasPrefix(resolved.MediaType, "image/")
}

// IsImageName reports whether a file of this name is an image, see [IsImage].
func (s *Store) IsImageName(name string) bool {
	return IsImage(name)
}
