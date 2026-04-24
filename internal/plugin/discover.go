package plugin

import (
	"fmt"
	"os"
	"path/filepath"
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
	seen := make(map[string]string)

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		entryPath := filepath.Join(opts.RootDir, entry.Name())

		// If the entry itself looks like a plugin (has manifest.json), treat it as a root plugin
		manifestPath := filepath.Join(entryPath, ManifestFileName)
		if info, err := os.Stat(manifestPath); err == nil && !info.IsDir() {
			manifest, err := LoadManifest(entryPath)
			if err != nil {
				return nil, fmt.Errorf("load plugin manifest from %q: %w", entryPath, err)
			}

			if err := ValidateManifest(entryPath, manifest); err != nil {
				return nil, fmt.Errorf("validate plugin manifest from %q: %w", entryPath, err)
			}

			p, err := NewPluginFromFS(entryPath, manifest, opts.NowUnix)
			if err != nil {
				return nil, fmt.Errorf("build plugin from %q: %w", entryPath, err)
			}

			key := commandKey(p.Namespace, p.ID)
			if prev, exists := seen[key]; exists {
				return nil, fmt.Errorf("duplicate plugin command %q in %q and %q", p.FullCommand(), prev, entryPath)
			}
			seen[key] = entryPath

			plugins = append(plugins, p)
			continue
		}

		// Otherwise, treat this entry as a namespace directory and scan its children
		nsEntries, err := os.ReadDir(entryPath)
		if err != nil {
			return nil, err
		}

		for _, nsEntry := range nsEntries {
			if !nsEntry.IsDir() {
				continue
			}

			pluginDir := filepath.Join(entryPath, nsEntry.Name())
			manifest, err := LoadManifest(pluginDir)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return nil, fmt.Errorf("load plugin manifest from %q: %w", pluginDir, err)
			}

			// If the manifest doesn't have a namespace, inherit from the parent directory
			if manifest.Namespace == "" {
				manifest.Namespace = entry.Name()
			}

			if err := ValidateManifest(pluginDir, manifest); err != nil {
				return nil, fmt.Errorf("validate plugin manifest from %q: %w", pluginDir, err)
			}

			p, err := NewPluginFromFS(pluginDir, manifest, opts.NowUnix)
			if err != nil {
				return nil, fmt.Errorf("build plugin from %q: %w", pluginDir, err)
			}

			key := commandKey(p.Namespace, p.ID)
			if prev, exists := seen[key]; exists {
				return nil, fmt.Errorf("duplicate plugin command %q in %q and %q", p.FullCommand(), prev, pluginDir)
			}
			seen[key] = pluginDir

			plugins = append(plugins, p)
		}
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

func commandKey(namespace, id string) string {
	if namespace == "" {
		return id
	}
	return namespace + "/" + id
}
