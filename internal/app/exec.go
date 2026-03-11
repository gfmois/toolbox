package app

import (
	"context"
	"fmt"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/plugin"
)

func (a *App) ExecPlugin(ctx context.Context, argv []string) (int, error) {
	if len(argv) == 0 {
		return 1, fmt.Errorf("missing plugin command")
	}

	plugins, err := plugin.DiscoverPluginsFromFs(plugin.DiscoverOptions{
		RootDir: config.PluginsDir(),
		NowUnix: 0,
	})
	if err != nil {
		return 1, err
	}

	namespace, id, pluginArgs := resolvePluginTarget(argv)

	if id == "" && namespace != "" {
		return 1, a.printNamespaceHelp(namespace, plugins)
	}

	for _, p := range plugins {
		if p.Namespace == namespace && p.ID == id {
			return plugin.Execute(ctx, p.Path, p.Manifest, pluginArgs)
		}
	}

	if namespace != "" {
		return 1, fmt.Errorf("plugin not found: %s %s", namespace, id)
	}

	return 1, fmt.Errorf("plugin not found: %s", id)
}

func resolvePluginTarget(argv []string) (namespace string, id string, args []string) {
	if len(argv) == 1 {
		return "", argv[0], nil
	}

	return argv[0], argv[1], argv[2:]
}
