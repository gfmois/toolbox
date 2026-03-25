package command

import (
	"context"
	"toolbox-cli/internal/app"
	"toolbox-cli/internal/cli"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/ui"
)

func runDB(ctx context.Context, version string, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintDBHelp(version)
		return 0
	}

	switch args[0] {
	case cli.CommandHelp:
		cli.PrintDBHelp(version)
		return 0
	case cli.CommandDBMigrate:
		if application.DB == nil {
			ui.PrintError("sqlite is disabled")
			return 1
		}

		if err := application.DB.Migrate(ctx); err != nil {
			ui.PrintError("%v", err)
			return 1
		}

		ui.PrintMessage("Database migrated!")
		return 0
	case cli.CommandDbREPL:
		status, err := runSQLiteTerminal(ctx, application, config.DBPath())
		if err != nil {
			ui.PrintError("%v", err)
			return 1
		}

		return status
	default:
		cli.PrintDBHelp(version)
		return 1
	}
}
