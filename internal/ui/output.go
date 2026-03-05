package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type HelpItem struct {
	Name        string
	Description string
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205"))
	usageStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("86"))
	labelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("69"))
	itemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))
	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
	warnStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("214"))
	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("196"))
)

func PrintHelp(title string, usage string, items []HelpItem) {
	var b strings.Builder

	if title != "" {
		b.WriteString(titleStyle.Render(title))
		b.WriteString("\n")
	}

	b.WriteString(usageStyle.Render("Usage"))
	b.WriteString("\n")
	b.WriteString(itemStyle.Render(usage))
	b.WriteString("\n")

	if len(items) > 0 {
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Commands"))
		b.WriteString("\n")

		for _, item := range items {
			b.WriteString("  ")
			b.WriteString(labelStyle.Width(10).Render(item.Name))
			b.WriteString(" ")
			b.WriteString(mutedStyle.Render(item.Description))
			b.WriteString("\n")
		}
	}

	fmt.Fprint(os.Stdout, b.String())
}

func PrintNames(title string, names []string) {
	if title != "" {
		fmt.Fprintln(os.Stdout, titleStyle.Render(title))
	}

	for _, name := range names {
		fmt.Fprintln(os.Stdout, itemStyle.Render("• "+name))
	}
}

func PrintWarning(format string, args ...any) {
	fmt.Fprintln(os.Stderr, warnStyle.Render("warning")+" "+mutedStyle.Render(fmt.Sprintf(format, args...)))
}

func PrintError(format string, args ...any) {
	fmt.Fprintln(os.Stderr, errorStyle.Render("error")+" "+mutedStyle.Render(fmt.Sprintf(format, args...)))
}
