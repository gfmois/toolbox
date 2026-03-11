package cli

import (
	"fmt"
	"toolbox-cli/internal/ui"
)

func PrintHelp(version string) {
	ui.PrintHelp(fmt.Sprintf("%s v%s", "Toolbox", version), "toolbox <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandPlugins, Description: "manage plugin discovery and listing"},
		{Name: CommandDB, Description: "manage database"},
	})
}

func PrintPluginsHelp() {
	ui.PrintHelp("Plugins", "toolbox plugin <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandPluginsDiscover, Description: "scan the filesystem for plugins"},
		{Name: CommandPluginsList, Description: "print discovered plugins from sqlite"},
		{Name: CommandPluginsAdd, Description: "add a new plugin"},
	})
}

func PrintPluginsAddHelp() {
	ui.PrintHelp("Plugins Add", "toolbox plugin add <source-dir>", []ui.HelpItem{
		{Name: "<source-dir>", Description: "path to a local plugin directory containing plugin.json"},
	})
}

func PrintDBHelp(version string) {
	ui.PrintHelp(fmt.Sprintf("Toolbox DB v%s", version), "toolbox db <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandDBMigrate, Description: "Migrate the database to the latest version"},
	})
}
