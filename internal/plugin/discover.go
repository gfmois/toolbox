package plugin

import (
	"fmt"
	"os"
)

type DiscoverOptions struct {
	RootDir string
	NowUnix int64
}

func DiscoverPluginsFromFs(opts DiscoverOptions) ([]Plugin, error) {
	if err := ensurePluginsDir(opts.RootDir); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(opts.RootDir)
	if err != nil {
		return nil, err
	}

	plugins := make([]Plugin, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pluginDir := opts.RootDir + string(os.PathSeparator) + entry.Name()
		manifest, err := LoadManifest(pluginDir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("load plugin manifest from %q: %w", pluginDir, err)
		}

		if err := ValidateManifest(pluginDir, manifest); err != nil {
			return nil, fmt.Errorf("validate plugin manifest from %q: %w", pluginDir, err)
		}

		p, err := NewPluginFromFS(pluginDir, manifest, opts.NowUnix)
		if err != nil {
			return nil, fmt.Errorf("build plugin from %q: %w", pluginDir, err)
		}

		plugins = append(plugins, p)
	}

	return plugins, nil
}

func ensurePluginsDir(path string) error {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(path, 0o755)
		}
		return err
	}

	return nil
}
