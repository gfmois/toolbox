package plugin

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBuildExecCommandForExecutableRuntime(t *testing.T) {
	t.Parallel()

	cmd := buildExecCommand(context.Background(), "executable", "toolbox-bin", []string{"--flag", "value"})

	if cmd.Path != "toolbox-bin" {
		t.Fatalf("expected direct executable path, got %q", cmd.Path)
	}

	if len(cmd.Args) != 3 {
		t.Fatalf("expected 3 args, got %d", len(cmd.Args))
	}

	if cmd.Args[1] != "--flag" || cmd.Args[2] != "value" {
		t.Fatalf("unexpected args: %#v", cmd.Args)
	}
}

func TestBuildExecCommandForCommandRuntimeUsesShell(t *testing.T) {
	t.Parallel()

	cmd := buildExecCommand(context.Background(), "command", "echo 'Hello, World!'", []string{"extra"})

	if runtime.GOOS == "windows" {
		if filepath.Base(cmd.Path) != "powershell.exe" {
			t.Fatalf("expected PowerShell on Windows, got %q", cmd.Path)
		}

		assertArgsEqual(t, cmd.Args[1:], []string{"-NoProfile", "-NonInteractive", "-Command", "echo 'Hello, World!'", "extra"})
		return
	}

	if cmd.Path != "/bin/sh" {
		t.Fatalf("expected /bin/sh on Unix, got %q", cmd.Path)
	}

	assertArgsEqual(t, cmd.Args[1:], []string{"-c", "echo 'Hello, World!'", "toolbox-command", "extra"})
}

func assertArgsEqual(t *testing.T, got []string, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("expected %d args, got %d (%#v)", len(want), len(got), got)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("arg %d mismatch: got %q want %q (%#v)", i, got[i], want[i], got)
		}
	}
}
