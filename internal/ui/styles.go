package ui

import "github.com/charmbracelet/lipgloss"

var (
	colorPrimary  = lipgloss.Color("#7C3AED")
	colorAccent   = lipgloss.Color("#A78BFA")
	colorMuted    = lipgloss.Color("#6B7280")
	colorDim      = lipgloss.Color("#374151")
	colorGreen    = lipgloss.Color("#34D399")
	colorYellow   = lipgloss.Color("#FBBF24")
	colorRed      = lipgloss.Color("#F87171")
	colorBg       = lipgloss.Color("#0F0F1A")
	colorSelected = lipgloss.Color("#1E1B4B")

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent)

	styleTabActive = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(colorPrimary).
			Padding(0, 2)

	styleTabInactive = lipgloss.NewStyle().
				Foreground(colorMuted).
				Padding(0, 2)

	styleItem = lipgloss.NewStyle().
			Padding(0, 1)

	styleItemSelected = lipgloss.NewStyle().
				Background(colorSelected).
				Padding(0, 1)

	styleMeta = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleStars = lipgloss.NewStyle().
			Foreground(colorYellow)

	styleScore = lipgloss.NewStyle().
			Foreground(colorGreen)

	styleLang = lipgloss.NewStyle().
			Foreground(colorAccent)

	styleTag = lipgloss.NewStyle().
			Foreground(colorPrimary)

	styleStatus = lipgloss.NewStyle().
			Foreground(colorMuted).
			Padding(0, 1)

	styleError = lipgloss.NewStyle().
			Foreground(colorRed)

	styleHelp = lipgloss.NewStyle().
			Foreground(colorDim)

	styleDivider = lipgloss.NewStyle().
			Foreground(colorDim)

	styleBorder = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(colorDim)
)
