package app

import (
	"context"
	"errors"
	"os"
	"strings"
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

func TestExecPluginReturnsGuidanceWhenCommandMissing(t *testing.T) {
	t.Parallel()

	a := NewApp(nil)
	_, err := a.ExecPlugin(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "toolbox help") || !strings.Contains(err.Error(), "toolbox plugin help") {
		t.Fatalf("expected help guidance in error, got %q", err.Error())
	}
}

func TestExecPluginReturnsGuidanceWhenRootPluginNotFound(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	a := NewApp(nil)
	_, err := a.ExecPlugin(context.Background(), []string{"missing-plugin"})
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "toolbox plugin discover") || !strings.Contains(err.Error(), "toolbox plugin list") {
		t.Fatalf("expected discover/list guidance in error, got %q", err.Error())
	}

	if _, statErr := os.Stat(home); statErr != nil {
		t.Fatalf("expected temp home dir to remain valid: %v", statErr)
	}
}

func TestExecPluginReturnsGuidanceWhenNamespacedPluginNotFound(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	a := NewApp(nil)
	_, err := a.ExecPlugin(context.Background(), []string{"dev", "missing"})
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "toolbox dev") || !strings.Contains(err.Error(), "toolbox plugin discover") {
		t.Fatalf("expected namespace/discover guidance in error, got %q", err.Error())
	}

	if errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected filesystem not-exist error: %v", err)
	}
}
