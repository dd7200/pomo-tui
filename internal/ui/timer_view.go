package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/dd7200/pomo-tui/internal/timer"
)

func (m Model) timerView() string {
	w, h := m.width, m.height
	if w == 0 || h == 0 {
		return "Loading..."
	}

	theme := m.currentTheme()

	// Phase label
	phaseStyle := lipgloss.NewStyle().
		Foreground(theme.Primary).
		Bold(true).
		MarginBottom(1)
	phaseLabel := phaseStyle.Render(m.timer.Phase.String())

	// Big countdown
	timeStr := m.timer.FormatRemaining()
	timeStyle := lipgloss.NewStyle().
		Foreground(textColor).
		Bold(true)

	// ASCII art digits for the countdown
	bigTime := renderBigTime(timeStr, theme.Primary)

	// State indicator
	var stateStr string
	stateStyle := lipgloss.NewStyle().Foreground(theme.Secondary).Italic(true)
	switch m.timer.State {
	case timer.StateIdle:
		stateStr = stateStyle.Render("Ready")
	case timer.StateRunning:
		stateStr = stateStyle.Render("Running")
	case timer.StatePaused:
		stateStr = stateStyle.Render("Paused")
	case timer.StateComplete:
		stateStr = stateStyle.Render("Complete!")
	}
	_ = timeStyle

	// Progress bar
	barWidth := w - 20
	if barWidth > 60 {
		barWidth = 60
	}
	if barWidth < 10 {
		barWidth = 10
	}
	progressBar := renderProgressBar(barWidth, m.timer.Progress(), theme.Primary)

	// Cycle indicator
	cycleStyle := lipgloss.NewStyle().Foreground(mutedColor)
	var dots []string
	for i := 1; i <= m.timer.TotalCycles; i++ {
		if i < m.timer.CurrentCycle {
			dots = append(dots, lipgloss.NewStyle().Foreground(theme.Primary).Render("●"))
		} else if i == m.timer.CurrentCycle {
			dots = append(dots, lipgloss.NewStyle().Foreground(theme.Accent).Render("●"))
		} else {
			dots = append(dots, lipgloss.NewStyle().Foreground(dimColor).Render("○"))
		}
	}
	cycleInfo := cycleStyle.Render(fmt.Sprintf("Cycle %d of %d  ", m.timer.CurrentCycle, m.timer.TotalCycles))
	for _, d := range dots {
		cycleInfo += d + " "
	}

	// Help bar
	var keys [][]string
	switch m.timer.State {
	case timer.StateIdle:
		keys = [][]string{{"space", "start"}, {"n", "skip"}, {"s", "settings"}, {"q", "quit"}}
	case timer.StateRunning:
		keys = [][]string{{"space", "pause"}, {"n", "skip"}, {"r", "reset"}, {"s", "settings"}, {"q", "quit"}}
	case timer.StatePaused:
		keys = [][]string{{"space", "resume"}, {"n", "skip"}, {"r", "reset"}, {"s", "settings"}, {"q", "quit"}}
	case timer.StateComplete:
		keys = [][]string{{"enter", "next"}, {"n", "skip"}, {"r", "reset"}, {"s", "settings"}, {"q", "quit"}}
	}
	helpBar := renderHelpBar(keys, w)

	// Compose
	content := lipgloss.JoinVertical(lipgloss.Center,
		"",
		phaseLabel,
		"",
		bigTime,
		"",
		stateStr,
		"",
		progressBar,
		"",
		cycleInfo,
	)

	// Center content in the terminal
	centered := lipgloss.Place(w, h-2, lipgloss.Center, lipgloss.Center, content)

	// Add help bar at bottom
	return centered + "\n" + helpBar
}

func renderBigTime(timeStr string, color lipgloss.Color) string {
	digits := map[rune][]string{
		'0': {"█████", "█   █", "█   █", "█   █", "█████"},
		'1': {"  ██ ", "   █ ", "   █ ", "   █ ", "  ███"},
		'2': {"█████", "    █", "█████", "█    ", "█████"},
		'3': {"█████", "    █", " ████", "    █", "█████"},
		'4': {"█   █", "█   █", "█████", "    █", "    █"},
		'5': {"█████", "█    ", "█████", "    █", "█████"},
		'6': {"█████", "█    ", "█████", "█   █", "█████"},
		'7': {"█████", "    █", "   █ ", "  █  ", "  █  "},
		'8': {"█████", "█   █", "█████", "█   █", "█████"},
		'9': {"█████", "█   █", "█████", "    █", "█████"},
		':': {"     ", "  █  ", "     ", "  █  ", "     "},
	}

	lines := [5]string{}
	style := lipgloss.NewStyle().Foreground(color).Bold(true)
	gap := "  "

	for _, ch := range timeStr {
		d, ok := digits[ch]
		if !ok {
			continue
		}
		for i := 0; i < 5; i++ {
			if lines[i] != "" {
				lines[i] += gap
			}
			lines[i] += d[i]
		}
	}

	var result string
	for _, l := range lines {
		result += style.Render(l) + "\n"
	}
	return result
}

func (m Model) currentTheme() phaseTheme {
	switch m.timer.Phase {
	case timer.PhaseFocus:
		return focusTheme
	case timer.PhaseBreak:
		return breakTheme
	case timer.PhaseLongBreak:
		return longBreakTheme
	}
	return focusTheme
}
