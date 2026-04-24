package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"os"
	"path/filepath"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/fsplugins"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/storage/sqlite"
)

var ErrPluginAlreadyInstalled = errors.New("plugin already installed")

func (a *App) AddPlugin(ctx context.Context, sourceDir string, force bool) (plugin.Plugin, error) {
	pluginDir, cleanup, err := fsplugins.ResolveInstallSource(sourceDir)
	if err != nil {
		return plugin.Plugin{}, err
	}
	defer cleanup()

	manifest, err := fsplugins.LoadManifest(pluginDir)
	if err != nil {
		return plugin.Plugin{}, err
	}

	if err := fsplugins.ValidateManifest(pluginDir, manifest); err != nil {
		return plugin.Plugin{}, err
	}

	pluginsRoot := config.PluginsDir()
	if err := os.MkdirAll(pluginsRoot, 0o755); err != nil {
		return plugin.Plugin{}, fmt.Errorf("create plugins root dir: %w", err)
	}

	var destDir string
	if strings.TrimSpace(manifest.Namespace) == "" {
		destDir = filepath.Join(pluginsRoot, manifest.ID)
	} else {
		destDir = filepath.Join(pluginsRoot, manifest.Namespace, manifest.ID)
	}

	cleanSource := filepath.Clean(pluginDir)
	cleanDest := filepath.Clean(destDir)

	if cleanSource == cleanDest {
		return plugin.Plugin{}, fmt.Errorf("source and destination are the same directory")
	}

	if _, err := os.Stat(destDir); err == nil {
		if !force {
			return plugin.Plugin{}, fmt.Errorf("%w: plugin %q is already installed at %s", ErrPluginAlreadyInstalled, manifest.ID, destDir)
		}
		if err := os.RemoveAll(destDir); err != nil {
			return plugin.Plugin{}, fmt.Errorf("remove existing plugin dir: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return plugin.Plugin{}, fmt.Errorf("stat destination dir: %w", err)
	}

	if err := fsplugins.CopyDir(pluginDir, destDir); err != nil {
		return plugin.Plugin{}, fmt.Errorf("copy plugin files: %w", err)
	}

	installedManifest, err := fsplugins.LoadManifest(destDir)
	if err != nil {
		return plugin.Plugin{}, fmt.Errorf("reload installed manifest: %w", err)
	}

	p, err := fsplugins.NewPluginFromFS(destDir, installedManifest, plugin.NowUnix())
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
