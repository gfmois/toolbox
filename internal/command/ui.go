package command

import (
	"context"
	"strings"
	"toolbox-cli/internal/app"
	"toolbox-cli/internal/cli"
	"toolbox-cli/internal/storage/sqlite"
	"toolbox-cli/internal/ui"
)

func runUI(ctx context.Context, version string, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintUIHelp(version)
		return exitOK
	}

	switch strings.ToLower(args[0]) {
	case cli.CommandHelp:
		cli.PrintUIHelp(version)
		return exitOK
	case cli.CommandUIPalette, cli.CommandUIPaletteAlias1, cli.CommandUIPaletteAlias2:
		return runUIPalette(ctx, application, args[1:])
	default:
		cli.PrintUIHelp(version)
		return exitError
	}
}

func runUIPalette(ctx context.Context, application *app.App, args []string) int {
	available := ui.PaletteNames()
	if len(args) == 0 {
		ui.PrintMessage("Current UI palette: %s", ui.CurrentPalette())
		cli.PrintUIPaletteHelp(available)
		return exitOK
	}
	if len(args) > 1 {
		cli.PrintUIPaletteHelp(available)
		return exitError
	}

	requested := strings.ToLower(strings.TrimSpace(args[0]))
	if requested == "list" {
		ui.PrintNames("Available UI palettes", available)
		return exitOK
	}

	if err := ui.SetPalette(requested); err != nil {
		return failf("unsupported palette %q (available: %s)", requested, strings.Join(available, ", "))
	}
	if application.DB == nil {
		return failf("sqlite is disabled")
	}
	if err := sqlite.SetSetting(ctx, application.DB.SQL, sqlite.SettingKeyUIPalette, ui.CurrentPalette()); err != nil {
		return fail(err)
	}

	ui.PrintMessage("UI palette set to %s", ui.CurrentPalette())
	return exitOK
}
