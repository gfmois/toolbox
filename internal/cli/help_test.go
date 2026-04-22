package cli

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"toolbox-cli/internal/plugin"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create stdout pipe: %v", err)
	}
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("failed to read captured stdout: %v", err)
	}
	_ = r.Close()

	return buf.String()
}

func TestPrintPluginsHelpIncludesWorkflowGuidance(t *testing.T) {
	out := captureStdout(t, func() {
		PrintPluginsHelp()
	})

	for _, want := range []string{
		"Usage: toolbox plugin <command> [arguments]",
		"Typical flow: add -> discover -> list -> run.",
		"toolbox <namespace> <plugin> [arguments]",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in help output: %q", want, out)
		}
	}
}

func TestPrintHelpSortsRootPluginsAndNamespaces(t *testing.T) {
	plugins := []plugin.Plugin{
		{Namespace: "zeta", ID: "build"},
		{Namespace: "alpha", ID: "run"},
		{Namespace: "", ID: "z-root"},
		{Namespace: "", ID: "a-root"},
	}

	out := captureStdout(t, func() {
		PrintHelp("1.0.0", plugins)
	})

	if !strings.Contains(out, "run installed root plugin") {
		t.Fatalf("expected root plugin guidance in help output: %q", out)
	}

	if !strings.Contains(out, "show namespace plugins") {
		t.Fatalf("expected namespace guidance in help output: %q", out)
	}

	aRootIndex := strings.Index(out, "a-root")
	zRootIndex := strings.Index(out, "z-root")
	alphaIndex := strings.Index(out, "alpha")
	zetaIndex := strings.Index(out, "zeta")

	if aRootIndex == -1 || zRootIndex == -1 || alphaIndex == -1 || zetaIndex == -1 {
		t.Fatalf("expected sorted root plugins and namespaces in output: %q", out)
	}

	if aRootIndex > zRootIndex {
		t.Fatalf("expected a-root before z-root in output: %q", out)
	}

	if alphaIndex > zetaIndex {
		t.Fatalf("expected alpha before zeta in output: %q", out)
	}
}
