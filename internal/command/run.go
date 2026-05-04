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
		return failf("could not read toolbox version: %v", err)
	}

	ctx := context.Background()
	db := openDB()
	if db != nil {
		defer func() { _ = db.Close() }()
	}

	application := app.NewApp(db)
	if err := applyStoredUIPalette(ctx, application); err != nil {
		return fail(err)
	}

	pluginsInstalled, err := listInstalledPlugins(ctx, application)

	// parse and apply verbosity flags (--quiet, --verbose)
	args, v := parseVerbosityFlags(args)
	ui.SetVerbosity(v)

	if len(args) > 0 {
		switch args[0] {
		case "--version":
			ui.PrintMessage("%s", version)
			return exitOK
		case "--help":
			cli.PrintHelp(version, pluginsInstalled)
			return exitOK
		}
	}

	if len(args) == 0 {
		if err != nil {
			return fail(err)
		}
		cli.PrintHelp(version, pluginsInstalled)
		return exitOK
	}

	switch strings.ToLower(args[0]) {
	case cli.CommandHelp:
		cli.PrintHelp(version, pluginsInstalled)
		return exitOK
	case cli.CommandDB:
		return runDB(ctx, version, application, args[1:])
	case cli.CommandUI:
		return runUI(ctx, version, application, args[1:])
	case cli.CommandPlugins:
		return runPlugins(ctx, application, args[1:])
	case cli.CommandSelf:
		return runSelf(version, args[1:])
	default:
		return runPluginExec(ctx, application, args)
	}
}

// parseVerbosityFlags removes global verbosity flags from the args slice
// and returns the remaining args and the selected verbosity level.
func parseVerbosityFlags(args []string) ([]string, ui.Verbosity) {
	v := ui.VerbosityNormal
	remaining := make([]string, 0, len(args))
	for _, a := range args {
		switch a {
		case "--quiet":
			v = ui.VerbosityQuiet
		case "--verbose":
			v = ui.VerbosityVerbose
		default:
			remaining = append(remaining, a)
		}
	}
	return remaining, v
}

func listInstalledPlugins(ctx context.Context, application *app.App) ([]plugin.Plugin, error) {
	if application.DB == nil {
		return nil, nil
	}

	return sqlite.ListPlugins(ctx, application.DB.SQL)
}

func applyStoredUIPalette(ctx context.Context, application *app.App) error {
	if application.DB == nil {
		return nil
	}

	palette, found, err := sqlite.GetSetting(ctx, application.DB.SQL, sqlite.SettingKeyUIPalette)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	if err := ui.SetPalette(palette); err != nil {
		ui.PrintWarning("invalid saved UI palette %q; using default", palette)
	}

	return nil
}
