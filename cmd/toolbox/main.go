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
	ctx := context.Background()
	if len(args) == 0 {
		core.PrintHelp()
		return 1
	}

	db, err := sqlite.Open(config.DBPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: sqlite disabled: %s\n", err)
		db = nil
	}
	if db != nil {
		defer func() { _ = db.Close() }()
	}

	app := core.NewApp(db)
	command := strings.ToLower(args[0])

	switch command {
	case core.CommandHelp:
		core.PrintHelp()
		return 0

	case core.CommandDiscover:
		plugins, err := app.DiscoverPlugins(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		for _, p := range plugins {
			fmt.Println(p.Name)
		}
		return 0

	case core.CommandPlugins:
		if len(args) < 2 {
			core.PrintPluginsHelp()
			return 1
		}

		subcommand := strings.ToLower(args[1])
		if subcommand == "" {
			core.PrintPluginsHelp()
		}

		switch subcommand {
		case core.CommandPluginsList:
			plugins, err := sqlite.ListPlugins(ctx, app.DB.SQL)
			if err != nil {
				return 0
			}

			for _, p := range plugins {
				fmt.Println(p.Name)
			}
			return 0
		}

		return 0

	default:
		code, err := app.ExecPlugin(ctx, command, args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return code
	}
}
