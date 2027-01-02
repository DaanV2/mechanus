package cmd

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/DaanV2/mechanus/server/application/initialization"
	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/hue"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/mqtt"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/virtual"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/cors"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/http/servers"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/mdns"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/websocket"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

// serverCmd represents the server command.
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "A brief description of your command",
	RunE:  ServerWorkload,
	PreRun: func(cmd *cobra.Command, args []string) {
		log.Info("server starting")
	},
	PostRun: func(cmd *cobra.Command, args []string) {
		log.Info("server stopped")
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// serverCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// serverCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	// flags := serverCmd.Flags()
	servers.ServerConfigSet.AddToSet(serverCmd.Flags())
	persistence.DatabaseConfigSet.AddToSet(serverCmd.Flags())
	initialization.Config.AddToSet(serverCmd.Flags())
	telemetry.OtelConfigSet.AddToSet(serverCmd.Flags())
	cors.CorsConfig.AddToSet(serverCmd.Flags())
	websocket.WebsocketConfigSet.AddToSet(serverCmd.Flags())
	authentication.AuthConfigSet.AddToSet(serverCmd.Flags())
	outputs.IntegrationsConfigSet.AddToSet(serverCmd.Flags())
	mqtt.MQTTConfigSet.AddToSet(serverCmd.Flags())
	mdns.MDNSConfig.AddToSet(serverCmd.Flags())
	hue.ConfigSet.AddToSet(serverCmd.Flags())
	virtual.ConfigSet.AddToSet(serverCmd.Flags())
	assets.ConfigSet.AddToSet(serverCmd.Flags())
	secrets.ConfigSet.AddToSet(serverCmd.Flags())
}

// ServerWorkload starts and manages the server lifecycle.
func ServerWorkload(cmd *cobra.Command, args []string) error {
	// Setup
	cmpts, err := components.BuildServer(cmd.Context())
	if err != nil {
		return fmt.Errorf("couldn't setup the server: %w", err)
	}
	// Start initial components
	startCtx, spanStart, _ := telemetry.SpanLogger(cmd.Context(), "server.start")
	err = cmpts.Components.AfterInitialize(startCtx)
	if err != nil {
		spanStart.RecordError(err)
		spanStart.End()
		log.Fatal("errors while performing initialization calls", "error", err)
	}

	initialization.CheckServerSetup(startCtx, cmpts.Users)
	spanStart.End()
	server := cmpts.Server

	// Execute
	listenErr := make(chan error, 1)
	go func() { listenErr <- server.Listen() }()

	// Await the termination signal, or the server failing to serve. Both shut down the same way, the error
	// is logged by the caller
	var lerr error
	select {
	case <-cmd.Context().Done():
	case lerr = <-listenErr:
	}

	// make a ctx specially for shutdown
	shutCtx, cancel := context.WithTimeout(context.Background(), time.Minute*1)
	defer cancel()

	// Shutdown
	berr := cmpts.Components.BeforeShutdown(shutCtx)
	if berr != nil {
		log.Error("errors while performing pre shutdown calls", "error", berr)
	}

	server.Shutdown(shutCtx)

	aerr := cmpts.Components.AfterShutDown(shutCtx)
	if aerr != nil {
		log.Error("errors while performing post shutdown calls", "error", aerr)
	}
	serr := cmpts.Components.ShutdownCleanup(shutCtx)
	if serr != nil {
		log.Error("errors while performing shutdown cleanup calls", "error", serr)
	}

	return errors.Join(lerr, berr, aerr, serr)
}
