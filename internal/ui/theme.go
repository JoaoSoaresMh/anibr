package ui

import "github.com/charmbracelet/lipgloss"

// Paleta Ayaka, a mesma do kitty, para a UI não destoar do terminal.
var (
	colBg     = lipgloss.Color("#36283d")
	colFg     = lipgloss.Color("#cedaeb")
	colAccent = lipgloss.Color("#8BB8E9")
	colBorder = lipgloss.Color("#60486d")
	colMarker = lipgloss.Color("#a9e0b4")
	colHeader = lipgloss.Color("#b8c6da")
	colMuted  = lipgloss.Color("#7d8598")
)

var (
	styleTopBar = lipgloss.NewStyle().
			Background(colBorder).
			Foreground(colHeader).
			Bold(true)

	styleBrand = lipgloss.NewStyle().
			Background(colBorder).
			Foreground(colAccent).
			Bold(true)

	styleMuted = lipgloss.NewStyle().Foreground(colMuted)
	styleFg    = lipgloss.NewStyle().Foreground(colFg)
	styleTitle = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styleMark  = lipgloss.NewStyle().Foreground(colMarker)
	styleError = lipgloss.NewStyle().Foreground(lipgloss.Color("#e07a7a"))

	stylePanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorder)

	stylePanelFocus = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colAccent)

	styleSelected = lipgloss.NewStyle().
			Background(colAccent).
			Foreground(colBg).
			Bold(true)

	styleCursorBar = lipgloss.NewStyle().
			Background(colAccent).
			Foreground(colBg)

	styleCursor = lipgloss.NewStyle().Reverse(true)
)
