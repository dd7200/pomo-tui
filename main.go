package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/dd7200/pomo-tui/internal/config"
	"github.com/dd7200/pomo-tui/internal/ui"
)

func main() {
	cfg := config.Load()
	m := ui.New(cfg)

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
