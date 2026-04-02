package ui

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/dd7200/pomo-tui/internal/config"
	"github.com/dd7200/pomo-tui/internal/notify"
	"github.com/dd7200/pomo-tui/internal/timer"
)

type screen int

const (
	screenTimer screen = iota
	screenSettings
	screenQuitConfirm
)

type tickMsg time.Time

type Model struct {
	timer          *timer.Timer
	cfg            config.Config
	screen         screen
	width          int
	height         int
	settingsInputs []textinput.Model
	settingsFocus  int
	settingsErr    string
}

func New(cfg config.Config) Model {
	return Model{
		timer:  timer.New(cfg),
		cfg:    cfg,
		screen: screenTimer,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		if m.timer.State == timer.StateRunning {
			completed := m.timer.Tick()
			if completed && m.cfg.NotifyEnabled {
				notify.PhaseComplete(m.timer.Phase.String())
			}
			return m, tickCmd()
		}
		return m, nil

	case tea.KeyMsg:
		// ctrl+c always quits immediately
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		if m.screen == screenQuitConfirm {
			return m.updateQuitConfirm(msg)
		}
		if m.screen == screenSettings {
			return m.updateSettings(msg)
		}
		return m.updateTimer(msg)
	}
	return m, nil
}

func (m Model) updateQuitConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y", "enter":
		return m, tea.Quit
	default:
		m.screen = screenTimer
	}
	return m, nil
}

func (m Model) updateTimer(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		m.screen = screenQuitConfirm
		return m, nil
	case " ":
		m.timer.Toggle()
		if m.timer.State == timer.StateRunning {
			return m, tickCmd()
		}
		return m, nil
	case "r":
		m.timer.Reset()
		return m, nil
	case "s":
		m.screen = screenSettings
		m.initSettingsInputs()
		return m, m.settingsInputs[0].Focus()
	case "enter":
		if m.timer.State == timer.StateComplete {
			m.timer.NextPhase(m.cfg)
			return m, nil
		}
	case "n":
		m.timer.NextPhase(m.cfg)
		return m, nil
	}
	return m, nil
}

func (m Model) updateSettings(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenTimer
		return m, nil
	case "enter":
		if m.saveSettings() {
			m.screen = screenTimer
			// Update timer total cycles in case it changed
			m.timer.TotalCycles = m.cfg.CyclesBeforeLong
		}
		return m, nil
	case "tab", "down":
		if m.settingsFocus < len(m.settingsInputs) {
			m.settingsInputs[m.settingsFocus].Blur()
		}
		m.settingsFocus = (m.settingsFocus + 1) % settingCount
		if m.settingsFocus < len(m.settingsInputs) {
			return m, m.settingsInputs[m.settingsFocus].Focus()
		}
		return m, nil
	case "shift+tab", "up":
		if m.settingsFocus < len(m.settingsInputs) {
			m.settingsInputs[m.settingsFocus].Blur()
		}
		m.settingsFocus = (m.settingsFocus - 1 + settingCount) % settingCount
		if m.settingsFocus < len(m.settingsInputs) {
			return m, m.settingsInputs[m.settingsFocus].Focus()
		}
		return m, nil
	case " ":
		if m.settingsFocus == settingNotify {
			m.cfg.NotifyEnabled = !m.cfg.NotifyEnabled
			return m, nil
		}
	}

	// Pass to active text input
	if m.settingsFocus < len(m.settingsInputs) {
		var cmd tea.Cmd
		m.settingsInputs[m.settingsFocus], cmd = m.settingsInputs[m.settingsFocus].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) View() string {
	switch m.screen {
	case screenSettings:
		return m.settingsView()
	case screenQuitConfirm:
		return m.quitConfirmView()
	default:
		return m.timerView()
	}
}

func (m Model) quitConfirmView() string {
	w, h := m.width, m.height

	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Bold(true)
	bodyStyle := lipgloss.NewStyle().Foreground(textColor)
	hintStyle := lipgloss.NewStyle().Foreground(mutedColor)

	content := lipgloss.JoinVertical(lipgloss.Center,
		titleStyle.Render("Quit pomo-tui?"),
		"",
		bodyStyle.Render("Your session progress will be lost."),
		"",
		hintStyle.Render("y / enter  confirm    any other key  cancel"),
	)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF6B6B")).
		Padding(1, 4).
		Render(content)

	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}
