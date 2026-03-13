package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"toolbox-cli/internal/scaffold"
)

func (a *App) InitPlugin(dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return fmt.Errorf("target directory is required")
	}

	info, err := os.Stat(dir)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("target path is not a directory: %s", dir)
		}
	} else {
		if !os.IsNotExist(err) {
			return fmt.Errorf("error checking plugin dir: %w", err)
		}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create plugin dir %s failed: %w", dir, err)
		}
	}

	if err := createManifestFile(dir); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		return fmt.Errorf("error creating bin folder: %w", err)
	}

	return nil
}

func createManifestFile(dirPath string) error {
	fileName := "manifest.json"
	manifestPath := filepath.Join(dirPath, fileName)

	_, err := os.Stat(manifestPath)
	if err == nil {
		return fmt.Errorf("%s already exists", fileName)
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("error checking %s: %w", fileName, err)
	}

	err = os.WriteFile(manifestPath, scaffold.PluginTemplate, 0o644)
	if err != nil {
		return fmt.Errorf("error writing %s: %w", fileName, err)
	}
	return nil
}
