package cmd

import (
	"fmt"
	"os"

	"entrypoint/pkg/logger"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "entrypoint",
	Short: "Entry point for container with Odoo",
	Long: `This command was designed to be used in the containers running Odoo, if the start subcommand is used
will do the best to update the odoo configuration file with the env vars`,
	PersistentPreRun: setup,
}

func setup(_ *cobra.Command, _ []string) {
	logger.Setup(os.Getenv("DEBUG_ENTRYPOINT") != "")
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize()
}
