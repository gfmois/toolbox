package core

import (
	"context"
	"fmt"
)

func (app *App) ExecPlugin(ctx context.Context, command string, args []string) (int, error) {
	_ = ctx
	_ = args
	return 1, fmt.Errorf("plugin execution not implemented: %s", command)
}
