package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/storage/sqlite"
)

func (a *App) AddPlugin(ctx context.Context, sourceDir string, force bool) (plugin.Plugin, error) {
	info, err := os.Stat(sourceDir)
	if err != nil {
		return plugin.Plugin{}, fmt.Errorf("stat source plugin dir: %w", err)
	}

	if !info.IsDir() {
		return plugin.Plugin{}, fmt.Errorf("source path is not a directory: %s", sourceDir)
	}

	manifest, err := plugin.LoadManifest(sourceDir)
	if err != nil {
		return plugin.Plugin{}, err
	}

	if err := plugin.ValidateManifest(sourceDir, manifest); err != nil {
		return plugin.Plugin{}, err
	}

	destDir := filepath.Join(config.PluginsDir(), manifest.ID)
	if err := os.MkdirAll(config.PluginsDir(), 0o755); err != nil {
		return plugin.Plugin{}, fmt.Errorf("create plugins root dir: %w", err)
	}

	cleanSource := filepath.Clean(sourceDir)
	cleanDest := filepath.Clean(destDir)

	if cleanSource == cleanDest {
		return plugin.Plugin{}, fmt.Errorf("source and destination are the same directory")
	}

	if _, err := os.Stat(destDir); err == nil {
		if !force {
			return plugin.Plugin{}, fmt.Errorf("plugin %q is already installed at %s", manifest.ID, destDir)
		}
		if err := os.RemoveAll(destDir); err != nil {
			return plugin.Plugin{}, fmt.Errorf("remove existing plugin dir: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return plugin.Plugin{}, fmt.Errorf("stat destination dir: %w", err)
	}

	if err := plugin.CopyDir(sourceDir, destDir); err != nil {
		return plugin.Plugin{}, fmt.Errorf("copy plugin files: %w", err)
	}

	installedManifest, err := plugin.LoadManifest(destDir)
	if err != nil {
		return plugin.Plugin{}, fmt.Errorf("reload installed manifest: %w", err)
	}

	p, err := plugin.NewPluginFromFS(destDir, installedManifest, plugin.NowUnix())
	if err != nil {
		return plugin.Plugin{}, fmt.Errorf("build installed plugin: %w", err)
	}

	if a.DB != nil {
		if err := sqlite.UpsertPlugin(ctx, a.DB.SQL, p); err != nil {
			return plugin.Plugin{}, fmt.Errorf("store installed plugin in sqlite: %w", err)
		}
	}

	return p, nil
}
