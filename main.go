package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/abdourekik/trendhq/internal/config"
	"github.com/abdourekik/trendhq/internal/ui"
)

func main() {
	cfg := config.Default()
	m := ui.NewModel(cfg)

	p := tea.NewProgram(m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
