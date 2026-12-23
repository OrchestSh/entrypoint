package cmd

import (
	"log/slog"
	"os"

	"entrypoint/pkg/cou"
	"entrypoint/pkg/logger"
	"entrypoint/utils"

	"github.com/spf13/cobra"
)

// couCmd represents the cou command
var couCmd = &cobra.Command{
	Use:   "cou",
	Short: "Update the given database using click-odoo-update",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		slog.Info("Setting up Odoo")
		if err := utils.Odoo(); err != nil {
			slog.Error("Error setting up Odoo", "error", err)
			os.Exit(1)
		}

		vr, err := utils.GetValueReader()
		if err != nil {
			logger.Fatal("Could not get the value reader", "error", err)
		}

		filename := utils.GetConfigFile(vr)
		db_name, err := cmd.Flags().GetString("db_name")
		if err != nil {
			slog.Error("Error getting the database name", "error", err)
			os.Exit(1)
		}

		err = cou.RunCou(filename, db_name, false)
		if err != nil {
			slog.Error("Error running click-odoo-update", "error", err)
			os.Exit(1)
		}
		os.Exit(0)
	},
}

func init() {
	rootCmd.AddCommand(couCmd)
	couCmd.PersistentFlags().String("db_name", "", "Database name to be used in the update")
	_ = couCmd.MarkFlagRequired("db_name")
}
