package cmd

import (
	"log/slog"
	"os"

	"entrypoint/utils"

	"github.com/spf13/cobra"
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run a command as the given user",
	Long: `This is not a replacement for sudo, is just a wrapper to configure odoo and then run a command
as the given user.

The command must be between single quotes:

# /entrypoint run --user odoo '/home/odoo/instance/odoo/odoo-bin -c /home/odoo/.odoorc -u all --stop-after-init'
`,
	Run: func(cmd *cobra.Command, args []string) {
		slog.Info("Setting up Odoo")
		if err := utils.Odoo(); err != nil {
			slog.Error("Error setting up Odoo", "error", err)
			os.Exit(1)
		}
		user, err := cmd.Flags().GetString("user")
		if err != nil {
			slog.Error("Error getting the user name", "error", err)
			os.Exit(1)
		}
		slog.Debug("Running command as user", "user", user)
		if len(args) == 0 {
			slog.Error("Error reading the args, at least one is required")
			os.Exit(1)
		}
		err = utils.RunAndLogCmdAs(args[0], user, nil)
		if err != nil {
			slog.Error("Error executing the command", "error", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
	runCmd.PersistentFlags().String("user", "", "User that will execute the command")
	_ = runCmd.MarkFlagRequired("user")
}
