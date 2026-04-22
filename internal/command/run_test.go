package command

import (
	"reflect"
	"testing"
	"toolbox-cli/internal/ui"
)

func TestParseVerbosityFlagsKeepsArgsWithoutFlags(t *testing.T) {
	t.Parallel()

	args, verbosity := parseVerbosityFlags([]string{"plugin", "list"})

	if verbosity != ui.VerbosityNormal {
		t.Fatalf("expected normal verbosity, got %v", verbosity)
	}
	if !reflect.DeepEqual(args, []string{"plugin", "list"}) {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestParseVerbosityFlagsRemovesFlagsAnywhere(t *testing.T) {
	t.Parallel()

	args, verbosity := parseVerbosityFlags([]string{"--verbose", "plugin", "--quiet", "list"})

	if verbosity != ui.VerbosityQuiet {
		t.Fatalf("expected quiet verbosity, got %v", verbosity)
	}
	if !reflect.DeepEqual(args, []string{"plugin", "list"}) {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestParseVerbosityFlagsLastFlagWins(t *testing.T) {
	t.Parallel()

	args, verbosity := parseVerbosityFlags([]string{"db", "--quiet", "migrate", "--verbose"})

	if verbosity != ui.VerbosityVerbose {
		t.Fatalf("expected verbose verbosity, got %v", verbosity)
	}
	if !reflect.DeepEqual(args, []string{"db", "migrate"}) {
		t.Fatalf("unexpected args: %#v", args)
	}
}
