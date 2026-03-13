package app

import (
	"testing"
	"toolbox-cli/internal/plugin"
)

func TestResolvePluginTargetTreatsNamespaceAsHelpCommand(t *testing.T) {
	t.Parallel()

	plugins := []plugin.Plugin{
		{Namespace: "docker", ID: "build"},
		{Namespace: "docker", ID: "run"},
	}

	namespace, id, args := resolvePluginTarget([]string{"docker"}, plugins)

	if namespace != "docker" {
		t.Fatalf("expected namespace docker, got %q", namespace)
	}
	if id != "" {
		t.Fatalf("expected empty plugin id, got %q", id)
	}
	if len(args) != 0 {
		t.Fatalf("expected no args, got %#v", args)
	}
}

func TestResolvePluginTargetKeepsRootPluginLookup(t *testing.T) {
	t.Parallel()

	plugins := []plugin.Plugin{
		{Namespace: "docker", ID: "build"},
		{Namespace: "", ID: "hello"},
	}

	namespace, id, args := resolvePluginTarget([]string{"hello"}, plugins)

	if namespace != "" {
		t.Fatalf("expected empty namespace, got %q", namespace)
	}
	if id != "hello" {
		t.Fatalf("expected plugin id hello, got %q", id)
	}
	if len(args) != 0 {
		t.Fatalf("expected no args, got %#v", args)
	}
}

func TestResolvePluginTargetParsesExplicitNamespaceAndPlugin(t *testing.T) {
	t.Parallel()

	namespace, id, args := resolvePluginTarget([]string{"docker", "build", "--tag", "demo"}, nil)

	if namespace != "docker" {
		t.Fatalf("expected namespace docker, got %q", namespace)
	}
	if id != "build" {
		t.Fatalf("expected plugin id build, got %q", id)
	}
	if len(args) != 2 || args[0] != "--tag" || args[1] != "demo" {
		t.Fatalf("unexpected args: %#v", args)
	}
}
