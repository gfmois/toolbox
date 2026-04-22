package fsplugins

import (
	"fmt"
	"os"
	"strings"
	"toolbox-cli/internal/plugin"
)

func Discover(rootDir string, nowUnix int64) ([]plugin.Plugin, error) {
	return plugin.DiscoverPluginsFromFs(plugin.DiscoverOptions{
		RootDir: rootDir,
		NowUnix: nowUnix,
	})
}

func LoadManifest(pluginDir string) (plugin.Manifest, error) {
	return plugin.LoadManifest(pluginDir)
}

func ValidateManifest(pluginDir string, manifest plugin.Manifest) error {
	return plugin.ValidateManifest(pluginDir, manifest)
}

func CopyDir(src string, dst string) error {
	return plugin.CopyDir(src, dst)
}

func NewPluginFromFS(path string, manifest plugin.Manifest, lastSeen int64) (plugin.Plugin, error) {
	return plugin.NewPluginFromFS(path, manifest, lastSeen)
}

func ExtractArchive(archivePath string, destDir string) error {
	return plugin.ExtractArchive(archivePath, destDir)
}

func ResolvePluginDir(root string) (string, error) {
	return plugin.ResolvePluginDir(root)
}

func ResolveInstallSource(sourcePath string) (string, func(), error) {
	info, err := os.Stat(sourcePath)
	if err == nil {
		if info.IsDir() {
			return sourcePath, func() {}, nil
		}

		return resolveArchiveSource(sourcePath)
	}
	if !os.IsNotExist(err) {
		return "", func() {}, fmt.Errorf("stat source plugin path: %w", err)
	}

	return "", func() {}, fmt.Errorf("stat source plugin path: %w", err)
}

func resolveArchiveSource(sourcePath string) (string, func(), error) {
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

	if err := ExtractArchive(sourcePath, tmpDir); err != nil {
		cleanup()
		return "", func() {}, fmt.Errorf("extract plugin archive: %w", err)
	}

	pluginDir, err := ResolvePluginDir(tmpDir)
	if err != nil {
		cleanup()
		return "", func() {}, err
	}

	return pluginDir, cleanup, nil
}
