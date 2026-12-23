package cou

import (
	"log/slog"
	"os"

	"entrypoint/utils"
)

// RunCou will execute click-odoo-update to update the database, if you want to save the logs pass stream=false else the
// logs will be streamed to the stdout
func RunCou(configFile, db_name string, stream bool) error {
	cmd := "click-odoo-update -c " + configFile
	if db_name != "" {
		cmd += " -d " + db_name
	}
	if !stream {
		cmd += " --logfile /tmp/deployvlogs/cou_update.log"
	}
	pythonPath := "PYTHONPATH=/home/odoo/instance/odoo:" + os.Getenv("PYTHONPATH")
	slog.Debug("Running command", "command", cmd)
	err := utils.RunAndLogCmdAs(cmd, "odoo", []string{pythonPath})
	return err
}
