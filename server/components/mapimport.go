package components

import (
	"fmt"
	"image"
	_ "image/png" // Ported textures are png
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/config/paths"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/dungeondraft"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/uvtt"
)

// BuildMapImportService wires the import of maps into the scenes of the app config folder.
func BuildMapImportService() (*application.MapImportService, error) {
	dir, err := paths.GetAppConfigDir()
	if err != nil {
		return nil, fmt.Errorf("app config dir: %w", err)
	}

	configs := scenestore.NewConfigStore(dir, scenestore.RoomID)
	folders := assets.NewManager(dir, assets.NewStore(os.DirFS(dir)), configs, assets.MaxUploadSize())

	return application.NewMapImportService(configs, folders, application.MapReaders{
		// New formats are added here
		Default: readUniversalVTT,
		ByExtension: map[string]application.MapReader{
			dungeondraft.Extension: readDungeondraft(dir),
		},
	}), nil
}

func readUniversalVTT(file string) (application.SourceMap, error) {
	data, err := uvtt.Open(file, uvtt.MaxFileSize)
	if err != nil {
		return nil, err
	}

	return data, nil
}

// readDungeondraft reads Dungeondraft maps, drawing them with the textures ported to the shared folder of dir.
func readDungeondraft(dir string) application.MapReader {
	return func(file string) (application.SourceMap, error) {
		m, err := dungeondraft.Open(file, dungeondraft.MaxFileSize, portedTextures(dir))
		if err != nil {
			return nil, err
		}

		return m, nil
	}
}

// portedTextures looks up the textures that were ported to the shared folder of the app config folder dir, and
// remembers what it found.
func portedTextures(dir string) dungeondraft.TextureLookup {
	type size struct {
		width, height int
		ok            bool
	}
	found := map[string]size{}

	return func(resource string) (int, int, bool) {
		if s, ok := found[resource]; ok {
			return s.width, s.height, s.ok
		}
		s := size{}
		if name, ok := dungeondraft.SharedName(resource); ok {
			if f, err := os.Open(filepath.Join(dir, "shared", filepath.FromSlash(name))); err == nil { // #nosec G304 -- inside the app config folder, the name comes from SharedName
				cfg, _, err := image.DecodeConfig(f)
				_ = f.Close()
				s = size{width: cfg.Width, height: cfg.Height, ok: err == nil && cfg.Width > 0 && cfg.Height > 0}
			}
		}
		found[resource] = s

		return s.width, s.height, s.ok
	}
}
