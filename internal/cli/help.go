package cli

import (
	"fmt"
	"toolbox-cli/internal/ui"
)

func PrintHelp() {
	ui.PrintHelp(fmt.Sprintf("%s v%s", "Toolbox", "0.0.8"), "toolbox <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandPlugins, Description: "manage plugin discovery and listing"},
	})
}

func PrintPluginsHelp() {
	ui.PrintHelp("Plugins", "toolbox plugin <command> [arguments]", []ui.HelpItem{
		{Name: CommandHelp, Description: "print this help message"},
		{Name: CommandPluginsDiscover, Description: "scan the filesystem for plugins"},
		{Name: CommandPluginsList, Description: "print discovered plugins from sqlite"},
	})
}
