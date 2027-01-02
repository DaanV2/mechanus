package cmd_config

import (
	"fmt"
	"slices"
	"strings"

	"github.com/DaanV2/mechanus/server/infrastructure/config"
	"github.com/spf13/cobra"
)

// config/schemaCmd represents the config/schema command.
var schemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Output the JSON Schema of the config file",
	Long: `Output a JSON Schema (draft 2020-12) of config.yaml, generated from the settings the server reads.

Every setting has its type, default and description, and the command line flag and
environment variable that set it. Reference a published copy from config.yaml to get
completion and validation in an editor:

  # yaml-language-server: $schema=<url>`,
	Args: cobra.NoArgs,
	RunE: schemaCmdWorkload,
}

func init() {
	rootCmd.AddCommand(schemaCmd)

	schemaCmd.Flags().String("id", "", "The URL the schema is published at, set as its $id")
}

func schemaCmdWorkload(cmd *cobra.Command, _ []string) error {
	id, _ := cmd.Flags().GetString("id")

	sets := config.AllConfigs()
	slices.SortFunc(sets, func(a, b *config.Config) int { return strings.Compare(a.Name(), b.Name()) })

	schema, err := config.BuildSchema(id, sets...)
	if err != nil {
		return fmt.Errorf("building the config schema: %w", err)
	}

	data, err := config.MarshalSchema(schema)
	if err != nil {
		return err
	}

	_, err = cmd.OutOrStdout().Write(data)
	if err != nil {
		return fmt.Errorf("writing the config schema: %w", err)
	}

	return nil
}
