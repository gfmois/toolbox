package command

import "toolbox-cli/internal/ui"

const (
	exitOK    = 0
	exitError = 1
)

func fail(err error) int {
	if err != nil {
		ui.PrintError("%v", err)
	} else {
		ui.PrintError("unknown error")
	}
	return exitError
}

func failf(format string, args ...any) int {
	ui.PrintError(format, args...)
	return exitError
}
