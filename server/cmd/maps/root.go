package cmd_maps

import (
	"github.com/spf13/cobra"
)

// newRootCmd creates the maps/root command.
func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "maps",
		Short: "manage maps",
	}
	cmd.AddCommand(newImportCmd(), newImportAssetsCmd())

	return cmd
}

// AddCommand adds the maps command to the parent command.
func AddCommand(parent *cobra.Command) {
	parent.AddCommand(newRootCmd())
}
