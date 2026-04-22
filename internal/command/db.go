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
		return exitOK
	}

	switch args[0] {
	case cli.CommandHelp:
		cli.PrintDBHelp(version)
		return exitOK
	case cli.CommandDBMigrate:
		if application.DB == nil {
			return failf("sqlite is disabled")
		}

		if err := application.DB.Migrate(ctx); err != nil {
			return fail(err)
		}

		ui.PrintMessage("Database migrated!")
		return exitOK
	case cli.CommandDbREPL:
		status, err := runSQLiteTerminal(ctx, application, config.DBPath())
		if err != nil {
			return fail(err)
		}

		return status
	default:
		cli.PrintDBHelp(version)
		return exitError
	}
}
