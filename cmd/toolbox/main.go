package main

import (
	"os"
	"toolbox-cli/internal/command"
)

func main() {
	os.Exit(command.Run(os.Args[1:]))
}
