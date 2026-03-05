package core

import (
	"os"
	"strings"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/plugins"
	"toolbox-cli/internal/storage/sqlite"
)

func DiscoverPluginsFromFs() ([]plugins.Row, error) {
	err := ensurePluginsDir()
	if err != nil {
		return nil, err
	}

	var rows []plugins.Row
	dirs, err := os.ReadDir(config.PluginsDir())
	if err != nil {
		return nil, err
	}

	for _, dir := range dirs {
		if !dir.IsDir() {
			continue // Skip files
		}

		if strings.HasPrefix(dir.Name(), PluginPrefix) {
			pluginDirPath := config.PluginsDir() + "/" + dir.Name()
			row, err := plugins.NewRowFromFS(pluginDirPath, sqlite.NowUnix())
			if err != nil {
				return nil, err
			}
			rows = append(rows, row)
		}
	}

	return rows, nil
}

func ensurePluginsDir() error {
	if _, err := os.Stat(config.PluginsDir()); err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(config.PluginsDir(), 0755)
		}

		return err
	}

	return nil
}
