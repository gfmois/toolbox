package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

type HelpItem struct {
	Name        string
	Description string
}

type layoutProfile int

const (
	profileCompact layoutProfile = iota
	profileComfort
	profileWide
)

type renderEnv struct {
	width     int
	profile   layoutProfile
	isTTY     bool
	useStyles bool
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("111"))
	usageStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("75"))
	labelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("39"))
	itemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))
	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("246"))
	warnStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("215"))
	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("203"))
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("60")).
			Padding(0, 1)
	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("255")).
				Background(lipgloss.Color("25"))
	tableCellStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))
	tableAltCellStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252")).
				Background(lipgloss.Color("236"))
	tableSeparatorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("242"))
)

var (
	detectIsTerminal = func(fd int) bool {
		return term.IsTerminal(fd)
	}
	detectTermSize = func(fd int) (int, int, error) {
		return term.GetSize(fd)
	}
)

// Verbosity controls which messages are printed.
type Verbosity int

const (
	VerbosityQuiet   Verbosity = -1
	VerbosityNormal  Verbosity = 0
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
	env := stdoutEnv()
	var b strings.Builder

	if title != "" {
		b.WriteString(styled(env, titleStyle, title))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(styled(env, usageStyle, "Usage: "))
	b.WriteString(styled(env, itemStyle, usage))
	b.WriteString("\n")

	if len(items) > 0 {
		b.WriteString("\n")
		b.WriteString(styled(env, labelStyle, "Commands"))
		b.WriteString("\n")
		renderHelpItems(&b, env, items)
	}

	b.WriteString("\n")
	_, _ = fmt.Fprint(os.Stdout, b.String())
}

func PrintCommandReference(title string, subtitle string, items []HelpItem, notes []string) {
	env := stdoutEnv()
	var body strings.Builder

	if title != "" {
		body.WriteString(styled(env, titleStyle, title))
		body.WriteString("\n")
	}

	if subtitle != "" {
		body.WriteString(styled(env, mutedStyle, subtitle))
		body.WriteString("\n")
	}

	if len(items) > 0 {
		if body.Len() > 0 {
			body.WriteString("\n")
		}
		body.WriteString(styled(env, labelStyle, "Commands"))
		body.WriteString("\n")
		renderHelpItems(&body, env, items)
	}

	if len(notes) > 0 {
		if body.Len() > 0 {
			body.WriteString("\n")
		}

		body.WriteString(styled(env, labelStyle, "Notes"))
		body.WriteString("\n")
		for _, note := range notes {
			lines := strings.Split(wrapText("- "+note, availableContentWidth(env, 2)), "\n")
			for _, line := range lines {
				body.WriteString("  ")
				body.WriteString(styled(env, mutedStyle, line))
				body.WriteString("\n")
			}
		}
	}

	out := strings.TrimRight(body.String(), "\n")
	out = renderPanel(env, out)
	_, _ = fmt.Fprintln(os.Stdout, out)
}

func PrintListPanel(title string, items []string, footer string) {
	if IsQuiet() {
		return
	}

	env := stdoutEnv()
	var body strings.Builder

	if title != "" {
		body.WriteString(styled(env, titleStyle, title))
		body.WriteString("\n")
	}

	bullet := bulletMarker(env)
	wrapWidth := availableContentWidth(env, 2)
	for _, item := range items {
		lines := strings.Split(wrapText(bullet+" "+item, wrapWidth), "\n")
		for _, line := range lines {
			body.WriteString("  ")
			body.WriteString(styled(env, itemStyle, line))
			body.WriteString("\n")
		}
	}

	if footer != "" {
		if body.Len() > 0 {
			body.WriteString("\n")
		}
		body.WriteString(styled(env, mutedStyle, wrapText(footer, availableContentWidth(env, 0))))
		body.WriteString("\n")
	}

	out := strings.TrimRight(body.String(), "\n")
	out = renderPanel(env, out)
	_, _ = fmt.Fprintln(os.Stdout, out)
}

func PrintNames(title string, names []string) {
	if IsQuiet() {
		return
	}

	env := stdoutEnv()
	bullet := bulletMarker(env)

	if title != "" {
		_, _ = fmt.Fprintln(os.Stdout, styled(env, titleStyle, title))
	}

	for _, name := range names {
		line := wrapText(bullet+" "+name, availableContentWidth(env, 0))
		for _, part := range strings.Split(line, "\n") {
			_, _ = fmt.Fprintln(os.Stdout, styled(env, itemStyle, part))
		}
	}
}

func PrintTablePanel(title string, headers []string, rows [][]string, footer string) {
	if IsQuiet() {
		return
	}

	env := stdoutEnv()
	_, _ = fmt.Fprintln(os.Stdout, renderTablePanel(env, title, headers, rows, footer))
}

func renderTablePanel(env renderEnv, title string, headers []string, rows [][]string, footer string) string {
	var body strings.Builder

	if title != "" {
		body.WriteString(styled(env, titleStyle, title))
		body.WriteString("\n")
	}

	if len(headers) > 0 {
		if env.profile == profileCompact {
			body.WriteString(renderCompactTable(env, headers, rows))
		} else {
			body.WriteString(renderTable(env, headers, rows))
		}
		body.WriteString("\n")
	}

	if footer != "" {
		if body.Len() > 0 {
			body.WriteString("\n")
		}
		body.WriteString(styled(env, mutedStyle, wrapText(footer, availableContentWidth(env, 0))))
		body.WriteString("\n")
	}

	return renderPanel(env, strings.TrimRight(body.String(), "\n"))
}

func renderCompactTable(env renderEnv, headers []string, rows [][]string) string {
	normalizedRows := normalizeTableRows(headers, rows)
	if len(normalizedRows) == 0 {
		return styled(env, mutedStyle, "(no rows)")
	}

	var b strings.Builder
	for rowIndex, row := range normalizedRows {
		if rowIndex > 0 {
			b.WriteString("\n")
		}

		rowTitle := fmt.Sprintf("Row %d", rowIndex+1)
		b.WriteString(styled(env, labelStyle, rowTitle))
		b.WriteString("\n")
		for i := range headers {
			if headers[i] == "" {
				continue
			}
			label := headers[i] + ":"
			value := row[i]
			if value == "" {
				value = "NULL"
			}
			wrapped := wrapText(value, availableContentWidth(env, len(label)+4))
			lines := strings.Split(wrapped, "\n")
			for lineIndex, line := range lines {
				if lineIndex == 0 {
					b.WriteString("  ")
					b.WriteString(styled(env, labelStyle, label))
					b.WriteString(" ")
					b.WriteString(styled(env, itemStyle, line))
					b.WriteString("\n")
					continue
				}
				b.WriteString(strings.Repeat(" ", len(label)+4))
				b.WriteString(styled(env, itemStyle, line))
				b.WriteString("\n")
			}
		}
	}

	return strings.TrimRight(b.String(), "\n")
}

func renderTable(env renderEnv, headers []string, rows [][]string) string {
	normalizedRows := normalizeTableRows(headers, rows)
	widths := columnWidths(headers, normalizedRows)

	// Include padding and separators: each cell has 2 spaces, each separator is " | ".
	maxTableWidth := availableContentWidth(env, 0)
	if maxTableWidth < 40 {
		maxTableWidth = 40
	}
	widths = fitColumnWidths(widths, maxTableWidth, 8)

	lines := make([]string, 0, len(normalizedRows)+2)
	lines = append(lines, renderTableRow(env, headers, widths, tableHeaderStyle))
	lines = append(lines, renderTableSeparator(env, widths))

	for rowIndex, row := range normalizedRows {
		style := tableCellStyle
		if rowIndex%2 == 1 {
			style = tableAltCellStyle
		}
		lines = append(lines, renderTableRow(env, row, widths, style))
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

func fitColumnWidths(widths []int, maxTotal int, minWidth int) []int {
	if len(widths) == 0 {
		return widths
	}

	out := append([]int(nil), widths...)
	for tableWidth(out) > maxTotal {
		idx := indexOfWidest(out, minWidth)
		if idx < 0 {
			break
		}
		out[idx]--
	}

	for i := range out {
		if out[i] < minWidth {
			out[i] = minWidth
		}
	}

	return out
}

func tableWidth(widths []int) int {
	if len(widths) == 0 {
		return 0
	}
	total := 0
	for _, w := range widths {
		total += w + 2 // left/right padding per cell
	}
	total += (len(widths) - 1) * 3 // " | "
	return total
}

func indexOfWidest(widths []int, minWidth int) int {
	maxIdx := -1
	maxWidth := -1
	for i, w := range widths {
		if w <= minWidth {
			continue
		}
		if w > maxWidth {
			maxWidth = w
			maxIdx = i
		}
	}
	return maxIdx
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

func renderTableRow(env renderEnv, cells []string, widths []int, style lipgloss.Style) string {
	cellLines := make([][]string, len(widths))
	rowHeight := 1
	for i := range widths {
		value := ""
		if i < len(cells) {
			value = cells[i]
		}
		wrapped := wrapText(value, widths[i])
		cellLines[i] = strings.Split(wrapped, "\n")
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
			parts = append(parts, renderTableCell(env, value, width, style))
		}
		lines = append(lines, strings.Join(parts, styled(env, tableSeparatorStyle, " | ")))
	}

	return strings.Join(lines, "\n")
}

func renderTableCell(env renderEnv, value string, width int, style lipgloss.Style) string {
	out := " " + padRight(value, width) + " "
	return styled(env, style, out)
}

func renderTableSeparator(env renderEnv, widths []int) string {
	parts := make([]string, 0, len(widths))
	for _, width := range widths {
		parts = append(parts, strings.Repeat("-", width+2))
	}

	return styled(env, tableSeparatorStyle, strings.Join(parts, "-+-"))
}

func padRight(value string, width int) string {
	padding := width - lipgloss.Width(value)
	if padding <= 0 {
		return value
	}

	return value + strings.Repeat(" ", padding)
}

func PrintWarning(format string, args ...any) {
	env := stderrEnv()
	prefix := styled(env, warnStyle, "warning")
	if !env.useStyles {
		prefix = "warning"
	}
	_, _ = fmt.Fprintln(os.Stderr, prefix+" "+styled(env, mutedStyle, fmt.Sprintf(format, args...)))
}

func PrintError(format string, args ...any) {
	env := stderrEnv()
	prefix := styled(env, errorStyle, "error")
	if !env.useStyles {
		prefix = "error"
	}
	_, _ = fmt.Fprintln(os.Stderr, prefix+" "+styled(env, mutedStyle, fmt.Sprintf(format, args...)))
}

func PrintMessage(format string, args ...any) {
	if IsQuiet() {
		return
	}

	env := stdoutEnv()
	msg := fmt.Sprintf(format, args...)
	msg = wrapText(msg, availableContentWidth(env, 0))
	_, _ = fmt.Fprintln(os.Stdout, styled(env, mutedStyle, msg))
}

func Confirm(prompt string) bool {
	env := stdoutEnv()
	label := prompt + " [y/N]: "
	if env.profile == profileCompact {
		label = wrapText(label, availableContentWidth(env, 0))
	}
	fmt.Fprint(os.Stdout, label)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	s := strings.TrimSpace(strings.ToLower(input))
	return s == "y" || s == "yes"
}

func Prompt(field string, defaultValue string) string {
	env := stdoutEnv()
	var label string
	if defaultValue != "" {
		label = fmt.Sprintf("toolbox> %s [%s]: ", field, defaultValue)
	} else {
		label = fmt.Sprintf("toolbox> %s: ", field)
	}

	if env.profile == profileCompact {
		label = wrapText(label, availableContentWidth(env, 0))
	}
	fmt.Fprint(os.Stdout, label)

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

func REPLPrompts() (string, string) {
	env := stdoutEnv()
	if env.profile == profileCompact {
		return "sql> ", "...> "
	}
	return "sqlite> ", "   ...> "
}

func REPLHeader(dbPath string) (string, string) {
	env := stdoutEnv()
	if env.profile == profileCompact {
		return fmt.Sprintf("SQLite REPL - %s", dbPath), ".help / .exit"
	}
	return fmt.Sprintf("ToolBox SQLite Terminal - %s", dbPath), "Write .help to see commands. Ctrl+D or .exit to exit"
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

func renderHelpItems(b *strings.Builder, env renderEnv, items []HelpItem) {
	if env.profile == profileCompact {
		for _, item := range items {
			line := item.Name
			if item.Description != "" {
				line = line + " - " + item.Description
			}
			lines := strings.Split(wrapText(line, availableContentWidth(env, 2)), "\n")
			for _, wrapped := range lines {
				b.WriteString("  ")
				b.WriteString(styled(env, itemStyle, wrapped))
				b.WriteString("\n")
			}
		}
		return
	}

	nameWidth := 0
	for _, item := range items {
		if len(item.Name) > nameWidth {
			nameWidth = len(item.Name)
		}
	}
	if nameWidth < 10 {
		nameWidth = 10
	}
	if env.profile == profileComfort && nameWidth > 18 {
		nameWidth = 18
	}

	descWidth := availableContentWidth(env, nameWidth+3)
	if descWidth < 20 {
		descWidth = 20
	}

	for _, item := range items {
		name := item.Name
		if lipgloss.Width(name) > nameWidth {
			name = truncate(name, nameWidth)
		}
		desc := wrapText(item.Description, descWidth)
		descLines := strings.Split(desc, "\n")

		b.WriteString("  ")
		b.WriteString(styled(env, labelStyle.Width(nameWidth), name))
		if len(descLines) > 0 && descLines[0] != "" {
			b.WriteString(" ")
			b.WriteString(styled(env, mutedStyle, descLines[0]))
		}
		b.WriteString("\n")

		for i := 1; i < len(descLines); i++ {
			b.WriteString("  ")
			b.WriteString(strings.Repeat(" ", nameWidth))
			b.WriteString(" ")
			b.WriteString(styled(env, mutedStyle, descLines[i]))
			b.WriteString("\n")
		}
	}
}

func wrapText(s string, width int) string {
	if width <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		out = append(out, wrapLine(line, width)...)
	}
	return strings.Join(out, "\n")
}

func wrapLine(line string, width int) []string {
	if width <= 0 || lipgloss.Width(line) <= width {
		return []string{line}
	}
	words := strings.Fields(line)
	if len(words) == 0 {
		return []string{""}
	}

	out := make([]string, 0, 4)
	current := ""
	for _, word := range words {
		if lipgloss.Width(word) > width {
			if current != "" {
				out = append(out, current)
				current = ""
			}
			out = append(out, breakLongWord(word, width)...)
			continue
		}

		candidate := word
		if current != "" {
			candidate = current + " " + word
		}

		if lipgloss.Width(candidate) <= width {
			current = candidate
			continue
		}

		out = append(out, current)
		current = word
	}

	if current != "" {
		out = append(out, current)
	}
	return out
}

func breakLongWord(word string, width int) []string {
	if width <= 0 {
		return []string{word}
	}
	runes := []rune(word)
	out := make([]string, 0, (len(runes)/width)+1)
	for len(runes) > 0 {
		n := width
		if len(runes) < n {
			n = len(runes)
		}
		out = append(out, string(runes[:n]))
		runes = runes[n:]
	}
	return out
}

func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	if width <= 1 {
		return "…"
	}
	runes := []rune(s)
	limit := width - 1
	if limit > len(runes) {
		limit = len(runes)
	}
	return string(runes[:limit]) + "…"
}

func styled(env renderEnv, style lipgloss.Style, value string) string {
	if !env.useStyles {
		return value
	}
	return style.Render(value)
}

func renderPanel(env renderEnv, body string) string {
	if env.profile == profileCompact || !env.useStyles {
		return body
	}
	return panelStyle.Render(body)
}

func bulletMarker(env renderEnv) string {
	if !env.useStyles {
		return "-"
	}
	return "•"
}

func availableContentWidth(env renderEnv, reserve int) int {
	w := env.width - reserve
	if env.profile != profileCompact && env.useStyles {
		w -= 4 // panel border + padding
	}
	if w < 20 {
		return 20
	}
	return w
}

func stdoutEnv() renderEnv {
	return buildRenderEnv(int(os.Stdout.Fd()))
}

func stderrEnv() renderEnv {
	return buildRenderEnv(int(os.Stderr.Fd()))
}

func buildRenderEnv(fd int) renderEnv {
	isTTY := detectIsTerminal(fd)
	width := detectWidth(fd)
	profile := profileForWidth(width)
	useStyles := shouldUseStyles(isTTY)
	return renderEnv{
		width:     width,
		profile:   profile,
		isTTY:     isTTY,
		useStyles: useStyles,
	}
}

func detectWidth(fd int) int {
	if w, _, err := detectTermSize(fd); err == nil && w > 0 {
		return w
	}
	if col := strings.TrimSpace(os.Getenv("COLUMNS")); col != "" {
		if v, err := strconv.Atoi(col); err == nil && v > 0 {
			return v
		}
	}
	return 100
}

func profileForWidth(width int) layoutProfile {
	switch {
	case width < 80:
		return profileCompact
	case width < 120:
		return profileComfort
	default:
		return profileWide
	}
}

func shouldUseStyles(isTTY bool) bool {
	if !isTTY {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	return true
}
