package cmd_maps

import (
	"errors"
	"fmt"

	"github.com/DaanV2/mechanus/server/components"
	"github.com/spf13/cobra"
)

// newImportAssetsCmd creates the maps/import-assets command.
func newImportAssetsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "import-assets [dungeondraft folder]",
		Short: "Copies the textures of an installed Dungeondraft, so its maps can be imported",
		Long: `Dungeondraft maps only refer to Dungeondraft's own textures (walls, floors, objects, ...)
and don't hold them. This copies those textures from your installation of Dungeondraft into
the shared assets of the app config folder:

  shared/dungeondraft/<path of the texture>.png

Maps imported with 'maps import' draw them from there. Run this before the import, or when
the import tells that textures are missing, and then import the map again with --force.

The folder is the one holding Dungeondraft.pck (or that file itself). Without one, the usual
places of your operating system are searched. The textures belong to Dungeondraft: they are
copied for your own use and are not to be shared or published.`,
		Example: `mechanus maps import-assets
mechanus maps import-assets "D:\Games\Dungeondraft"`,
		RunE: importAssetsWorkload,
		Args: cobra.MaximumNArgs(1),
	}
}

func importAssetsWorkload(cmd *cobra.Command, args []string) error {
	dir := ""
	if len(args) > 0 {
		dir = args[0]
	}

	source, err := components.DungeondraftTextures(dir)
	if err != nil {
		if dir == "" {
			return fmt.Errorf("%w\npass the folder Dungeondraft is installed in", err)
		}

		return err
	}
	defer func() { _ = source.Close() }()

	service, err := components.BuildTexturePortService()
	if err != nil {
		return err
	}
	result, err := service.Port(cmd.Context(), source)
	if err != nil {
		return err
	}

	cmd.Printf("Copied %d textures from %s to the shared assets (shared/dungeondraft).\n", result.Written, source.Path)
	var problems []error
	for _, list := range []struct {
		title string
		items []string
	}{{"Could not copy", result.Failed}, {"Not copied", result.Skipped}} {
		if len(list.items) == 0 {
			continue
		}
		cmd.PrintErrf("%s %d textures:\n", list.title, len(list.items))
		for _, item := range list.items {
			cmd.PrintErrf("  %s\n", item)
		}
	}
	if len(result.Failed) > 0 {
		problems = append(problems, fmt.Errorf("%d textures could not be copied", len(result.Failed)))
	}

	return errors.Join(problems...)
}
