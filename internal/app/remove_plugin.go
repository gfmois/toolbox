package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/storage/sqlite"
)

func (a *App) RemovePlugin(ctx context.Context, pluginId string) error {
	pluginID := strings.TrimSpace(pluginId)
	if pluginID == "" {
		return fmt.Errorf("plugin id is required")
	}

	if pluginID == "." || pluginID == ".." || strings.ContainsAny(pluginID, `/\`) {
		return fmt.Errorf("invalid plugin id: %s", pluginID)
	}

	pluginsRoot := filepath.Clean(config.PluginsDir())
	pluginDir := filepath.Join(pluginsRoot, pluginID)
	cleanPluginDir := filepath.Clean(pluginDir)

	rel, err := filepath.Rel(pluginsRoot, cleanPluginDir)
	if err != nil {
		return fmt.Errorf("resolve plugin path: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("invalid plugin id: %s", pluginID)
	}

	info, err := os.Stat(pluginDir)
	if err != nil {
		return fmt.Errorf("plugin '%s' not found: %w", pluginID, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("plugin '%s' is not a directory", pluginID)
	}

	if err := os.RemoveAll(cleanPluginDir); err != nil {
		return fmt.Errorf("remove plugin '%s': %w", pluginID, err)
	}

	if a.DB != nil {
		if err := sqlite.RemovePlugin(ctx, a.DB.SQL, pluginID); err != nil {
			return fmt.Errorf("remove plugin '%s': %w", pluginID, err)
		}
	}

	return nil
}
