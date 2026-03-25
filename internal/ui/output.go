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
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1)
)

func PrintHelp(title string, usage string, items []HelpItem) {
	var b strings.Builder

	if title != "" {
		b.WriteString(titleStyle.Render(title))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(usageStyle.Render("Usage: "))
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

	b.WriteString("\n")

	_, err := fmt.Fprint(os.Stdout, b.String())
	if err != nil {
		return
	}
}

func PrintCommandReference(title string, subtitle string, items []HelpItem, notes []string) {
	var body strings.Builder

	if title != "" {
		body.WriteString(titleStyle.Render(title))
		body.WriteString("\n")
	}

	if subtitle != "" {
		body.WriteString(mutedStyle.Render(subtitle))
		body.WriteString("\n")
	}

	if len(items) > 0 {
		if body.Len() > 0 {
			body.WriteString("\n")
		}

		body.WriteString(labelStyle.Render("Commands"))
		body.WriteString("\n")

		nameWidth := 0
		for _, item := range items {
			if len(item.Name) > nameWidth {
				nameWidth = len(item.Name)
			}
		}

		for _, item := range items {
			body.WriteString("  ")
			body.WriteString(labelStyle.Width(nameWidth).Render(item.Name))
			if item.Description != "" {
				body.WriteString("  ")
				body.WriteString(itemStyle.Render(item.Description))
			}
			body.WriteString("\n")
		}
	}

	if len(notes) > 0 {
		if body.Len() > 0 {
			body.WriteString("\n")
		}

		body.WriteString(labelStyle.Render("Notes"))
		body.WriteString("\n")
		for _, note := range notes {
			body.WriteString("  ")
			body.WriteString(mutedStyle.Render("- " + note))
			body.WriteString("\n")
		}
	}

	_, err := fmt.Fprintln(os.Stdout, panelStyle.Render(strings.TrimRight(body.String(), "\n")))
	if err != nil {
		return
	}
}

func PrintListPanel(title string, items []string, footer string) {
	var body strings.Builder

	if title != "" {
		body.WriteString(titleStyle.Render(title))
		body.WriteString("\n")
	}

	for _, item := range items {
		body.WriteString("  ")
		body.WriteString(itemStyle.Render("• " + item))
		body.WriteString("\n")
	}

	if footer != "" {
		if body.Len() > 0 {
			body.WriteString("\n")
		}
		body.WriteString(mutedStyle.Render(footer))
		body.WriteString("\n")
	}

	_, err := fmt.Fprintln(os.Stdout, panelStyle.Render(strings.TrimRight(body.String(), "\n")))
	if err != nil {
		return
	}
}

func PrintNames(title string, names []string) {
	if title != "" {
		_, err := fmt.Fprintln(os.Stdout, titleStyle.Render(title))
		if err != nil {
			return
		}
	}

	for _, name := range names {
		_, err := fmt.Fprintln(os.Stdout, itemStyle.Render("• "+name))
		if err != nil {
			return
		}
	}
}

func PrintWarning(format string, args ...any) {
	_, err := fmt.Fprintln(os.Stderr, warnStyle.Render("warning")+" "+mutedStyle.Render(fmt.Sprintf(format, args...)))
	if err != nil {
		return
	}
}

func PrintError(format string, args ...any) {
	_, err := fmt.Fprintln(os.Stderr, errorStyle.Render("error")+" "+mutedStyle.Render(fmt.Sprintf(format, args...)))
	if err != nil {
		return
	}
}

func PrintMessage(format string, args ...any) {
	_, err := fmt.Fprintln(os.Stdout, mutedStyle.Render(fmt.Sprintf(format, args...)))
	if err != nil {
		return
	}
}
