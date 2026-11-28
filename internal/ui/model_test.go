package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JoaoSoaresMh/anibr/internal/menu"
)

func runeKey(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func animes() menu.Invocation {
	inv, _ := menu.ParseInvocation([]string{"Select anime: "})
	return inv
}

func episodes() menu.Invocation {
	inv, _ := menu.ParseInvocation([]string{"Select episode: "})
	return inv
}

func sized(m Model) Model {
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return next.(Model)
}

func send(m Model, keys ...tea.KeyMsg) Model {
	for _, k := range keys {
		next, _ := m.Update(k)
		m = next.(Model)
	}
	return m
}

func TestFilterAndChoose(t *testing.T) {
	m := New(animes(), []string{"1 Naruto", "2 Naruto: Shippuden", "3 Boruto"})
	m = send(m, runeKey("s"), runeKey("h"), runeKey("i"), runeKey("p"))

	if len(m.visible) != 1 || m.visible[0] != 1 {
		t.Fatalf("visíveis = %v", m.visible)
	}

	m = send(m, tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.Result()) != 1 || m.Result()[0] != "2 Naruto: Shippuden" {
		t.Errorf("resultado = %q", m.Result())
	}
	if m.Cancelled() {
		t.Error("não deveria estar cancelado")
	}
}

func TestEscClearsThenLeavesSearch(t *testing.T) {
	m := New(animes(), []string{"1 Naruto", "2 Bleach"})
	m = send(m, runeKey("x"))
	if m.query != "x" {
		t.Fatalf("query = %q", m.query)
	}

	m = send(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.query != "" || !m.search {
		t.Fatalf("primeiro esc deve limpar a busca: query=%q search=%v", m.query, m.search)
	}

	m = send(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.search {
		t.Fatal("segundo esc deve entrar em navegação")
	}
	if m.Cancelled() {
		t.Fatal("ainda não deveria cancelar")
	}

	m = send(m, runeKey("q"))
	if !m.Cancelled() || len(m.Result()) != 0 {
		t.Errorf("q deve cancelar: cancel=%v result=%q", m.Cancelled(), m.Result())
	}
}

func TestNavigationKeys(t *testing.T) {
	m := New(animes(), []string{"1 A", "2 B", "3 C"})
	m = send(m, tea.KeyMsg{Type: tea.KeyEsc}) // navegação
	m = send(m, runeKey("j"), runeKey("j"))
	if m.cursor != 2 {
		t.Fatalf("cursor = %d", m.cursor)
	}
	m = send(m, runeKey("k"))
	if m.cursor != 1 {
		t.Fatalf("cursor = %d", m.cursor)
	}
	m = send(m, runeKey("G"))
	if m.cursor != 2 {
		t.Fatalf("G levou a %d", m.cursor)
	}
	m = send(m, runeKey("g"))
	if m.cursor != 0 {
		t.Fatalf("g levou a %d", m.cursor)
	}
}

func TestEpisodeMarksEmitInOriginalOrder(t *testing.T) {
	m := New(episodes(), []string{"1", "2", "3", "4"})
	// marca 3 primeiro, depois 1
	m = send(m,
		tea.KeyMsg{Type: tea.KeyDown},
		tea.KeyMsg{Type: tea.KeyDown},
		tea.KeyMsg{Type: tea.KeyTab}, // marca "3", cursor 3
	)
	m = send(m,
		tea.KeyMsg{Type: tea.KeyCtrlP},
		tea.KeyMsg{Type: tea.KeyCtrlP},
		tea.KeyMsg{Type: tea.KeyCtrlP},
		tea.KeyMsg{Type: tea.KeyTab}, // marca "1", cursor 1
		tea.KeyMsg{Type: tea.KeyEnter},
	)
	want := []string{"1", "3"}
	if len(m.Result()) != len(want) || m.Result()[0] != want[0] || m.Result()[1] != want[1] {
		t.Errorf("resultado = %q, quer %q", m.Result(), want)
	}
}

func TestMarksDisabledOutsideEpisodes(t *testing.T) {
	m := New(animes(), []string{"1 A", "2 B"})
	m = send(m, tea.KeyMsg{Type: tea.KeyTab})
	if len(m.marks) != 0 {
		t.Errorf("marcas = %v", m.marks)
	}
}

func TestEmptyResultDoesNotChoose(t *testing.T) {
	m := New(animes(), []string{"1 Naruto"})
	m = send(m, runeKey("z"), runeKey("z"))
	if len(m.visible) != 0 {
		t.Fatalf("visíveis = %v", m.visible)
	}
	m = send(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.done || len(m.Result()) != 0 {
		t.Errorf("não deveria escolher: done=%v result=%q", m.done, m.Result())
	}
}

func TestHelpOverlayToggles(t *testing.T) {
	m := sized(New(animes(), []string{"1 Naruto", "2 Bleach"}))
	m = send(m, tea.KeyMsg{Type: tea.KeyEsc}, runeKey("?"))
	if !m.help {
		t.Fatal("? deveria abrir a ajuda")
	}
	m = send(m, runeKey("j"))
	if m.help {
		t.Fatal("qualquer tecla deveria fechar a ajuda")
	}
}

func TestViewRendersPanels(t *testing.T) {
	m := sized(New(animes(), []string{"1 Naruto", "2 Naruto: Shippuden"}))
	view := m.View()
	for _, want := range []string{"ani-cli", "Detalhes", "Animes", "filtrar"} {
		if !strings.Contains(view, want) {
			t.Errorf("view não contém %q", want)
		}
	}

	narrow := sized(New(animes(), []string{"1 Naruto"}))
	narrow.width = 40
	if v := narrow.View(); !strings.Contains(v, "ani-cli") {
		t.Error("view estreita não renderizou")
	}
}

func TestGenreScreen(t *testing.T) {
	inv, _ := menu.ParseInvocation([]string{"Select genre: "})
	m := sized(New(inv, []string{"Action", "Romance", "Slice of Life"}))
	view := m.View()
	for _, want := range []string{"Gêneros", "Gênero", "gênero"} {
		if !strings.Contains(view, want) {
			t.Errorf("view de gênero não contém %q", want)
		}
	}
}

func TestViewRespectsTerminalWidth(t *testing.T) {
	long := "1 " + strings.Repeat("Titulo Gigante ", 30)
	for _, width := range []int{100, 64, 40, 30} {
		m := New(animes(), []string{long, "2 Curto"})
		m.width, m.height = width, 24
		for _, line := range strings.Split(m.View(), "\n") {
			if w := lipgloss.Width(line); w > width {
				t.Errorf("largura %d: linha com %d colunas: %q", width, w, line)
			}
		}
	}
}
