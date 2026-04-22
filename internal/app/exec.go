package app

import (
	"context"
	"fmt"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/fsplugins"
	"toolbox-cli/internal/plugin"
	pluginruntime "toolbox-cli/internal/runtime"
)

func (a *App) ExecPlugin(ctx context.Context, argv []string) (int, error) {
	if len(argv) == 0 {
		return 1, fmt.Errorf("missing plugin command; run 'toolbox help' or 'toolbox plugin help' for usage")
	}

	plugins, err := fsplugins.Discover(config.PluginsDir(), 0)
	if err != nil {
		return 1, err
	}

	namespace, id, pluginArgs := resolvePluginTarget(argv, plugins)
	if id == "" && namespace != "" {
		if err := a.printNamespaceHelp(namespace, plugins); err != nil {
			return 1, err
		}

		return 0, nil
	}

	for _, p := range plugins {
		if p.Namespace == namespace && p.ID == id {
			return pluginruntime.Execute(ctx, p.Path, p.Manifest, pluginArgs)
		}
	}

	if namespace != "" {
		return 1, fmt.Errorf("plugin not found: %s %s; run 'toolbox %s' to list namespace plugins or 'toolbox plugin discover' to refresh metadata", namespace, id, namespace)
	}

	return 1, fmt.Errorf("plugin not found: %s; run 'toolbox plugin discover', then 'toolbox plugin list'", id)
}

func resolvePluginTarget(argv []string, plugins []plugin.Plugin) (namespace string, id string, args []string) {
	if len(argv) == 1 {
		token := argv[0]
		if namespaceExists(token, plugins) {
			return token, "", nil
		}
		return "", token, nil
	}

	return argv[0], argv[1], argv[2:]
}

func namespaceExists(namespace string, plugins []plugin.Plugin) bool {
	for _, p := range plugins {
		if p.Namespace == namespace {
			return true
		}
	}

	return false
}
