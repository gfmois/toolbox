package app

import (
	"fmt"
	"sort"
	"strings"
	"toolbox-cli/internal/plugin"
)

func (a *App) printNamespaceHelp(namespace string, plugins []plugin.Plugin) error {
	var items []string
	for _, p := range plugins {
		if p.Namespace != namespace {
			continue
		}

		line := p.ID
		if p.Summary != nil && *p.Summary != "" {
			line += " - " + *p.Summary
		}
		items = append(items, line)
	}

	if len(items) == 0 {
		return fmt.Errorf("namespace not found: %s", namespace)
	}

	sort.Strings(items)

	var b strings.Builder
	b.WriteString(namespace)
	b.WriteString(" plugins:\n")
	for _, item := range items {
		b.WriteString("• ")
		b.WriteString(item)
		b.WriteString("\n")
	}

	return fmt.Errorf("%s", strings.TrimRight(b.String(), "\n"))
}
