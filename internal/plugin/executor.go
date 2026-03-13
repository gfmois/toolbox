package plugin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

type ResolvedRuntime struct {
	Command string
	Args    []string
	Dir     string //
}

func ResolveRuntime(pluginDir string, manifest Manifest) (ResolvedRuntime, error) {
	switch manifest.Runtime.Type {
	case "executable":
		entrypoint := filepath.Join(pluginDir, manifest.Runtime.Entrypoint)
		return ResolvedRuntime{
			Command: entrypoint,
			Args:    append([]string(nil), manifest.Runtime.Args...),
			Dir:     pluginDir,
		}, nil

	case "command":
		return ResolvedRuntime{
			Command: manifest.Runtime.Command,
			Args:    append([]string(nil), manifest.Runtime.Args...),
			Dir:     pluginDir,
		}, nil

	default:
		return ResolvedRuntime{}, fmt.Errorf("unsupported runtime type: %q", manifest.Runtime.Type)
	}
}

func Execute(ctx context.Context, pluginDir string, manifest Manifest, userArgs []string) (int, error) {
	runtime, err := ResolveRuntime(pluginDir, manifest)
	if err != nil {
		return 1, err
	}

	args := append(runtime.Args, userArgs...)
	cmd := buildExecCommand(ctx, manifest.Runtime.Type, runtime.Command, args)
	cmd.Dir = runtime.Dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}

		return 1, fmt.Errorf("failed to execute command %q: %w", runtime.Command, err)
	}

	return 0, nil
}

func buildExecCommand(ctx context.Context, runtimeType string, command string, args []string) *exec.Cmd {
	if runtimeType == "command" {
		return buildShellCommand(ctx, command, args)
	}

	return exec.CommandContext(ctx, command, args...)
}

func buildShellCommand(ctx context.Context, command string, args []string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		shellArgs := []string{"-NoProfile", "-NonInteractive", "-Command", command}
		shellArgs = append(shellArgs, args...)
		return exec.CommandContext(ctx, "powershell.exe", shellArgs...)
	}

	// Provide a stable $0 placeholder so appended args start at $1.
	shellArgs := []string{"-c", command, "toolbox-command"}
	shellArgs = append(shellArgs, args...)
	return exec.CommandContext(ctx, "/bin/sh", shellArgs...)
}
