package config

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	toolboxDirName = "toolbox"
	pluginsDirName = "plugins"
)

// version is injected at build time via -ldflags.
var version = "dev"

func ToolboxDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", toolboxDirName)
}

func PluginsDir() string {
	return filepath.Join(ToolboxDir(), pluginsDirName)
}

func DBPath() string {
	return filepath.Join(ToolboxDir(), "toolbox.db")
}

func Version() (string, error) {
	if strings.TrimSpace(version) != "" && version != "dev" {
		return strings.TrimSpace(version), nil
	}

	path, err := os.Getwd()
	if err != nil {
		return strings.TrimSpace(version), nil
	}

	rawFile, err := os.ReadFile(filepath.Join(path, "VERSION"))
	if err != nil {
		return strings.TrimSpace(version), nil
	}

	fileVersion := strings.TrimSpace(string(rawFile))
	if fileVersion == "" {
		return strings.TrimSpace(version), nil
	}

	return fileVersion, nil
}
