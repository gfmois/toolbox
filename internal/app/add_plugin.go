package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/storage/sqlite"
)

var ErrPluginAlreadyInstalled = errors.New("plugin already installed")

func (a *App) AddPlugin(ctx context.Context, sourceDir string, force bool) (plugin.Plugin, error) {
	pluginDir, cleanup, err := resolvePluginInstallSource(sourceDir)
	if err != nil {
		return plugin.Plugin{}, err
	}
	defer cleanup()

	manifest, err := plugin.LoadManifest(pluginDir)
	if err != nil {
		return plugin.Plugin{}, err
	}

	if err := plugin.ValidateManifest(pluginDir, manifest); err != nil {
		return plugin.Plugin{}, err
	}

	destDir := filepath.Join(config.PluginsDir(), manifest.ID)
	if err := os.MkdirAll(config.PluginsDir(), 0o755); err != nil {
		return plugin.Plugin{}, fmt.Errorf("create plugins root dir: %w", err)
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

	if err := plugin.CopyDir(pluginDir, destDir); err != nil {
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

func resolvePluginInstallSource(sourcePath string) (string, func(), error) {
	info, err := os.Stat(sourcePath)
	if err == nil {
		if info.IsDir() {
			return sourcePath, func() {}, nil
		}

		return resolvePluginArchive(sourcePath)
	}
	if !os.IsNotExist(err) {
		return "", func() {}, fmt.Errorf("stat source plugin path: %w", err)
	}

	return "", func() {}, fmt.Errorf("stat source plugin path: %w", err)
}

func resolvePluginArchive(sourcePath string) (string, func(), error) {
	lower := strings.ToLower(sourcePath)
	if !strings.HasSuffix(lower, ".zip") && !strings.HasSuffix(lower, ".tar.gz") && !strings.HasSuffix(lower, ".tgz") {
		return "", func() {}, fmt.Errorf("unsupported plugin source: %s", sourcePath)
	}

	tmpDir, err := os.MkdirTemp("", "toolbox-plugin-*")
	if err != nil {
		return "", func() {}, fmt.Errorf("create temp plugin dir: %w", err)
	}

	cleanup := func() {
		_ = os.RemoveAll(tmpDir)
	}

	if err := plugin.ExtractArchive(sourcePath, tmpDir); err != nil {
		cleanup()
		return "", func() {}, fmt.Errorf("extract plugin archive: %w", err)
	}

	pluginDir, err := plugin.ResolvePluginDir(tmpDir)
	if err != nil {
		cleanup()
		return "", func() {}, err
	}

	return pluginDir, cleanup, nil
}
