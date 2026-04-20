package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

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
	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("230")).
				Background(lipgloss.Color("62"))
	tableCellStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))
	tableAltCellStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252")).
				Background(lipgloss.Color("236"))
	tableSeparatorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240"))
)

// Verbosity controls which messages are printed.
type Verbosity int

const (
	VerbosityQuiet Verbosity = -1
	VerbosityNormal Verbosity = 0
	VerbosityVerbose Verbosity = 1
)

var verbosity = VerbosityNormal

func SetVerbosity(v Verbosity) {
	verbosity = v
}

func IsQuiet() bool {
	return verbosity == VerbosityQuiet
}

func IsVerbose() bool {
	return verbosity == VerbosityVerbose
}

func PrintDebug(format string, args ...any) {
	if !IsVerbose() {
		return
	}
	_, _ = fmt.Fprintf(os.Stdout, format+"\n", args...)
}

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
	if IsQuiet() {
		return
	}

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
	if IsQuiet() {
		return
	}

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

func PrintTablePanel(title string, headers []string, rows [][]string, footer string) {
	if IsQuiet() {
		return
	}

	_, err := fmt.Fprintln(os.Stdout, renderTablePanel(title, headers, rows, footer))
	if err != nil {
		return
	}
}

func renderTablePanel(title string, headers []string, rows [][]string, footer string) string {
	var body strings.Builder

	if title != "" {
		body.WriteString(titleStyle.Render(title))
		body.WriteString("\n")
	}

	if len(headers) > 0 {
		body.WriteString(renderTable(headers, rows))
		body.WriteString("\n")
	}

	if footer != "" {
		if body.Len() > 0 {
			body.WriteString("\n")
		}
		body.WriteString(mutedStyle.Render(footer))
		body.WriteString("\n")
	}

	return panelStyle.Render(strings.TrimRight(body.String(), "\n"))
}

func renderTable(headers []string, rows [][]string) string {
	normalizedRows := normalizeTableRows(headers, rows)
	widths := columnWidths(headers, normalizedRows)

	lines := make([]string, 0, len(normalizedRows)+1)
	lines = append(lines, renderTableRow(headers, widths, tableHeaderStyle))
	lines = append(lines, renderTableSeparator(widths))

	for rowIndex, row := range normalizedRows {
		style := tableCellStyle
		if rowIndex%2 == 1 {
			style = tableAltCellStyle
		}
		lines = append(lines, renderTableRow(row, widths, style))
	}

	return strings.Join(lines, "\n")
}

func normalizeTableRows(headers []string, rows [][]string) [][]string {
	normalizedRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		normalized := make([]string, len(headers))
		for i := range headers {
			if i < len(row) {
				normalized[i] = row[i]
			}
		}
		normalizedRows = append(normalizedRows, normalized)
	}

	return normalizedRows
}

func columnWidths(headers []string, rows [][]string) []int {
	widths := make([]int, len(headers))
	for i, header := range headers {
		widths[i] = visibleWidth(header)
	}

	for _, row := range rows {
		for i := range headers {
			if w := visibleWidth(row[i]); w > widths[i] {
				widths[i] = w
			}
		}
	}

	return widths
}

func visibleWidth(value string) int {
	lines := strings.Split(value, "\n")
	maxWidth := 0
	for _, line := range lines {
		if w := lipgloss.Width(line); w > maxWidth {
			maxWidth = w
		}
	}

	return maxWidth
}

func renderTableRow(cells []string, widths []int, style lipgloss.Style) string {
	cellLines := make([][]string, len(widths))
	rowHeight := 1
	for i := range widths {
		value := ""
		if i < len(cells) {
			value = cells[i]
		}
		cellLines[i] = strings.Split(value, "\n")
		if len(cellLines[i]) > rowHeight {
			rowHeight = len(cellLines[i])
		}
	}

	lines := make([]string, 0, rowHeight)
	for lineIndex := 0; lineIndex < rowHeight; lineIndex++ {
		parts := make([]string, 0, len(widths))
		for colIndex, width := range widths {
			value := ""
			if lineIndex < len(cellLines[colIndex]) {
				value = cellLines[colIndex][lineIndex]
			}
			parts = append(parts, renderTableCell(value, width, style))
		}
		lines = append(lines, strings.Join(parts, tableSeparatorStyle.Render(" | ")))
	}

	return strings.Join(lines, "\n")
}

func renderTableCell(value string, width int, style lipgloss.Style) string {
	return style.Render(" " + padRight(value, width) + " ")
}

func renderTableSeparator(widths []int) string {
	parts := make([]string, 0, len(widths))
	for _, width := range widths {
		parts = append(parts, strings.Repeat("-", width+2))
	}

	return tableSeparatorStyle.Render(strings.Join(parts, "-+-"))
}

func padRight(value string, width int) string {
	padding := width - lipgloss.Width(value)
	if padding <= 0 {
		return value
	}

	return value + strings.Repeat(" ", padding)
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
	if IsQuiet() {
		return
	}

	_, err := fmt.Fprintln(os.Stdout, mutedStyle.Render(fmt.Sprintf(format, args...)))
	if err != nil {
		return
	}
}

func Confirm(prompt string) bool {
	fmt.Fprintf(os.Stdout, "%s [y/N]: ", prompt)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	s := strings.TrimSpace(strings.ToLower(input))
	return s == "y" || s == "yes"
}

func Prompt(field string, defaultValue string) string {
	if defaultValue != "" {
		fmt.Fprintf(os.Stdout, "toolbox> %s [%s]: ", field, defaultValue)
	} else {
		fmt.Fprintf(os.Stdout, "toolbox> %s: ", field)
	}
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return defaultValue
	}
	s := strings.TrimSpace(input)
	if s == "" {
		return defaultValue
	}
	return s
}

func renderProgressLine(name string, current, total int64, width int, elapsed time.Duration, finished bool) string {
	var b strings.Builder
	b.WriteString(name)
	b.WriteString(" ")

	if total > 0 {
		perc := int(float64(current) / float64(total) * 100)
		b.WriteString(fmt.Sprintf("%d%% ", perc))
		b.WriteString(fmt.Sprintf("%d B/%d B", current, total))
	} else {
		b.WriteString("--% ")
		b.WriteString(formatBytes(current))
	}

	if finished {
		b.WriteString(fmt.Sprintf(" done in %ds", int(elapsed.Seconds())))
	}

	return b.String()
}

func formatBytes(b int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)
	if b < KB {
		return fmt.Sprintf("%d B", b)
	} else if b < MB {
		return fmt.Sprintf("%.1f KiB", float64(b)/KB)
	} else if b < GB {
		return fmt.Sprintf("%.1f MiB", float64(b)/MB)
	}
	return fmt.Sprintf("%.1f GiB", float64(b)/GB)
}
