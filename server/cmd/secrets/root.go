package cmd_secrets

import (
	"github.com/spf13/cobra"
)

// AddCommand adds the secrets command to the parent command.
func AddCommand(parent *cobra.Command) {
	cmd := &cobra.Command{
		Use:   "secrets",
		Short: "manage stored secrets",
	}
	cmd.AddCommand(newResetCmd())
	parent.AddCommand(cmd)
}
