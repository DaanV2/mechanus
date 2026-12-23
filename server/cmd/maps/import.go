package cmd_maps

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/DaanV2/mechanus/server/application/services/mapimport"
	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/spf13/cobra"
)

const (
	sceneFlag    = "scene"
	nameFlag     = "name"
	forceFlag    = "force"
	cleanAllFlag = "clean-all"
)

var errEmptyFlag = errors.New("flag needs a value")

// newImportCmd creates the maps/import command.
func newImportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import [filepath]",
		Short: "Imports a Universal VTT or Dungeondraft map",
		Long: `Converts a Universal VTT map (.dd2vtt) into a battle map file and its image, and
writes them to the folder of a scene in the app config folder:

  scenes/<scene>/maps/<name>.map.json
  scenes/<scene>/images/<name>.png (or .jpg, .webp)

A Dungeondraft map (.dungeondraft_map) becomes a battle map file alone, which draws with
the textures of Dungeondraft. Copy those first with 'maps import-assets'. When textures
are missing the map is still written and the command ends with an error saying what to
run, after which importing the map again with --force uses them.

What a battle map can't hold (walls, doors, windows, lights, ...) is left out, and the
command lists it. Existing files are only overwritten with --force. --clean-all removes
everything in the folder of the scene before writing.`,
		Example: `mechanus maps import cave.dd2vtt
mechanus maps import tavern.dungeondraft_map
mechanus maps import cave.dd2vtt --force
mechanus maps import "./The Cave.dd2vtt" --scene dungeon --name cave`,
		RunE: importCmdWorkload,
		Args: cobra.ExactArgs(1),
	}

	flags := cmd.Flags()
	flags.String(sceneFlag, "", "ID of the scene to add the map to (default: made from the file name)")
	flags.String(nameFlag, "", "Name of the map and its files (default: the file name without extension)")
	flags.Bool(forceFlag, false, "Overwrite the map file and image when they exist")
	flags.Bool(cleanAllFlag, false, "Remove everything in the folder of the scene before writing, does not need --"+forceFlag)

	return cmd
}

func importCmdWorkload(cmd *cobra.Command, args []string) error {
	request, err := importRequest(cmd, args[0])
	if err != nil {
		return err
	}
	service, err := components.BuildMapImportService()
	if err != nil {
		return err
	}

	result, err := service.Import(cmd.Context(), request)
	switch {
	case errors.Is(err, scenes.ErrBattleMapExists):
		return fmt.Errorf("%w\nUse --%s to overwrite, or --%s to empty the folder of the scene first",
			err, forceFlag, cleanAllFlag)
	case errors.Is(err, mapimport.ErrImportSceneID):
		return fmt.Errorf("set a scene id with --%s: %w", sceneFlag, err)
	case err != nil:
		return err
	}

	if _, err := io.WriteString(cmd.OutOrStdout(), report(result)); err != nil {
		return fmt.Errorf("reporting the import: %w", err)
	}
	if result.SceneProblem != nil {
		cmd.PrintErrf("Scene %q has no config that can be loaded yet: %v\n", result.SceneID, result.SceneProblem)
	}
	if len(result.Missing) > 0 {
		return fmt.Errorf("the map is imported, but %d textures it needs are not available, they are drawn as flat colours or left out:\n  %s\n"+
			"Run 'mechanus maps import-assets' to copy them from Dungeondraft, then import the map again with --%s",
			len(result.Missing), strings.Join(result.Missing, "\n  "), forceFlag)
	}

	return nil
}

// importRequest reads what to import from the flags.
func importRequest(cmd *cobra.Command, file string) (mapimport.MapImport, error) {
	request := mapimport.MapImport{File: file, Mode: scenes.KeepExisting}
	flags := cmd.Flags()

	for flag, value := range map[string]*string{sceneFlag: &request.SceneID, nameFlag: &request.Name} {
		v, err := flags.GetString(flag)
		if err != nil {
			return request, err
		}
		// Empty would silently mean the default
		if flags.Changed(flag) && v == "" {
			return request, fmt.Errorf("--%s: %w", flag, errEmptyFlag)
		}
		*value = v
	}

	force, forceErr := flags.GetBool(forceFlag)
	cleanAll, cleanErr := flags.GetBool(cleanAllFlag)
	switch {
	case cleanAll:
		request.Mode = scenes.EmptyFolder
	case force:
		request.Mode = scenes.ReplaceExisting
	}

	return request, errors.Join(forceErr, cleanErr)
}

// report tells what was written, what was lost, and how to use the map.
func report(result *mapimport.ImportedMap) string {
	b := &strings.Builder{}
	list := func(title string, items []string) {
		if len(items) == 0 {
			return
		}
		b.WriteString(title + ":\n")
		for _, item := range items {
			fmt.Fprintf(b, "  %s\n", item)
		}
	}

	if result.AdaptedSceneID {
		fmt.Fprintf(b, "The file name isn't a scene ID, using scene %q. Choose another with --%s.\n", result.SceneID, sceneFlag)
	}
	list("Removed from the folder first", result.Removed)
	fmt.Fprintf(b, "Imported a %d x %d map into scene %q:\n", result.Columns, result.Rows, result.SceneID)
	for _, p := range []string{result.MapPath, result.ImagePath} {
		if p != "" {
			fmt.Fprintf(b, "  %s\n", filepath.Join(result.Folder, filepath.FromSlash(p)))
		}
	}
	list("Overwritten", result.Replaced)
	list("Left out, as a battle map can't hold it", result.Dropped)
	fmt.Fprintf(b, "Show the map with this screen instruction in the scene config:\n  { view: battlemap, asset: %q }\n", result.MapPath)

	return b.String()
}
