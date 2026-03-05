package config

import (
	"os"
	"path/filepath"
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
