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

func TestProfileForWidthBoundaries(t *testing.T) {
	t.Parallel()

	if got := profileForWidth(70); got != profileCompact {
		t.Fatalf("expected compact profile, got %v", got)
	}
	if got := profileForWidth(90); got != profileComfort {
		t.Fatalf("expected comfort profile, got %v", got)
	}
	if got := profileForWidth(140); got != profileWide {
		t.Fatalf("expected wide profile, got %v", got)
	}
}

func TestRenderTablePanelCompact(t *testing.T) {
	t.Parallel()

	env := renderEnv{
		width:     70,
		profile:   profileCompact,
		isTTY:     false,
		useStyles: false,
	}

	out := renderTablePanel(env, "Query Result", []string{"id", "name"}, [][]string{{"1", "demo-plugin"}}, "1 row(s)")
	for _, want := range []string{"Query Result", "Row 1", "id:", "name:", "1 row(s)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in output: %q", want, out)
		}
	}
}

func TestRenderTablePanelWideKeepsTabularLayout(t *testing.T) {
	t.Parallel()

	env := renderEnv{
		width:     140,
		profile:   profileWide,
		isTTY:     false,
		useStyles: false,
	}

	out := renderTablePanel(env, "Query Result", []string{"id", "name"}, [][]string{{"1", "demo-plugin"}}, "")
	if !strings.Contains(out, " | ") {
		t.Fatalf("expected table separators in wide layout: %q", out)
	}
}

func TestREPLPromptsCompactWhenNarrow(t *testing.T) {
	oldIsTerminal := detectIsTerminal
	oldTermSize := detectTermSize
	detectIsTerminal = func(fd int) bool { return true }
	detectTermSize = func(fd int) (int, int, error) { return 70, 20, nil }
	t.Cleanup(func() {
		detectIsTerminal = oldIsTerminal
		detectTermSize = oldTermSize
	})

	main, cont := REPLPrompts()
	if main != "sql> " || cont != "...> " {
		t.Fatalf("unexpected prompts: main=%q cont=%q", main, cont)
	}
}

func TestShouldUseStylesHonorsNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if shouldUseStyles(true) {
		t.Fatalf("expected styles disabled when NO_COLOR is set")
	}
}
