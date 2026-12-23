package mapimport

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/DaanV2/mechanus/server/application/observability"
	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/application/services/mapimport")

// MapImportLogger is the logger prefix of the map import.
const MapImportLogger logging.Prefixed = "map-import"

const (
	// The folders of a scene an imported map is written to, as in docs/configuration/battle-maps.md
	importedMapsFolder   = "maps"
	importedImagesFolder = "images"
)

var (
	// ErrImportSceneID is returned when a map can't be imported into a scene with the ID.
	ErrImportSceneID = errors.New("can't use the scene id, ids consist of letters, digits, - and _")
	// ErrImportName is returned for a map name that can't be used.
	ErrImportName = errors.New("invalid map name")
	// ErrImportInFolder is returned when emptying the scene's folder would remove the file that is imported.
	ErrImportInFolder = errors.New("the imported file is in the folder that would be emptied, move it elsewhere first")
)

// SourceMap is a map read from the file of another map maker.
type SourceMap interface {
	// ImageData is the content of the map's image, empty for a map that has none.
	ImageData() []byte
	// ImageExtension is the file extension of the image, including the dot, empty for a map that has none.
	ImageExtension() (string, error)
	// BattleMap converts the map to a battle map showing the image at imageRef, which is empty without an image.
	BattleMap(name, imageRef string) (*scenes.BattleMap, error)
	// Dropped describes what of the map a battle map can't hold.
	Dropped() []string
	// MissingAssets lists the shared assets the map needs that aren't there. The map is converted without them.
	MissingAssets() []string
}

// MapReader reads a map file.
type MapReader func(file string) (SourceMap, error)

// MapReaders are the formats maps can be imported from.
type MapReaders struct {
	Default     MapReader            // Reads files with an extension that isn't listed
	ByExtension map[string]MapReader // Keyed by lower case extension, including the dot
}

// MapSceneLookup finds the configuration of a scene.
type MapSceneLookup interface {
	GetSceneConfig(ctx context.Context, sceneID string) (*scenes.Config, error)
}

// MapSceneFolders are the folders of the scenes that maps are imported into.
type MapSceneFolders interface {
	WriteBattleMap(sceneID string, files scenes.BattleMapFiles) (*scenes.WrittenBattleMap, error)
	InSceneFolder(sceneID, file string) (bool, error)
	SceneFolder(sceneID string) string
}

// MapImport is a map file to import.
type MapImport struct {
	File    string
	SceneID string // Scene to add the map to, empty to take it from the file name
	Name    string // Name of the map and its files, empty to take the file name
	Mode    scenes.WriteMode
}

// ImportedMap tells what an import did.
type ImportedMap struct {
	scenes.WrittenBattleMap

	SceneID        string
	AdaptedSceneID bool   // The file name isn't a scene ID, SceneID was made from it
	Folder         string // The folder of the scene
	MapPath        string // Relative to the folder, as are the other paths
	ImagePath      string
	Columns, Rows  int
	Dropped        []string // What of the map was left out
	Missing        []string // Shared assets the map needs that are not there, such as textures that were not ported
	SceneProblem   error    // Why the scene's configuration can't be loaded, nil when it can
}

// Service imports maps made elsewhere into the folders of scenes.
type Service struct {
	scenes  MapSceneLookup
	folders MapSceneFolders
	readers MapReaders
}

// NewService creates a new Service.
func NewService(sceneLookup MapSceneLookup, folders MapSceneFolders, readers MapReaders) *Service {
	return &Service{scenes: sceneLookup, folders: folders, readers: readers}
}

// Import converts a map file into a battle map and writes it, with its image, into the folder of a scene.
func (s *Service) Import(ctx context.Context, in MapImport) (*ImportedMap, error) {
	ctx, span := tracer.Start(ctx, "map_import.Import")
	defer span.End()

	result, err := s.importMap(ctx, in)
	xtrace.Fail(span, err)
	if result != nil {
		span.SetAttributes(observability.AttrSceneID.String(result.SceneID), attribute.Int("map.missing", len(result.Missing)))
		if len(result.Missing) > 0 {
			// Everything needed to fix it: where each missing asset has to be put, below the shared folder of the app config folder
			MapImportLogger.Warn(ctx, "Map needs textures that are not in the shared assets, upload them there or run maps import-assets",
				"scene", result.SceneID, "assets", result.Missing)
		}
		MapImportLogger.Info(ctx, "Imported map", "scene", result.SceneID, "file", filepath.Base(in.File),
			"mode", in.Mode, "dropped", len(result.Dropped), "missing", len(result.Missing))
	}

	return result, err
}

func (s *Service) importMap(ctx context.Context, in MapImport) (*ImportedMap, error) {
	result, name, err := importTarget(in)
	if err != nil {
		return nil, err
	}

	// The scene is checked before the file is read, as that can take a while
	_, result.SceneProblem = s.scenes.GetSceneConfig(ctx, result.SceneID)
	if result.SceneProblem != nil && !errors.Is(result.SceneProblem, scenes.ErrSceneNotFound) {
		return nil, fmt.Errorf("%w: %w", ErrImportSceneID, result.SceneProblem)
	}

	files, err := s.read(in.File, name, result)
	if err != nil {
		return nil, err
	}
	files.Mode = in.Mode

	if in.Mode == scenes.EmptyFolder {
		inside, err := s.folders.InSceneFolder(result.SceneID, in.File)
		if err != nil {
			return nil, err
		}
		if inside {
			return nil, fmt.Errorf("%s: %w", in.File, ErrImportInFolder)
		}
	}

	written, err := s.folders.WriteBattleMap(result.SceneID, *files)
	if err != nil {
		return nil, fmt.Errorf("adding map to scene %q: %w", result.SceneID, err)
	}
	result.WrittenBattleMap = *written
	result.Folder = s.folders.SceneFolder(result.SceneID)

	return result, nil
}

// read converts the map file, and notes in result what the conversion makes of it.
func (s *Service) read(file, name string, result *ImportedMap) (*scenes.BattleMapFiles, error) {
	reader, ok := s.readers.ByExtension[strings.ToLower(filepath.Ext(file))]
	if !ok {
		reader = s.readers.Default
	}

	source, err := reader(file)
	if err != nil {
		return nil, fmt.Errorf("reading map: %w", err)
	}
	ext, err := source.ImageExtension()
	if err != nil {
		return nil, fmt.Errorf("reading map: %w", err)
	}
	if ext != "" {
		result.ImagePath = path.Join(importedImagesFolder, name+ext)
	}
	result.MapPath = path.Join(importedMapsFolder, name+scenes.BattleMapExtension)

	battleMap, err := source.BattleMap(name, result.ImagePath)
	if err != nil {
		return nil, fmt.Errorf("converting map: %w", err)
	}
	result.Columns, result.Rows = battleMap.Grid.Columns, battleMap.Grid.Rows
	result.Dropped = source.Dropped()
	result.Missing = source.MissingAssets()

	return &scenes.BattleMapFiles{
		MapPath:   result.MapPath,
		Map:       battleMap,
		ImagePath: result.ImagePath,
		Image:     source.ImageData(),
	}, nil
}

// importTarget determines the scene and the name of an imported map, from what is asked for and the file name.
func importTarget(in MapImport) (*ImportedMap, string, error) {
	stem := strings.TrimSuffix(filepath.Base(in.File), filepath.Ext(in.File))

	name := in.Name
	if name == "" {
		name = stem
	}
	// A separator would put the files in another folder than documented
	if strings.ContainsAny(name, `/\`) {
		return nil, "", fmt.Errorf("%w: %q contains a path separator", ErrImportName, name)
	}

	result := &ImportedMap{SceneID: in.SceneID}
	// Maps can't be imported into the scenes of a content pack
	if result.SceneID != "" && !resources.ValidID(result.SceneID) {
		return nil, "", fmt.Errorf("%w: %q", ErrImportSceneID, result.SceneID)
	}
	if result.SceneID == "" {
		result.SceneID = scenes.IDFromName(stem)
		result.AdaptedSceneID = result.SceneID != stem
		if result.SceneID == "" {
			return nil, "", fmt.Errorf("%w: none can be made from the file name %q", ErrImportSceneID, stem)
		}
	}

	return result, name, nil
}
