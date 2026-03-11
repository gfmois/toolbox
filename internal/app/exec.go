package app

import (
	"context"
	"fmt"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/plugin"
)

func (a *App) ExecPlugin(ctx context.Context, command string, args []string) (int, error) {
	plugins, err := plugin.DiscoverPluginsFromFs(plugin.DiscoverOptions{
		RootDir: config.PluginsDir(),
		NowUnix: 0,
	})
	if err != nil {
		return 1, err
	}

	for _, p := range plugins {
		for _, cmd := range p.Manifest.Commands {
			if cmd.Name != command {
				continue
			}

			return plugin.Execute(ctx, p.Path, p.Manifest, args)
		}
	}

	return 1, fmt.Errorf("plugin command not found %s", command)
}
