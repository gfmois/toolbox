package cli

import (
	"fmt"
	"sort"
	"strings"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/ui"
)

func PrintHelp(version string, installedPlugins []plugin.Plugin) {
	helpItems := []ui.HelpItem{
		{Name: CommandPlugins, Description: "install, discover, list, and remove plugins"},
		{Name: CommandDB, Description: "database migration and SQLite REPL"},
		{Name: CommandUI, Description: "set or show UI preferences"},
		{Name: CommandSelf, Description: "check for updates and self-update"},
		{Name: CommandHelp, Description: "show this help"},
	}

	rootPluginIDs := make(map[string]struct{})
	namespaces := make(map[string]struct{})
	for _, installedPlugin := range installedPlugins {
		if installedPlugin.Namespace == "" {
			id := strings.ToLower(strings.TrimSpace(installedPlugin.ID))
			if id != "" {
				rootPluginIDs[id] = struct{}{}
			}
			continue
		}

		namespace := strings.ToLower(strings.TrimSpace(installedPlugin.Namespace))
		if namespace != "" {
			namespaces[namespace] = struct{}{}
		}
	}

	rootIDs := sortedKeys(rootPluginIDs)
	for _, id := range rootIDs {
		helpItems = append(helpItems, ui.HelpItem{
			Name:        id,
			Description: "run installed root plugin",
		})
	}

	namespaceNames := sortedKeys(namespaces)
	for _, namespace := range namespaceNames {
		helpItems = append(helpItems, ui.HelpItem{
			Name:        namespace,
			Description: "show namespace plugins (then run: toolbox " + namespace + " <plugin> [arguments])",
		})
	}

	ui.PrintCommandReference(
		fmt.Sprintf("%s v%s", "Toolbox", version),
		"Usage: toolbox <command> [arguments]",
		helpItems,
		[]string{
			"Typical plugin workflow: toolbox plugin add <source>, toolbox plugin discover, toolbox plugin list, toolbox <namespace> <plugin> [arguments].",
			"Use toolbox <namespace> to list plugins in a namespace.",
		},
	)
}

func PrintPluginsHelp() {
	ui.PrintCommandReference(
		"Plugins",
		"Usage: toolbox plugin <command> [arguments]",
		[]ui.HelpItem{
			{Name: CommandPluginsAdd, Description: "install from a directory, local archive, or archive URL"},
			{Name: CommandPluginsDiscover, Description: "scan installed plugin files and sync SQLite metadata"},
			{Name: CommandPluginsList, Description: "list plugins currently stored in SQLite"},
			{Name: CommandPluginsRemove, Description: "remove an installed plugin by id"},
			{Name: CommandPluginsInit, Description: "create a new plugin scaffold interactively"},
			{Name: CommandHelp, Description: "show plugin command help"},
		},
		[]string{
			"Typical flow: add -> discover -> list -> run.",
			"Run plugin commands with toolbox <namespace> <plugin> [arguments] or toolbox <plugin> [arguments] for root plugins.",
		},
	)
}

func PrintPluginsAddHelp() {
	ui.PrintCommandReference(
		"Plugins Add",
		"Usage: toolbox plugin add <source>",
		[]ui.HelpItem{
			{Name: "<source>", Description: "plugin directory, local .zip/.tar.gz/.tgz archive, or archive URL with manifest.json"},
		},
		[]string{
			"Examples: toolbox plugin add ./my-plugin, toolbox plugin add ./my-plugin.zip, toolbox plugin add https://example.com/my-plugin.tgz.",
			"After adding a plugin, run toolbox plugin discover and toolbox plugin list to refresh and verify metadata.",
		},
	)
}

func PrintPluginsInitHelp() {
	ui.PrintCommandReference(
		"Plugins Init",
		"Usage: toolbox plugin init <target-dir>",
		[]ui.HelpItem{
			{Name: "<target-dir>", Description: "directory where the plugin scaffold and manifest.json will be created"},
		},
		[]string{
			"You will be prompted for namespace, plugin id, name, and description.",
			"Press Enter to accept defaults shown in brackets.",
		},
	)
}

func PrintPluginsRemoveHelp() {
	ui.PrintCommandReference(
		"Plugins Remove",
		"Usage: toolbox plugin remove <plugin-id>",
		[]ui.HelpItem{
			{Name: "<plugin-id>", Description: "plugin id from toolbox plugin list"},
		},
		[]string{
			"Example: toolbox plugin remove my-plugin.",
			"This removes plugin files and the SQLite metadata record.",
		},
	)
}

func PrintDBHelp(version string) {
	ui.PrintCommandReference(
		fmt.Sprintf("Toolbox DB v%s", version),
		"Usage: toolbox db <command> [arguments]",
		[]ui.HelpItem{
			{Name: CommandDBMigrate, Description: "migrate the database to the latest version"},
			{Name: CommandDbREPL, Description: "open interactive SQLite terminal"},
			{Name: CommandHelp, Description: "show database help"},
		},
		nil,
	)
}

func PrintUIHelp(version string) {
	ui.PrintCommandReference(
		fmt.Sprintf("Toolbox UI v%s", version),
		"Usage: toolbox ui <command> [arguments]",
		[]ui.HelpItem{
			{Name: CommandUIPalette, Description: "set or show the active UI palette"},
			{Name: CommandHelp, Description: "show UI help"},
		},
		nil,
	)
}

func PrintUIPaletteHelp(availablePalettes []string) {
	items := []ui.HelpItem{
		{Name: "<palette>", Description: "one of: " + strings.Join(availablePalettes, ", ")},
		{Name: "list", Description: "print available palettes"},
		{Name: CommandUIPaletteAlias1, Description: "alias of palette"},
		{Name: CommandUIPaletteAlias2, Description: "alias of palette"},
	}
	ui.PrintCommandReference(
		"UI Palette",
		"Usage: toolbox ui palette <palette>",
		items,
		nil,
	)
}

func PrintSelfHelp(version string) {
	ui.PrintCommandReference(
		fmt.Sprintf("Toolbox Self v%s", version),
		"Usage: toolbox self <command> [arguments]",
		[]ui.HelpItem{
			{Name: CommandSelfUpdate, Description: "check for updates and update to the latest release"},
			{Name: CommandHelp, Description: "show self help"},
		},
		[]string{
			"Run 'toolbox self update' to check for and install the latest version.",
			"Use 'toolbox self update --version vX.Y.Z' to update to a specific release.",
			"Releases are downloaded from GitHub and verified with SHA256 checksums.",
		},
	)
}

func sortedKeys(values map[string]struct{}) []string {
	out := make([]string, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}
