package command

import (
	"context"
	"toolbox-cli/internal/app"
)

func runPluginExec(ctx context.Context, application *app.App, args []string) int {
	code, err := application.ExecPlugin(ctx, args)
	if err != nil {
		return fail(err)
	}

	return code
}
