package ui

import (
	"strings"
	"testing"
	"time"
)

func TestRenderProgressLineWithKnownTotal(t *testing.T) {
	t.Parallel()

	line := renderProgressLine("download", 50, 100, 10, 3*time.Second, false)

	for _, want := range []string{"download", "50%", "50 B/100 B"} {
		if !strings.Contains(line, want) {
			t.Fatalf("expected %q in %q", want, line)
		}
	}
}

func TestRenderProgressLineWithoutTotal(t *testing.T) {
	t.Parallel()

	line := renderProgressLine("load", 2048, 0, 8, 1500*time.Millisecond, false)

	for _, want := range []string{"load", "--%", "2.0 KiB"} {
		if !strings.Contains(line, want) {
			t.Fatalf("expected %q in %q", want, line)
		}
	}
}

func TestRenderProgressLineFinished(t *testing.T) {
	t.Parallel()

	line := renderProgressLine("remote load", 100, 100, 10, 5*time.Second, true)

	for _, want := range []string{"100%", "done in 5s"} {
		if !strings.Contains(line, want) {
			t.Fatalf("expected %q in %q", want, line)
		}
	}
}
