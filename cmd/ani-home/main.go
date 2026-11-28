package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/joaoh/ani-cli-ui/internal/miruro"
	"github.com/joaoh/ani-cli-ui/internal/store"
	"github.com/joaoh/ani-cli-ui/internal/ui"
)

func main() {
	fetcher, err := miruro.NewFetcher()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ani-home:", err)
		os.Exit(1)
	}

	history, err := store.LoadHistory()
	if err != nil {
		history = nil
	}

	program := tea.NewProgram(
		ui.NewHome(miruro.NewClient(fetcher), history, store.LoadConfig()),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "ani-home:", err)
		os.Exit(1)
	}
}
