package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/core"
	"toolbox-cli/internal/storage/sqlite"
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
	db, err := sqlite.Open(config.DBPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: sqlite disabled: %s\n", err)
		return nil
	}

	return db
}

func runDiscover(ctx context.Context, app *core.App) int {
	plugins, err := app.DiscoverPlugins(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	for _, p := range plugins {
		fmt.Println(p.Name)
	}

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
			fmt.Fprintln(os.Stderr, "sqlite is disabled")
			return 1
		}

		plugins, err := sqlite.ListPlugins(ctx, app.DB.SQL)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}

		for _, p := range plugins {
			fmt.Println(p.Name)
		}
		return 0

	default:
		core.PrintPluginsHelp()
		return 1
	}
}

func runPlugin(ctx context.Context, app *core.App, command string, args []string) int {
	code, err := app.ExecPlugin(ctx, command, args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return code
}
