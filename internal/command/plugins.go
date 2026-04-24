package command

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"toolbox-cli/internal/app"
	"toolbox-cli/internal/cli"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/ui"
)

func runPlugins(ctx context.Context, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintPluginsHelp()
		return exitOK
	}

	switch args[0] {
	case cli.CommandHelp:
		cli.PrintPluginsHelp()
		return exitOK
	case cli.CommandPluginsDiscover:
		return runPluginsDiscover(ctx, application)
	case cli.CommandPluginsList:
		plugins, err := application.ListPlugins(ctx)
		if err != nil {
			return fail(err)
		}

		names := make([]string, 0, len(plugins))
		for _, p := range plugins {
			names = append(names, formatStoredPluginName(p))
		}

		ui.PrintNames("Stored Plugins", names)
		return exitOK
	case cli.CommandPluginsAdd:
		return runPluginsAdd(ctx, application, args[1:])
	case cli.CommandPluginsInit:
		return runPluginsInit(application, args[1:])
	case cli.CommandPluginsRemove:
		return runPluginsRemove(ctx, application, args[1:])
	default:
		cli.PrintPluginsHelp()
		return exitError
	}
}

func runPluginsDiscover(ctx context.Context, application *app.App) int {
	plugins, err := application.DiscoverPlugins(ctx)
	if err != nil {
		return fail(err)
	}

	names := make([]string, 0, len(plugins))
	for _, p := range plugins {
		names = append(names, p.Name)
	}

	ui.PrintNames("Discovered Plugins", names)
	ui.PrintMessage("Next: run 'toolbox plugin list' to inspect metadata, then execute with 'toolbox <namespace> <plugin> [arguments]'.")
	return exitOK
}

func runPluginsAdd(ctx context.Context, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintPluginsAddHelp()
		return exitOK
	}

	source := args[0]
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		// Support archive URLs (.zip, .tar.gz, .tgz)
		lower := strings.ToLower(source)
		if !(strings.HasSuffix(lower, ".zip") || strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz")) {
			return failf("unsupported plugin URL: must point to a .zip or .tar.gz/.tgz archive")
		}

		// download archive
		tmpFile, err := os.CreateTemp("", "toolbox-plugin-*")
		if err != nil {
			return failf("failed to create temp file: %v", err)
		}
		defer func() { _ = os.Remove(tmpFile.Name()) }()

		resp, err := http.Get(source)
		if err != nil {
			return failf("failed to fetch plugin URL: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return failf("failed to fetch plugin URL: HTTP %d", resp.StatusCode)
		}

		if _, err := io.Copy(tmpFile, resp.Body); err != nil {
			return failf("failed to save plugin archive: %v", err)
		}
		if err := tmpFile.Close(); err != nil {
			return failf("failed to close temp file: %v", err)
		}

		// extract
		tmpDir, err := os.MkdirTemp("", "toolbox-plugin-*")
		if err != nil {
			return failf("failed to create temp dir: %v", err)
		}
		defer func() { _ = os.RemoveAll(tmpDir) }()

		if err := plugin.ExtractArchive(tmpFile.Name(), tmpDir); err != nil {
			return failf("failed to extract plugin archive: %v", err)
		}

		pluginDir, err := plugin.ResolvePluginDir(tmpDir)
		if err != nil {
			return fail(err)
		}

		manifest, err := plugin.LoadManifest(pluginDir)
		if err != nil {
			return failf("failed to load manifest: %v", err)
		}

		if err := plugin.ValidateManifest(pluginDir, manifest); err != nil {
			return failf("invalid manifest: %v", err)
		}

		// show manifest info
		rows := [][]string{
			{"id", manifest.ID},
			{"name", manifest.Name},
			{"version", manifest.Version},
			{"namespace", manifest.Namespace},
			{"description", manifest.Description},
			{"author", manifest.Author},
			{"license", manifest.License},
			{"runtime.type", manifest.Runtime.Type},
		}
		if manifest.Runtime.Type == "executable" {
			rows = append(rows, []string{"runtime.entrypoint", manifest.Runtime.Entrypoint})
		} else if manifest.Runtime.Type == "command" {
			rows = append(rows, []string{"runtime.command", manifest.Runtime.Command})
			if len(manifest.Runtime.Args) > 0 {
				rows = append(rows, []string{"runtime.args", strings.Join(manifest.Runtime.Args, " ")})
			}
		}

		ui.PrintTablePanel("Plugin Manifest", []string{"Field", "Value"}, rows, "")

		confirmLabel := fmt.Sprintf("Install plugin %s (v%s) from downloaded archive?", manifest.ID, manifest.Version)
		if !ui.Confirm(confirmLabel) {
			ui.PrintMessage("Installation canceled.")
			return exitError
		}

		// proceed to install from extracted directory
		installed, err := application.AddPlugin(ctx, pluginDir, false)
		if err != nil {
			if errors.Is(err, app.ErrPluginAlreadyInstalled) {
				return fail(err)
			}
			return fail(err)
		}

		ui.PrintNames("Installed Plugin", []string{installed.Name})
		ui.PrintMessage("Next: run 'toolbox plugin discover' and 'toolbox plugin list' before execution.")
		return exitOK
	}

	// non-URL path - existing behavior
	installed, err := application.AddPlugin(ctx, source, false)
	if err != nil {
		if errors.Is(err, app.ErrPluginAlreadyInstalled) {
			if ui.Confirm(fmt.Sprintf("Plugin is already installed. Delete source path '%s' to clean up this local copy?", source)) {
				if removeErr := os.RemoveAll(source); removeErr != nil {
					return failf("failed to delete source %s: %v", source, removeErr)
				}
				ui.PrintMessage("Deleted source: %s", source)
				return exitOK
			}
			ui.PrintMessage("Source was kept.")
			return exitError
		}

		return fail(err)
	}

	ui.PrintNames("Installed Plugin", []string{installed.Name})
	ui.PrintMessage("Next: run 'toolbox plugin discover' and 'toolbox plugin list' before execution.")
	return exitOK
}

func runPluginsInit(application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintPluginsInitHelp()
		return exitOK
	}
	if len(args) > 1 {
		cli.PrintPluginsInitHelp()
		return exitError
	}

	newPluginPath := args[0]

	// derive defaults from the provided path
	base := filepath.Base(newPluginPath)
	idDefault := strings.TrimSuffix(base, filepath.Ext(base))
	nsDefault := "dev"
	nameDefault := humanizeName(idDefault)

	// interactive prompts
	namespace := ui.Prompt("namespace (group)", nsDefault)
	id := ui.Prompt("plugin id", idDefault)
	name := ui.Prompt("display name", nameDefault)
	description := ui.Prompt("description (optional)", "")

	manifest := map[string]interface{}{
		"id":          id,
		"namespace":   namespace,
		"name":        name,
		"description": description,
	}

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return failf("failed to build manifest JSON: %v", err)
	}

	ui.PrintMessage("Review manifest draft:\n%s", string(manifestBytes))
	if !ui.Confirm("Create plugin scaffold with this manifest?") {
		ui.PrintMessage("Scaffold creation canceled.")
		return exitError
	}

	// create scaffold (writes a default manifest which we'll overwrite)
	if err := application.InitPlugin(newPluginPath); err != nil {
		return fail(err)
	}

	manifestPath := filepath.Join(newPluginPath, "manifest.json")
	if err := os.WriteFile(manifestPath, manifestBytes, 0o644); err != nil {
		return failf("error writing manifest: %v", err)
	}

	ui.PrintMessage("Plugin scaffold created at %s", newPluginPath)
	ui.PrintMessage("Next: edit manifest and runtime files, then run 'toolbox plugin add %s'.", newPluginPath)
	return exitOK
}

func humanizeName(id string) string {
	if id == "" {
		return ""
	}
	// replace separator characters with space and capitalize words
	s := strings.ReplaceAll(id, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")
	parts := strings.Fields(s)
	for i := range parts {
		if parts[i] == "" {
			continue
		}
		parts[i] = strings.ToUpper(parts[i][:1]) + strings.ToLower(parts[i][1:])
	}
	return strings.Join(parts, " ")
}

func runPluginsRemove(ctx context.Context, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintPluginsRemoveHelp()
		return exitOK
	}
	if len(args) > 1 {
		cli.PrintPluginsRemoveHelp()
		return exitError
	}

	pluginID := args[0]
	if err := application.RemovePlugin(ctx, pluginID); err != nil {
		return fail(err)
	}

	ui.PrintMessage("Plugin removed: %s", pluginID)
	return exitOK
}

func formatStoredPluginName(p plugin.Plugin) string {
	version := "unknown"
	if p.Version != nil && *p.Version != "" {
		version = *p.Version
	}

	if p.Namespace != "" {
		return fmt.Sprintf("%s (%s/%s - v%s)", p.Name, p.Namespace, p.ID, version)
	}
	return fmt.Sprintf("%s (%s - v%s)", p.Name, p.ID, version)
}
