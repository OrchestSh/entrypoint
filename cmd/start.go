package cmd

import (
	"log/slog"
	"os"

	"entrypoint/pkg/logger"
	"entrypoint/utils"

	"github.com/spf13/cobra"
)

// startCmd represents the start command
var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Starts supervisor",
	Long: `Will start supervisor in consequence all the configured processes that are marked for autostart.

If the env var AUTOSTART is set to false no process should be started, only supervisor itself (and the entrypoint of course)`,
	Run: func(cmd *cobra.Command, args []string) {
		slog.Info("Setting up Odoo")
		if err := utils.Odoo(); err != nil {
			logger.Fatal("Error setting up Odoo", "error", err)
		}
		err := utils.RunAndLogCmdAs("supervisord -c /etc/supervisor/supervisord.conf", "", nil)
		if err != nil {
			slog.Error("Error starting supervisor", "error", err)
			os.Exit(1)
		}
		os.Exit(0)
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
