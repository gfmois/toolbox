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
		return 0
	}

	switch args[0] {
	case cli.CommandHelp:
		cli.PrintPluginsHelp()
		return 0
	case cli.CommandPluginsDiscover:
		return runPluginsDiscover(ctx, application)
	case cli.CommandPluginsList:
		plugins, err := application.ListPlugins(ctx)
		if err != nil {
			ui.PrintError("%v", err)
			return 1
		}

		names := make([]string, 0, len(plugins))
		for _, p := range plugins {
			names = append(names, fmt.Sprintf("%s (%s - v%s)", p.Name, p.ID, *p.Version))
		}

		ui.PrintNames("Stored Plugins", names)
		return 0
	case cli.CommandPluginsAdd:
		return runPluginsAdd(ctx, application, args[1:])
	case cli.CommandPluginsInit:
		return runPluginsInit(application, args[1:])
	case cli.CommandPluginsRemove:
		return runPluginsRemove(ctx, application, args[1:])
	default:
		cli.PrintPluginsHelp()
		return 1
	}
}

func runPluginsDiscover(ctx context.Context, application *app.App) int {
	plugins, err := application.DiscoverPlugins(ctx)
	if err != nil {
		ui.PrintError("%v", err)
		return 1
	}

	names := make([]string, 0, len(plugins))
	for _, p := range plugins {
		names = append(names, p.Name)
	}

	ui.PrintNames("Discovered Plugins", names)
	return 0
}

func runPluginsAdd(ctx context.Context, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintPluginsAddHelp()
		return 0
	}

	source := args[0]
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		// Support archive URLs (.zip, .tar.gz, .tgz)
		lower := strings.ToLower(source)
		if !(strings.HasSuffix(lower, ".zip") || strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz")) {
			ui.PrintError("unsupported plugin URL: must point to a .zip or .tar.gz/.tgz archive")
			return 1
		}

		// download archive
		tmpFile, err := os.CreateTemp("", "toolbox-plugin-*")
		if err != nil {
			ui.PrintError("failed to create temp file: %v", err)
			return 1
		}
		defer func() { _ = os.Remove(tmpFile.Name()) }()

		resp, err := http.Get(source)
		if err != nil {
			ui.PrintError("failed to fetch plugin URL: %v", err)
			return 1
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			ui.PrintError("failed to fetch plugin URL: HTTP %d", resp.StatusCode)
			return 1
		}

		if _, err := io.Copy(tmpFile, resp.Body); err != nil {
			ui.PrintError("failed to save plugin archive: %v", err)
			return 1
		}
		if err := tmpFile.Close(); err != nil {
			ui.PrintError("failed to close temp file: %v", err)
			return 1
		}

		// extract
		tmpDir, err := os.MkdirTemp("", "toolbox-plugin-*")
		if err != nil {
			ui.PrintError("failed to create temp dir: %v", err)
			return 1
		}
		defer func() { _ = os.RemoveAll(tmpDir) }()

		if err := plugin.ExtractArchive(tmpFile.Name(), tmpDir); err != nil {
			ui.PrintError("failed to extract plugin archive: %v", err)
			return 1
		}

		pluginDir, err := plugin.ResolvePluginDir(tmpDir)
		if err != nil {
			ui.PrintError("%v", err)
			return 1
		}

		manifest, err := plugin.LoadManifest(pluginDir)
		if err != nil {
			ui.PrintError("failed to load manifest: %v", err)
			return 1
		}

		if err := plugin.ValidateManifest(pluginDir, manifest); err != nil {
			ui.PrintError("invalid manifest: %v", err)
			return 1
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

		if !ui.Confirm("Install plugin?") {
			ui.PrintMessage("Aborted")
			return 1
		}

		// proceed to install from extracted directory
		installed, err := application.AddPlugin(ctx, pluginDir, false)
		if err != nil {
			if errors.Is(err, app.ErrPluginAlreadyInstalled) {
				ui.PrintError("%v", err)
				return 1
			}
			ui.PrintError("%v", err)
			return 1
		}

		ui.PrintNames("Installed Plugin", []string{installed.Name})
		return 0
	}

	// non-URL path - existing behavior
	installed, err := application.AddPlugin(ctx, source, false)
	if err != nil {
		if errors.Is(err, app.ErrPluginAlreadyInstalled) {
			// Plugin already installed — ask whether to delete the provided source to remove garbage.
			if ui.Confirm(fmt.Sprintf("Plugin is already installed. Delete source %s to remove it?", source)) {
				if removeErr := os.RemoveAll(source); removeErr != nil {
					ui.PrintError("failed to delete source %s: %v", source, removeErr)
					return 1
				}
				ui.PrintMessage("Deleted source: %s", source)
				return 0
			}
			ui.PrintMessage("Source not deleted")
			return 1
		}

		ui.PrintError("%v", err)
		return 1
	}

	ui.PrintNames("Installed Plugin", []string{installed.Name})
	return 0
}

func runPluginsInit(application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintPluginsInitHelp()
		return 0
	}
	if len(args) > 1 {
		cli.PrintPluginsInitHelp()
		return 1
	}

	newPluginPath := args[0]

	// derive defaults from the provided path
	base := filepath.Base(newPluginPath)
	idDefault := strings.TrimSuffix(base, filepath.Ext(base))
	nsDefault := "dev"
	nameDefault := humanizeName(idDefault)

	// interactive prompts
	namespace := ui.Prompt("namespace", nsDefault)
	id := ui.Prompt("id", idDefault)
	name := ui.Prompt("name", nameDefault)
	description := ui.Prompt("description", "")

	manifest := map[string]interface{}{
		"id":          id,
		"namespace":   namespace,
		"name":        name,
		"description": description,
	}

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		ui.PrintError("failed to build manifest JSON: %v", err)
		return 1
	}

	ui.PrintMessage("Is this correct?\n%s", string(manifestBytes))
	if !ui.Confirm("Confirm") {
		ui.PrintMessage("Aborted")
		return 1
	}

	// create scaffold (writes a default manifest which we'll overwrite)
	if err := application.InitPlugin(newPluginPath); err != nil {
		ui.PrintError("%v", err)
		return 1
	}

	manifestPath := filepath.Join(newPluginPath, "manifest.json")
	if err := os.WriteFile(manifestPath, manifestBytes, 0o644); err != nil {
		ui.PrintError("error writing manifest: %v", err)
		return 1
	}

	ui.PrintMessage("Plugin scaffold created at %s", newPluginPath)
	return 0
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
		return 0
	}
	if len(args) > 1 {
		cli.PrintPluginsRemoveHelp()
		return 1
	}

	pluginID := args[0]
	if err := application.RemovePlugin(ctx, pluginID); err != nil {
		ui.PrintError("%v", err)
		return 1
	}

	ui.PrintMessage("Plugin removed: %s", pluginID)
	return 0
}
