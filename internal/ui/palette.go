package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// paletteDef holds all color tokens that drive the UI style variables.
type paletteDef struct {
	title         lipgloss.Color
	usage         lipgloss.Color
	label         lipgloss.Color
	item          lipgloss.Color
	muted         lipgloss.Color
	warn          lipgloss.Color
	errorColor    lipgloss.Color
	panelBorder   lipgloss.Color
	tableHeader   lipgloss.Color
	tableHeaderBg lipgloss.Color
	tableCell     lipgloss.Color
	tableAltBg    lipgloss.Color
	tableSep      lipgloss.Color
}

// paletteOrder defines the canonical order returned by PaletteNames.
var paletteOrder = []string{"default", "dracula", "solarized"}

var palettes = map[string]paletteDef{
	// default — blue/teal, matches the original output.go style vars.
	"default": {
		title:         "111",
		usage:         "75",
		label:         "39",
		item:          "252",
		muted:         "246",
		warn:          "215",
		errorColor:    "203",
		panelBorder:   "60",
		tableHeader:   "255",
		tableHeaderBg: "25",
		tableCell:     "252",
		tableAltBg:    "236",
		tableSep:      "242",
	},
	// dracula — purple/pink inspired by the Dracula color scheme.
	"dracula": {
		title:         "141",
		usage:         "212",
		label:         "183",
		item:          "253",
		muted:         "102",
		warn:          "228",
		errorColor:    "210",
		panelBorder:   "61",
		tableHeader:   "255",
		tableHeaderBg: "54",
		tableCell:     "253",
		tableAltBg:    "237",
		tableSep:      "61",
	},
	// solarized — warm yellow/green/cyan inspired by Solarized.
	"solarized": {
		title:         "37",
		usage:         "136",
		label:         "64",
		item:          "241",
		muted:         "244",
		warn:          "136",
		errorColor:    "160",
		panelBorder:   "31",
		tableHeader:   "230",
		tableHeaderBg: "23",
		tableCell:     "241",
		tableAltBg:    "235",
		tableSep:      "240",
	},
}

var currentPaletteName = "default"

// PaletteNames returns the list of available palette names in canonical order.
func PaletteNames() []string {
	out := make([]string, len(paletteOrder))
	copy(out, paletteOrder)
	return out
}

// CurrentPalette returns the name of the active palette.
func CurrentPalette() string {
	return currentPaletteName
}

// SetPalette activates the palette with the given name and updates all style
// variables. Returns an error if the name is not recognised.
func SetPalette(name string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	p, ok := palettes[name]
	if !ok {
		return fmt.Errorf("unknown palette %q", name)
	}
	currentPaletteName = name
	applyPalette(p)
	return nil
}

func applyPalette(p paletteDef) {
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.title)
	usageStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.usage)
	labelStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.label)
	itemStyle = lipgloss.NewStyle().
		Foreground(p.item)
	mutedStyle = lipgloss.NewStyle().
		Foreground(p.muted)
	warnStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.warn)
	errorStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.errorColor)
	panelStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.panelBorder).
		Padding(0, 1)
	tableHeaderStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.tableHeader).
		Background(p.tableHeaderBg)
	tableCellStyle = lipgloss.NewStyle().
		Foreground(p.tableCell)
	tableAltCellStyle = lipgloss.NewStyle().
		Foreground(p.tableCell).
		Background(p.tableAltBg)
	tableSeparatorStyle = lipgloss.NewStyle().
		Foreground(p.tableSep)
}
