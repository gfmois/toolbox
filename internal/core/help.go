package core

import "fmt"

func PrintHelp() {
	fmt.Println("Usage: toolbox <command> [arguments]")
}

func PrintPluginsHelp() {
	fmt.Println("Usage: toolbox plugins <command> [arguments]")
	fmt.Println()
	fmt.Println("Available commands:")
	fmt.Println("  help - print this help message")
	fmt.Println("  list - print all available plugins")
}
