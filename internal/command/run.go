package command

import (
	"context"
	"strings"
	"toolbox-cli/internal/app"
	"toolbox-cli/internal/cli"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/storage/sqlite"
	"toolbox-cli/internal/ui"
)

func Run(args []string) int {
	version, err := config.Version()
	if err != nil {
		ui.PrintError("could not read toolbox version: %v", err)
		return 1
	}

	ctx := context.Background()
	db := openDB()
	if db != nil {
		defer func() { _ = db.Close() }()
	}

	application := app.NewApp(db)
	pluginsInstalled, err := listInstalledPlugins(ctx, application)

	if len(args) > 0 {
		switch args[0] {
		case "--version":
			ui.PrintMessage("%s", version)
			return 0
		case "--help":
			cli.PrintHelp(version, pluginsInstalled)
			return 0
		}
	}

	if len(args) == 0 {
		if err != nil {
			ui.PrintError("%v", err)
			return 1
		}
		cli.PrintHelp(version, pluginsInstalled)
		return 0
	}

	switch strings.ToLower(args[0]) {
	case cli.CommandHelp:
		cli.PrintHelp(version, pluginsInstalled)
		return 0
	case cli.CommandDB:
		return runDB(ctx, version, application, args[1:])
	case cli.CommandPlugins:
		return runPlugins(ctx, application, args[1:])
	default:
		return runPluginExec(ctx, application, args)
	}
}

func listInstalledPlugins(ctx context.Context, application *app.App) ([]plugin.Plugin, error) {
	if application.DB == nil {
		return nil, nil
	}

	return sqlite.ListPlugins(ctx, application.DB.SQL)
}
