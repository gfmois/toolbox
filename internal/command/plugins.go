package command

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"toolbox-cli/internal/app"
	"toolbox-cli/internal/cli"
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

	installed, err := application.AddPlugin(ctx, args[0], false)
	if err != nil {
		if errors.Is(err, app.ErrPluginAlreadyInstalled) {
			// Plugin already installed — ask whether to delete the provided source to remove garbage.
			if ui.Confirm(fmt.Sprintf("Plugin is already installed. Delete source %s to remove it?", args[0])) {
				if removeErr := os.RemoveAll(args[0]); removeErr != nil {
					ui.PrintError("failed to delete source %s: %v", args[0], removeErr)
					return 1
				}
				ui.PrintMessage("Deleted source: %s", args[0])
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
