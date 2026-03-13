package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"toolbox-cli/internal/app"
	"toolbox-cli/internal/cli"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/storage/sqlite"
	"toolbox-cli/internal/ui"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	version, err := getToolboxVersion()
	if err != nil {
		return 1
	}

	ctx := context.Background()
	db := openDB()
	if db != nil {
		defer func() { _ = db.Close() }()
	}

	application := app.NewApp(db)
	pluginsInstalled, err := sqlite.ListPlugins(ctx, application.DB.SQL)

	if len(args) == 0 {
		if err != nil {
			ui.PrintError("%v", err)
			return 1
		}
		cli.PrintHelp(version, pluginsInstalled)
		return 0
	}

	command := strings.ToLower(args[0])

	switch command {
	case cli.CommandHelp:
		cli.PrintHelp(version, pluginsInstalled)
		return 0

	case cli.CommandDB:
		return handleDbCommand(ctx, version, application, args[1:])

	case cli.CommandPlugins:
		return handlePluginsCommand(ctx, application, args[1:])

	default:
		return runPlugin(ctx, application, args)
	}
}

func openDB() *sqlite.DB {
	path := config.DBPath()
	if err := ensureDBFile(path); err != nil {
		ui.PrintWarning("sqlite disabled: %v", err)
		return nil
	}

	db, err := sqlite.Open(path)
	if err != nil {
		ui.PrintWarning("sqlite disabled: %v", err)
		return nil
	}

	return db
}

func ensureDBFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}

	return file.Close()
}

func runDiscover(ctx context.Context, application *app.App) int {
	plugins, err := application.DiscoverPlugins(ctx)
	if err != nil {
		ui.PrintError("%v", err)
		return 1
	}

	names := make([]string, 0, len(plugins))
	for _, p := range plugins {
		names = append(names, p.Name)
	}

	ui.PrintNames("Discovered Plugins", names)
	return 0
}

func handlePluginsCommand(ctx context.Context, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintPluginsHelp()
		return 0
	}

	switch strings.ToLower(args[0]) {
	case cli.CommandHelp:
		cli.PrintPluginsHelp()
		return 0

	case cli.CommandPluginsDiscover:
		return runDiscover(ctx, application)

	case cli.CommandPluginsList:
		plugins, err := application.ListPlugins(ctx)
		if err != nil {
			ui.PrintError("%v", err)
			return 1
		}

		names := make([]string, 0, len(plugins))
		for _, p := range plugins {
			names = append(names, p.Name)
		}

		ui.PrintNames("Stored Plugins", names)
		return 0

	case cli.CommandPluginsAdd:
		pluginAddArgs := args[1:]
		if len(pluginAddArgs) == 0 {
			cli.PrintPluginsAddHelp()
			return 0
		}

		installed, err := application.AddPlugin(ctx, pluginAddArgs[0], false)
		if err != nil {
			ui.PrintError("%v", err)
			return 1
		}

		ui.PrintNames("Installed Plugin", []string{installed.Name})
		return 0

	case cli.CommandPluginsInit:
		pluginInitArgs := args[1:]
		if len(pluginInitArgs) == 0 {
			cli.PrintPluginsInitHelp()
			return 0
		}
		if len(pluginInitArgs) > 1 {
			cli.PrintPluginsInitHelp()
			return 1
		}

		newPluginPath := pluginInitArgs[0]

		if err := application.InitPlugin(newPluginPath); err != nil {
			ui.PrintError("%v", err)
			return 1
		}

		ui.PrintMessage("Plugin scaffold created at %s", newPluginPath)
		return 0

	case cli.CommandPluginsRemove:
		return runPluginsRemove(ctx, application, args[1:])

	default:
		cli.PrintPluginsHelp()
		return 1
	}
}

func runPluginsRemove(ctx context.Context, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintPluginsRemoveHelp()
		return 0
	}
	if len(args) > 1 {
		cli.PrintPluginsRemoveHelp()
		return 1
	}

	pluginID := args[0]
	if err := application.RemovePlugin(ctx, pluginID); err != nil {
		ui.PrintError("%v", err)
		return 1
	}

	ui.PrintMessage("Plugin removed: %s", pluginID)
	return 0
}

func runPlugin(ctx context.Context, application *app.App, args []string) int {
	code, err := application.ExecPlugin(ctx, args)
	if err != nil {
		ui.PrintError("%v", err)
		return 1
	}

	return code
}

func getToolboxVersion() (string, error) {
	path, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("could not get working directory: %v", err)
	}

	rawFile, err := os.ReadFile(filepath.Join(path, "VERSION"))
	if err != nil {
		return "", fmt.Errorf("could not read toolbox version: %v", err)
	}

	return string(rawFile), nil
}

func handleDbCommand(ctx context.Context, version string, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintDBHelp(version)
		return 0
	}

	if args[0] == cli.CommandHelp {
	}

	switch args[0] {
	case cli.CommandHelp:
		cli.PrintDBHelp(version)
		return 0
	case cli.CommandDBMigrate:
		if err := application.DB.Migrate(ctx); err != nil {
			ui.PrintError("%v", err)
			return 1
		}

		ui.PrintMessage("Database migrated!")
	default:
		cli.PrintDBHelp(version)
		return 1
	}

	return 0
}
