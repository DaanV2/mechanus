package cmd_secrets

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/spf13/cobra"
)

// newResetCmd creates the secrets/reset command.
func newResetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reset",
		Short: "Delete the encrypted secrets, when their key is lost",
		Long: "Delete the encrypted secrets from the database, when their key is lost. Everyone has to log in again, screens " +
			"and integrations have to be paired again and API tokens created again. Stop the server first.",
		Args: cobra.NoArgs,
		RunE: resetWorkload,
	}
	cmd.Flags().Bool("yes", false, "Don't ask for confirmation")
	persistence.DatabaseConfigSet.AddToSet(cmd.Flags())

	return cmd
}

func resetWorkload(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	yes, err := cmd.Flags().GetBool("yes")
	if err != nil {
		return err
	}
	if !yes {
		cmd.Print("This deletes every encrypted secret: everyone has to log in again, screens have to be paired again, integrations set up again and API tokens created again. Type 'yes' to go on: ")
		// Anything but "yes" cancels, so does no input at all
		answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
		if strings.TrimSpace(answer) != "yes" {
			cmd.Println("Nothing deleted")

			return nil
		}
	}

	opts, err := components.GetDatabaseOptions()
	if err != nil {
		return err
	}
	db, err := components.SetupDatabase(ctx, opts...)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer func() { _ = db.Close(ctx) }()

	count, err := components.ResetSecrets(ctx, db)
	if err != nil {
		return fmt.Errorf("resetting the secrets: %w", err)
	}
	cmd.Printf("%d secrets deleted\n", count)

	return nil
}
