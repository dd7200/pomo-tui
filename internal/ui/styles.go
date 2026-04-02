package ui

import "github.com/charmbracelet/lipgloss"

type phaseTheme struct {
	Primary   lipgloss.Color
	Secondary lipgloss.Color
	Accent    lipgloss.Color
}

var (
	focusTheme = phaseTheme{
		Primary:   lipgloss.Color("#FF6B6B"),
		Secondary: lipgloss.Color("#FF8E8E"),
		Accent:    lipgloss.Color("#FFA07A"),
	}
	breakTheme = phaseTheme{
		Primary:   lipgloss.Color("#4ECDC4"),
		Secondary: lipgloss.Color("#6ED9D2"),
		Accent:    lipgloss.Color("#45B7AA"),
	}
	longBreakTheme = phaseTheme{
		Primary:   lipgloss.Color("#7B68EE"),
		Secondary: lipgloss.Color("#9588F0"),
		Accent:    lipgloss.Color("#6A5ACD"),
	}

	mutedColor = lipgloss.Color("#666666")
	dimColor   = lipgloss.Color("#444444")
	textColor  = lipgloss.Color("#FAFAFA")
	bgColor    = lipgloss.Color("#1A1A2E")
)
