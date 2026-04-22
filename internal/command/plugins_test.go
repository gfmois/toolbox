package command

import (
	"testing"
	"toolbox-cli/internal/plugin"
)

func TestFormatStoredPluginNameWithVersion(t *testing.T) {
	t.Parallel()

	version := "1.2.3"
	name := formatStoredPluginName(plugin.Plugin{
		ID:      "demo",
		Name:    "Demo",
		Version: &version,
	})

	if name != "Demo (demo - v1.2.3)" {
		t.Fatalf("unexpected formatted name: %q", name)
	}
}

func TestFormatStoredPluginNameWithoutVersion(t *testing.T) {
	t.Parallel()

	name := formatStoredPluginName(plugin.Plugin{
		ID:   "demo",
		Name: "Demo",
	})

	if name != "Demo (demo - vunknown)" {
		t.Fatalf("unexpected formatted name: %q", name)
	}
}
