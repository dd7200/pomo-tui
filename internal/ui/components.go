package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderProgressBar(width int, progress float64, color lipgloss.Color) string {
	if width < 4 {
		width = 4
	}
	filled := int(float64(width) * progress)
	if filled > width {
		filled = width
	}
	empty := width - filled

	filledStyle := lipgloss.NewStyle().Foreground(color)
	emptyStyle := lipgloss.NewStyle().Foreground(dimColor)

	bar := filledStyle.Render(strings.Repeat("█", filled)) +
		emptyStyle.Render(strings.Repeat("░", empty))
	return bar
}

func renderHelpBar(keys [][]string, width int) string {
	var parts []string
	keyStyle := lipgloss.NewStyle().Foreground(textColor).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(mutedColor)
	sepStyle := lipgloss.NewStyle().Foreground(dimColor)

	for i, kv := range keys {
		part := keyStyle.Render(kv[0]) + " " + descStyle.Render(kv[1])
		if i < len(keys)-1 {
			part += sepStyle.Render("  │  ")
		}
		parts = append(parts, part)
	}

	line := strings.Join(parts, "")
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(line)
}
