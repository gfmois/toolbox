package core

import "toolbox-cli/internal/ui"

func PrintHelp() {
	ui.PrintHelp("Toolbox", "toolbox <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandPlugins, Description: "manage plugin discovery and listing"},
	})
}

func PrintPluginsHelp() {
	ui.PrintHelp("Plugins", "toolbox plugins <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandPluginsDiscover, Description: "scan the filesystem for plugins"},
		{Name: CommandPluginsList, Description: "print discovered plugins from sqlite"},
	})
}
