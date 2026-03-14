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
	path, err := os.Getwd()
	if err != nil {
		return "", err
	}

	rawFile, err := os.ReadFile(filepath.Join(path, "VERSION"))
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(rawFile)), nil
}
