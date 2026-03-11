package plugin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	cmd := exec.CommandContext(ctx, runtime.Command, args...)
	cmd.Dir = runtime.Dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
	}

	return 0, nil
}
