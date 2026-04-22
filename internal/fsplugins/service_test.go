package fsplugins

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveInstallSourceWithDirectory(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	resolved, cleanup, err := ResolveInstallSource(dir)
	if err != nil {
		t.Fatalf("ResolveInstallSource() error = %v", err)
	}
	if resolved != dir {
		t.Fatalf("expected %q, got %q", dir, resolved)
	}

	cleanup()
}

func TestResolveInstallSourceRejectsUnsupportedFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	file := filepath.Join(root, "plugin.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	_, _, err := ResolveInstallSource(file)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "unsupported plugin source") {
		t.Fatalf("expected unsupported plugin source error, got %v", err)
	}
}
