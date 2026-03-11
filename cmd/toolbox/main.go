package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/core"
	"toolbox-cli/internal/storage/sqlite"
	"toolbox-cli/internal/ui"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		core.PrintHelp()
		return 1
	}

	ctx := context.Background()
	db := openDB()
	if db != nil {
		defer func() { _ = db.Close() }()
	}

	app := core.NewApp(db)
	command := strings.ToLower(args[0])

	switch command {
	case core.CommandHelp:
		core.PrintHelp()
		return 0

	case core.CommandPlugins:
		return handlePluginsCommand(ctx, app, args[1:])

	default:
		return runPlugin(ctx, app, command, args[1:])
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

	file, err := os.OpenFile(path, os.O_CREATE, 0o644)
	if err != nil {
		return err
	}

	return file.Close()
}

func runDiscover(ctx context.Context, app *core.App) int {
	plugins, err := app.DiscoverPlugins(ctx)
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

func handlePluginsCommand(ctx context.Context, app *core.App, args []string) int {
	if len(args) == 0 {
		core.PrintPluginsHelp()
		return 1
	}

	switch strings.ToLower(args[0]) {
	case core.CommandHelp:
		core.PrintPluginsHelp()
		return 0

	case core.CommandPluginsDiscover:
		return runDiscover(ctx, app)

	case core.CommandPluginsList:
		if app.DB == nil {
			ui.PrintError("sqlite is disabled")
			return 1
		}

		plugins, err := sqlite.ListPlugins(ctx, app.DB.SQL)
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

	default:
		core.PrintPluginsHelp()
		return 1
	}
}

func runPlugin(ctx context.Context, app *core.App, command string, args []string) int {
	code, err := app.ExecPlugin(ctx, command, args)
	if err != nil {
		ui.PrintError("%v", err)
		return 1
	}

	return code
}
