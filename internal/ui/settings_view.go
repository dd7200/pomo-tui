package ui

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

const (
	settingFocus = iota
	settingBreak
	settingLongBreak
	settingCycles
	settingNotify
	settingCount
)

var settingLabels = []string{
	"Focus Duration (min)",
	"Break Duration (min)",
	"Long Break Duration (min)",
	"Cycles Before Long Break",
	"Notifications",
}

func (m Model) settingsView() string {
	w, h := m.width, m.height
	if w == 0 || h == 0 {
		return "Loading..."
	}

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFD700")).
		Bold(true).
		MarginBottom(1)

	title := titleStyle.Render("⚙  SETTINGS")

	labelStyle := lipgloss.NewStyle().Foreground(mutedColor).Width(28).Align(lipgloss.Right).MarginRight(2)
	activeLabel := lipgloss.NewStyle().Foreground(textColor).Width(28).Align(lipgloss.Right).MarginRight(2).Bold(true)

	var rows []string
	for i := 0; i < settingCount; i++ {
		ls := labelStyle
		if i == m.settingsFocus {
			ls = activeLabel
		}

		var value string
		if i == settingNotify {
			if m.cfg.NotifyEnabled {
				if i == m.settingsFocus {
					value = lipgloss.NewStyle().Foreground(lipgloss.Color("#4ECDC4")).Render("● ON")
				} else {
					value = lipgloss.NewStyle().Foreground(mutedColor).Render("● ON")
				}
			} else {
				if i == m.settingsFocus {
					value = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Render("○ OFF")
				} else {
					value = lipgloss.NewStyle().Foreground(mutedColor).Render("○ OFF")
				}
			}
		} else {
			value = m.settingsInputs[i].View()
		}

		row := lipgloss.JoinHorizontal(lipgloss.Center, ls.Render(settingLabels[i]), value)
		rows = append(rows, row)
	}

	form := lipgloss.JoinVertical(lipgloss.Left, rows...)

	// Validation error
	errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B"))
	var errMsg string
	if m.settingsErr != "" {
		errMsg = errStyle.Render(m.settingsErr)
	}

	helpKeys := [][]string{{"tab", "next"}, {"space", "toggle"}, {"enter", "save"}, {"esc", "cancel"}}
	helpBar := renderHelpBar(helpKeys, w)

	content := lipgloss.JoinVertical(lipgloss.Center,
		"",
		title,
		"",
		form,
		"",
		errMsg,
	)

	centered := lipgloss.Place(w, h-2, lipgloss.Center, lipgloss.Center, content)
	return centered + "\n" + helpBar
}

func (m *Model) initSettingsInputs() {
	m.settingsInputs = make([]textinput.Model, 4)
	values := []string{
		fmt.Sprintf("%d", m.cfg.FocusMinutes),
		fmt.Sprintf("%d", m.cfg.BreakMinutes),
		fmt.Sprintf("%d", m.cfg.LongBreakMinutes),
		fmt.Sprintf("%d", m.cfg.CyclesBeforeLong),
	}
	placeholders := []string{"25", "5", "15", "4"}

	for i := 0; i < 4; i++ {
		ti := textinput.New()
		ti.SetValue(values[i])
		ti.Placeholder = placeholders[i]
		ti.CharLimit = 3
		ti.Width = 6
		if i == 0 {
			ti.Focus()
		}
		m.settingsInputs[i] = ti
	}
	m.settingsFocus = 0
	m.settingsErr = ""
}

func (m *Model) saveSettings() bool {
	vals := make([]int, 4)
	for i := 0; i < 4; i++ {
		v, err := strconv.Atoi(m.settingsInputs[i].Value())
		if err != nil || v < 1 {
			m.settingsErr = fmt.Sprintf("%s must be a positive number", settingLabels[i])
			return false
		}
		vals[i] = v
	}
	m.cfg.FocusMinutes = vals[0]
	m.cfg.BreakMinutes = vals[1]
	m.cfg.LongBreakMinutes = vals[2]
	m.cfg.CyclesBeforeLong = vals[3]
	_ = m.cfg.Save()
	m.settingsErr = ""
	return true
}
