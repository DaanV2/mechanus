package components

import (
	"fmt"
	"os"

	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/dungeondraft"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/uvtt"
	"github.com/DaanV2/mechanus/server/pkg/paths"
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
			dungeondraft.Extension: readDungeondraft,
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

func readDungeondraft(file string) (application.SourceMap, error) {
	return nil, dungeondraft.Open(file)
}
