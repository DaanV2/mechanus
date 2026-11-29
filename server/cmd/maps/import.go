package cmd_maps

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/scenestore"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/uvtt"
	"github.com/DaanV2/mechanus/server/pkg/paths"
	"github.com/spf13/cobra"
)

const (
	sceneFlag = "scene"
	nameFlag  = "name"

	// The folders of a scene an imported map is written to, as in docs/configuration/battle-maps.md
	mapsFolder   = "maps"
	imagesFolder = "images"
)

var errInvalidName = errors.New("invalid map name")

// importTarget is where an imported map goes.
type importTarget struct {
	dir     string // The app config dir
	sceneID string
	name    string // Name of the map and its files
}

// newImportCmd creates the maps/import command.
func newImportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import [filepath]",
		Short: "Imports the given universal vtt map",
		Long: `Converts a Universal VTT map (.dd2vtt) into a battle map file and its image, and
writes them to the folder of a scene in the app config folder:

  scenes/<scene>/maps/<name>.map.json
  scenes/<scene>/images/<name>.png (or .jpg, .webp)

Walls, doors, windows and lights are not part of a battle map and are left out.
Existing files are not replaced.`,
		Example: `mechanus maps import cave.dd2vtt
mechanus maps import "./The Cave.dd2vtt" --scene dungeon --name cave`,
		RunE: importCmdWorkload,
		Args: cobra.ExactArgs(1),
	}

	flags := cmd.Flags()
	flags.String(sceneFlag, "", "ID of the scene to add the map to (default: the file name without extension)")
	flags.String(nameFlag, "", "Name of the map and its files (default: the file name without extension)")

	return cmd
}

func importCmdWorkload(cmd *cobra.Command, args []string) error {
	file := args[0]
	target, err := targetOf(cmd, file)
	if err != nil {
		return err
	}

	// The scene is checked before the file is read, as that can take a while
	store := scenestore.NewConfigStore(target.dir, scenestore.RoomID)
	_, sceneErr := store.GetSceneConfig(cmd.Context(), target.sceneID)
	if sceneErr != nil && !errors.Is(sceneErr, scenes.ErrSceneNotFound) {
		return fmt.Errorf("scene id (set one with --%s, using letters, digits, - and _): %w", sceneFlag, sceneErr)
	}

	data, err := uvtt.Open(file, uvtt.MaxFileSize)
	if err != nil {
		return fmt.Errorf("reading map: %w", err)
	}
	ext, err := data.ImageExtension()
	if err != nil {
		return fmt.Errorf("reading map: %w", err)
	}
	imagePath := path.Join(imagesFolder, target.name+ext)
	battleMap, err := data.BattleMap(target.name, imagePath)
	if err != nil {
		return fmt.Errorf("converting map: %w", err)
	}

	add := assets.NewBattleMap{
		MapPath:   path.Join(mapsFolder, target.name+scenes.BattleMapExtension),
		Map:       battleMap,
		ImagePath: imagePath,
		Image:     data.Image,
	}
	manager := assets.NewManager(target.dir, assets.NewStore(os.DirFS(target.dir)), store, assets.MaxUploadSize())
	if err := manager.AddBattleMap(target.sceneID, add); err != nil {
		return fmt.Errorf("adding map to scene %q: %w", target.sceneID, err)
	}

	if _, err := io.WriteString(cmd.OutOrStdout(), report(target, &add, data.Dropped())); err != nil {
		return fmt.Errorf("reporting the import: %w", err)
	}
	if sceneErr != nil {
		cmd.PrintErrf("Scene %q has no config that can be loaded yet: %v\n", target.sceneID, sceneErr)
	}

	return nil
}

// targetOf determines where the map in file goes, from the flags and the file name.
func targetOf(cmd *cobra.Command, file string) (*importTarget, error) {
	stem := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))

	sceneID, err := flagOr(cmd, sceneFlag, stem)
	if err != nil {
		return nil, err
	}
	name, err := flagOr(cmd, nameFlag, stem)
	if err != nil {
		return nil, err
	}
	// A separator would put the files in another folder than documented
	if strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("%w: %q contains a path separator", errInvalidName, name)
	}

	dir, err := paths.GetAppConfigDir()
	if err != nil {
		return nil, fmt.Errorf("app config dir: %w", err)
	}

	return &importTarget{dir: dir, sceneID: sceneID, name: name}, nil
}

// report tells what was written, what was lost, and how to use the map.
func report(target *importTarget, added *assets.NewBattleMap, dropped []string) string {
	folder := filepath.Join(target.dir, "scenes", target.sceneID)

	b := &strings.Builder{}
	fmt.Fprintf(b, "Imported a %d x %d map into scene %q:\n", added.Map.Grid.Columns, added.Map.Grid.Rows, target.sceneID)
	for _, p := range []string{added.MapPath, added.ImagePath} {
		fmt.Fprintf(b, "  %s\n", filepath.Join(folder, filepath.FromSlash(p)))
	}
	if len(dropped) > 0 {
		b.WriteString("Left out, as a battle map can't hold it:\n")
		for _, d := range dropped {
			fmt.Fprintf(b, "  %s\n", d)
		}
	}
	fmt.Fprintf(b, "Show the map with this screen instruction in the scene config:\n  { view: battlemap, asset: %q }\n", added.MapPath)

	return b.String()
}

// flagOr returns the value of a string flag, or fallback when the flag isn't given.
func flagOr(cmd *cobra.Command, flag, fallback string) (string, error) {
	if !cmd.Flags().Changed(flag) {
		return fallback, nil
	}

	return cmd.Flags().GetString(flag)
}
