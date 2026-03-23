package command

import (
	"context"
	"toolbox-cli/internal/app"
	"toolbox-cli/internal/ui"
)

func runPluginExec(ctx context.Context, application *app.App, args []string) int {
	code, err := application.ExecPlugin(ctx, args)
	if err != nil {
		ui.PrintError("%v", err)
		return 1
	}

	return code
}
