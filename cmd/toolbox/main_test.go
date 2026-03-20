package main

import "testing"

func TestExtractGlobalOptionsConsumesLeadingUIFlag(t *testing.T) {
	t.Parallel()

	args, options := extractGlobalOptions([]string{"--ui", "plugin", "list"})

	if !options.ui {
		t.Fatal("expected ui option to be enabled")
	}
	if len(args) != 2 || args[0] != "plugin" || args[1] != "list" {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestExtractGlobalOptionsStopsAtFirstCommand(t *testing.T) {
	t.Parallel()

	args, options := extractGlobalOptions([]string{"plugin", "run", "--ui"})

	if options.ui {
		t.Fatal("expected ui option to remain disabled")
	}
	if len(args) != 3 || args[2] != "--ui" {
		t.Fatalf("unexpected args: %#v", args)
	}
}
