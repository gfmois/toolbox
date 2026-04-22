package cli

import (
	"fmt"
	"strings"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/ui"
)

func PrintHelp(version string, installedPlugins []plugin.Plugin) {
	helpItems := []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandPlugins, Description: "manage plugins"},
		{Name: CommandDB, Description: "manage database"},
		{Name: CommandUI, Description: "manage user interface preferences"},
	}

	namespaces := make(map[string]struct{})
	for _, installedPlugin := range installedPlugins {
		if installedPlugin.Namespace == "" {
			namespaces[strings.ToLower(strings.TrimSpace(installedPlugin.ID))] = struct{}{}
			continue
		}

		if _, ok := namespaces[installedPlugin.Namespace]; !ok {
			namespaces[installedPlugin.Namespace] = struct{}{}
		}
	}

	for namespace := range namespaces {
		helpItems = append(helpItems, ui.HelpItem{
			Name: namespace,
		})
	}

	ui.PrintHelp(fmt.Sprintf("%s v%s", "Toolbox", version), "toolbox <command> [arguments]", helpItems)
}

func PrintPluginsHelp() {
	ui.PrintHelp("Plugins", "toolbox plugin <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandPluginsDiscover, Description: "scan the filesystem for plugins"},
		{Name: CommandPluginsList, Description: "print discovered plugins from sqlite"},
		{Name: CommandPluginsAdd, Description: "install a plugin from a directory, a URL to an archive, or a zip/tar.gz archive"},
		{Name: CommandPluginsInit, Description: "create a new plugin scaffold"},
		{Name: CommandPluginsRemove, Description: "remove an installed plugin by id"},
	})
}

func PrintPluginsAddHelp() {
	ui.PrintHelp("Plugins Add", "toolbox plugin add <source>", []ui.HelpItem{
		{Name: "<source>", Description: "path to a plugin directory or a URL/local .zip/.tar.gz archive containing manifest.json"},
	})
}

func PrintPluginsInitHelp() {
	ui.PrintHelp("Plugins Init", "toolbox plugin init <target-dir>", []ui.HelpItem{})
}

func PrintPluginsRemoveHelp() {
	ui.PrintHelp("Plugins Remove", "toolbox plugin remove <plugin-id>", []ui.HelpItem{
		{Name: "<plugin-id>", Description: "plugin id from 'toolbox plugin list'"},
		{Name: "example", Description: "toolbox plugin remove my-plugin"},
		{Name: "note", Description: "this removes plugin files and sqlite record"},
	})
}

func PrintDBHelp(version string) {
	ui.PrintHelp(fmt.Sprintf("Toolbox DB v%s", version), "toolbox db <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandDBMigrate, Description: "migrate the database to the latest version"},
	})
}

func PrintUIHelp(version string) {
	ui.PrintHelp(fmt.Sprintf("Toolbox UI v%s", version), "toolbox ui <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandUIPalette, Description: "set or show the active UI palette"},
	})
}

func PrintUIPaletteHelp(availablePalettes []string) {
	items := []ui.HelpItem{
		{Name: "<palette>", Description: "one of: " + strings.Join(availablePalettes, ", ")},
		{Name: "list", Description: "print available palettes"},
		{Name: CommandUIPaletteAlias1, Description: "alias of palette"},
		{Name: CommandUIPaletteAlias2, Description: "alias of palette"},
	}
	ui.PrintHelp("UI Palette", "toolbox ui palette <palette>", items)
}
