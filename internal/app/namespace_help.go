package app

import (
	"fmt"
	"sort"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/ui"
)

func (a *App) printNamespaceHelp(namespace string, plugins []plugin.Plugin) error {
	items := make([]ui.HelpItem, 0)
	for _, p := range plugins {
		if p.Namespace != namespace {
			continue
		}

		description := ""
		if p.Summary != nil && *p.Summary != "" {
			description = *p.Summary
		}
		items = append(items, ui.HelpItem{
			Name:        p.ID,
			Description: description,
		})
	}

	if len(items) == 0 {
		return fmt.Errorf("namespace not found: %s", namespace)
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})

	version, err := config.Version()
	if err != nil {
		return fmt.Errorf("could not read toolbox version: %w", err)
	}

	ui.PrintHelp(
		fmt.Sprintf("Toolbox v%s - %s plugins", version, namespace),
		fmt.Sprintf("toolbox %s <plugin> [arguments]", namespace),
		items,
	)

	ui.PrintMessage("Tip: run 'toolbox %s <plugin> --help' for plugin-specific flags.", namespace)
	ui.PrintMessage("If a plugin is missing, run 'toolbox plugin discover' and try again.")

	return nil
}
