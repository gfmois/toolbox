package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"toolbox-cli/internal/config"
)

func TestRemovePluginRemovesNonEmptyDirWithoutDB(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("USERPROFILE", tmpHome)
	t.Setenv("HOMEDRIVE", "")
	t.Setenv("HOMEPATH", "")

	pluginID := "demo-plugin"
	pluginDir := filepath.Join(config.PluginsDir(), pluginID)
	if err := os.MkdirAll(filepath.Join(pluginDir, "bin"), 0o755); err != nil {
		t.Fatalf("failed to create plugin dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "manifest.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("failed to write manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "bin", "tool.exe"), []byte("x"), 0o644); err != nil {
		t.Fatalf("failed to write nested file: %v", err)
	}

	a := NewApp(nil)
	if err := a.RemovePlugin(context.Background(), pluginID); err != nil {
		t.Fatalf("RemovePlugin() error = %v", err)
	}

	if _, err := os.Stat(pluginDir); !os.IsNotExist(err) {
		t.Fatalf("plugin dir should be removed, stat err = %v", err)
	}
}

func TestRemovePluginRejectsInvalidID(t *testing.T) {
	a := NewApp(nil)
	err := a.RemovePlugin(context.Background(), "../escape")
	if err == nil {
		t.Fatalf("expected invalid plugin id error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid plugin id") {
		t.Fatalf("expected invalid plugin id error, got: %v", err)
	}
}
