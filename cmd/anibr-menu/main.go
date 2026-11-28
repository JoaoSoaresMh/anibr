package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JoaoSoaresMh/anibr/internal/menu"
	"github.com/JoaoSoaresMh/anibr/internal/ui"
)

func main() {
	os.Exit(run())
}

func run() int {
	inv, err := menu.ParseInvocation(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "anibr-menu:", err)
		return 2
	}

	items, err := readItems()
	if err != nil {
		fmt.Fprintln(os.Stderr, "anibr-menu:", err)
		return 1
	}

	// Caminho não interativo usado pelos testes de contrato.
	if inv.HasFilter {
		idx := menu.Filter(items, inv.Filter)
		if len(idx) == 0 {
			return 1
		}
		out := make([]string, 0, len(idx))
		for _, i := range idx {
			out = append(out, items[i])
		}
		if err := menu.EmitSelection(os.Stdout, out); err != nil {
			return 1
		}
		return 0
	}

	// stdin vazio: o ani-cli espera uma query (tela de busca).
	if len(items) == 0 {
		if inv.Screen != menu.ScreenSearch {
			return 1
		}
		query, err := menu.ReadText(os.Stdin)
		if err != nil || strings.TrimSpace(query) == "" {
			return 1
		}
		fmt.Println(query)
		return 0
	}

	input, output, closeTTY, err := openTTY()
	if err != nil {
		fmt.Fprintln(os.Stderr, "anibr-menu: terminal indisponível:", err)
		return 1
	}
	defer closeTTY()

	program := tea.NewProgram(
		ui.New(inv, items),
		tea.WithInput(input),
		tea.WithOutput(output),
		tea.WithAltScreen(),
	)
	final, err := program.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "anibr-menu:", err)
		return 1
	}

	m, ok := final.(ui.Model)
	if !ok || m.Cancelled() || len(m.Result()) == 0 {
		return 1
	}
	if err := menu.EmitSelection(os.Stdout, m.Result()); err != nil {
		return 1
	}
	return 0
}

// readItems só lê stdin quando ele é um pipe/arquivo; num terminal não há itens.
func readItems() ([]string, error) {
	info, err := os.Stdin.Stat()
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeCharDevice != 0 {
		return nil, nil
	}
	return menu.ReadItems(os.Stdin)
}

// openTTY usa /dev/tty para desenhar quando o stdin carrega os itens.
func openTTY() (io.Reader, io.Writer, func(), error) {
	if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		return os.Stdin, os.Stdout, func() {}, nil
	}
	f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, nil, nil, err
	}
	return f, f, func() { _ = f.Close() }, nil
}
