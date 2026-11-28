package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JoaoSoaresMh/anibr/internal/menu"
)

// Model é o estado da TUI. Ele nunca escreve no stdout: a seleção é
// devolvida por Result() e impressa pelo main depois que o programa sai.
type Model struct {
	inv     menu.Invocation
	items   []string
	visible []int
	marks   map[int]bool

	cursor int
	offset int
	query  string
	search bool // true = digitação/filtro; false = navegação
	help   bool
	done   bool
	cancel bool
	result []string
	width  int
	height int
}

// New cria o modelo já com o filtro aplicado.
func New(inv menu.Invocation, items []string) Model {
	m := Model{
		inv:    inv,
		items:  items,
		marks:  make(map[int]bool),
		search: true,
	}
	m.recompute()
	return m
}

// Result devolve a seleção (nil se cancelado).
func (m Model) Result() []string { return m.result }

// Cancelled informa se o usuário saiu sem escolher.
func (m Model) Cancelled() bool { return m.cancel }

func (m Model) Init() tea.Cmd { return nil }

func (m *Model) recompute() {
	m.visible = menu.Filter(m.items, m.query)
	m.clampCursor()
	m.clampOffset()
}

func (m *Model) clampCursor() {
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *Model) clampOffset() {
	rows := m.rows()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+rows {
		m.offset = m.cursor - rows + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m *Model) move(delta int) {
	if len(m.visible) == 0 {
		return
	}
	m.cursor += delta
	m.clampCursor()
	m.clampOffset()
}

func (m *Model) toggleMark() {
	if !m.inv.Multi || len(m.visible) == 0 {
		return
	}
	idx := m.visible[m.cursor]
	if m.marks[idx] {
		delete(m.marks, idx)
	} else {
		m.marks[idx] = true
	}
}

func (m Model) choose() (tea.Model, tea.Cmd) {
	if len(m.visible) == 0 {
		return m, nil
	}
	if len(m.marks) > 0 {
		for i, item := range m.items {
			if m.marks[i] {
				m.result = append(m.result, item)
			}
		}
	} else {
		m.result = []string{m.items[m.visible[m.cursor]]}
	}
	m.done = true
	return m, tea.Quit
}

func (m Model) quit() (tea.Model, tea.Cmd) {
	m.cancel = true
	m.done = true
	return m, tea.Quit
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampOffset()
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.help {
		m.help = false
		return m, nil
	}

	key := msg.String()
	// Dois Esc no mesmo buffer chegam como alt+esc; tratamos como Esc.
	if key == "alt+esc" {
		key = "esc"
	}
	if key == "ctrl+c" {
		return m.quit()
	}

	if m.search {
		switch key {
		case "esc":
			if m.query != "" {
				m.query = ""
				m.recompute()
			} else {
				m.search = false
			}
			return m, nil
		case "enter":
			return m.choose()
		case "up", "ctrl+p", "ctrl+k":
			m.move(-1)
			return m, nil
		case "down", "ctrl+n", "ctrl+j":
			m.move(1)
			return m, nil
		case "pgup":
			m.move(-m.page())
			return m, nil
		case "pgdown":
			m.move(m.page())
			return m, nil
		case "tab":
			m.toggleMark()
			m.move(1)
			return m, nil
		case "ctrl+u":
			m.query = ""
			m.recompute()
			return m, nil
		case "backspace":
			if m.query != "" {
				r := []rune(m.query)
				m.query = string(r[:len(r)-1])
				m.recompute()
			}
			return m, nil
		}
		if msg.Type == tea.KeyRunes {
			m.query += string(msg.Runes)
			m.recompute()
		}
		return m, nil
	}

	switch key {
	case "q", "esc":
		return m.quit()
	case "/", "i", "a":
		m.search = true
	case "j", "down", "ctrl+n":
		m.move(1)
	case "k", "up", "ctrl+p":
		m.move(-1)
	case "g", "home":
		m.cursor = 0
		m.clampOffset()
	case "G", "end":
		m.cursor = len(m.visible) - 1
		m.clampCursor()
		m.clampOffset()
	case "pgup":
		m.move(-m.page())
	case "pgdown":
		m.move(m.page())
	case "enter":
		return m.choose()
	case " ", "tab":
		m.toggleMark()
	case "?":
		m.help = true
	}
	return m, nil
}

func (m Model) page() int {
	p := m.rows() - 1
	if p < 1 {
		p = 1
	}
	return p
}

func (m Model) rows() int {
	h := m.height
	if h <= 0 {
		h = 24
	}
	rows := h - 5
	if rows < 1 {
		rows = 1
	}
	return rows
}

func screenLabel(s menu.Screen) string {
	switch s {
	case menu.ScreenSearch:
		return "Busca"
	case menu.ScreenGenre:
		return "Gêneros"
	case menu.ScreenAnime:
		return "Animes"
	case menu.ScreenEpisode:
		return "Episódios"
	case menu.ScreenQuality:
		return "Qualidade"
	case menu.ScreenPostPlay:
		return "Pós-episódio"
	default:
		return "Menu"
	}
}

// fit corta/expande o texto para exatamente `width` colunas visíveis.
func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	s = lipgloss.NewStyle().MaxWidth(width).Render(s)
	if w := lipgloss.Width(s); w < width {
		s += strings.Repeat(" ", width-w)
	}
	return s
}

// wrap quebra o texto em linhas de até `width` colunas.
func wrap(s string, width int) []string {
	if width <= 0 {
		return nil
	}
	return strings.Split(lipgloss.NewStyle().Width(width).Render(s), "\n")
}

func (m Model) View() string {
	if m.help {
		return m.helpView()
	}

	w, h := m.width, m.height
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}

	bar := m.topBar(w)
	search := m.searchLine(w)

	rows := m.rows()

	listOuter := w
	showDetail := w >= 64
	if showDetail {
		listOuter = w * 62 / 100
		if listOuter < 34 {
			listOuter = 34
		}
	}
	listInner := listOuter - 2
	if listInner < 1 {
		listInner = 1
	}

	list := m.listPanel(listInner, rows, showDetail)

	var body string
	if showDetail {
		detailOuter := w - listOuter - 1
		detailInner := detailOuter - 2
		if detailInner < 1 {
			detailInner = 1
		}
		detail := m.detailPanel(detailInner, rows)
		body = lipgloss.JoinHorizontal(lipgloss.Top, list, " ", detail)
	} else {
		body = list
	}

	footer := styleMuted.Render(fit(m.footer(), w))

	return strings.Join([]string{bar, search, body, footer}, "\n")
}

func (m Model) topBar(w int) string {
	left := styleBrand.Render(" ani-cli ") +
		styleTopBar.Render("  ·  "+screenLabel(m.inv.Screen)+" ")
	count := fmt.Sprintf("%d itens ", len(m.items))
	if len(m.marks) > 0 {
		count = fmt.Sprintf("%d marcados · %d itens ", len(m.marks), len(m.items))
	}
	right := styleTopBar.Render(count)
	gap := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + styleTopBar.Render(strings.Repeat(" ", gap)) + right
}

func (m Model) searchLine(w int) string {
	cursor := ""
	if m.search {
		cursor = styleCursor.Render(" ")
	}
	content := styleTitle.Render("❯ ")
	if m.query == "" {
		content += styleMuted.Render("digite para filtrar…")
	} else {
		content += styleFg.Render(m.query)
	}
	content += cursor

	escaped := fmt.Sprintf("%d/%d ", len(m.visible), len(m.items))
	if m.query != "" {
		escaped = fmt.Sprintf("%d de %d ", len(m.visible), len(m.items))
	}
	right := styleMuted.Render(escaped)
	gap := w - lipgloss.Width(content) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return content + strings.Repeat(" ", gap) + right
}

func (m Model) listPanel(innerW, rows int, focused bool) string {
	lines := make([]string, 0, rows)

	if len(m.visible) == 0 {
		lines = append(lines, styleMuted.Render(fit("  nenhum resultado", innerW)))
		for len(lines) < rows {
			lines = append(lines, strings.Repeat(" ", innerW))
		}
	} else {
		if m.offset > len(m.visible)-rows && len(m.visible) > rows {
			m.offset = len(m.visible) - rows
		}
		end := m.offset + rows
		if end > len(m.visible) {
			end = len(m.visible)
		}
		for i := m.offset; i < end; i++ {
			idx := m.visible[i]
			lines = append(lines, m.rowLine(i == m.cursor, m.marks[idx], m.items[idx], innerW))
		}
		for len(lines) < rows {
			lines = append(lines, strings.Repeat(" ", innerW))
		}
	}

	style := stylePanel
	if focused {
		style = stylePanelFocus
	}
	return style.Width(innerW).Height(rows).Render(strings.Join(lines, "\n"))
}

func (m Model) rowLine(selected, marked bool, item string, width int) string {
	marker := "  "
	switch {
	case selected:
		marker = "▸ "
	case marked:
		marker = "● "
	}
	text := fit(marker+item, width)
	if selected {
		return styleSelected.Render(text)
	}
	if marked {
		return styleMark.Render(marker) + fit(item, width-2)
	}
	return text
}

func (m Model) detailPanel(innerW, rows int) string {
	lines := wrap(styleTitle.Render("Detalhes"), innerW)
	lines = append(lines, wrap(styleMuted.Render(strings.Repeat("─", innerW)), innerW)...)

	if len(m.visible) > 0 {
		item := m.items[m.visible[m.cursor]]
		lines = append(lines, wrap(m.detailBody(item), innerW)...)
	} else {
		lines = append(lines, wrap(styleMuted.Render("Nada selecionado"), innerW)...)
	}

	if len(lines) > rows {
		lines = lines[:rows]
	}
	for len(lines) < rows {
		lines = append(lines, "")
	}
	return stylePanel.Width(innerW).Height(rows).Render(strings.Join(lines, "\n"))
}

func (m Model) detailBody(item string) string {
	label := func(k, v string) string {
		return styleMuted.Render(k) + "  " + styleFg.Render(v)
	}

	switch m.inv.Screen {
	case menu.ScreenGenre:
		return label("Gênero", item) + "\n\n" +
			styleMuted.Render("⏎ lista os animes deste gênero.")
	case menu.ScreenAnime:
		if num, title, ok := strings.Cut(item, " "); ok {
			return label("Índice", num) + "\n" + label("Título", title)
		}
		return label("Seleção", item)
	case menu.ScreenEpisode:
		return label("Episódio", item) + "\n\n" +
			styleMuted.Render("⇥ marca episódios; ⏎ toca o atual.")
	case menu.ScreenQuality:
		return label("Qualidade", item) + "\n\n" +
			styleMuted.Render("⏎ aplica a qualidade escolhida.")
	case menu.ScreenPostPlay:
		title, desc := postPlayInfo(item)
		return label("Ação", title) + "\n\n" + styleFg.Render(desc)
	default:
		return label("Seleção", item)
	}
}

func postPlayInfo(item string) (string, string) {
	switch item {
	case "next":
		return "Próximo episódio", "Avança para o episódio seguinte."
	case "replay":
		return "Repetir", "Toca o episódio atual de novo."
	case "previous":
		return "Episódio anterior", "Volta um episódio."
	case "select":
		return "Escolher episódio", "Reabre a lista de episódios."
	case "change_quality":
		return "Trocar qualidade", "Reabre a seleção de qualidade."
	case "quit":
		return "Sair", "Encerra o ani-cli."
	default:
		return item, "Executa esta ação."
	}
}

func (m Model) footer() string {
	var parts []string
	if m.search {
		parts = []string{"esc limpar/normal", "↑↓ mover", "⏎ selecionar"}
		if m.inv.Multi {
			parts = append(parts, "⇥ marcar")
		}
		parts = append(parts, "ctrl+c sair")
	} else {
		parts = []string{"j/k mover", "/ buscar", "⏎ selecionar"}
		if m.inv.Multi {
			parts = append(parts, "espaço marcar")
		}
		parts = append(parts, "? ajuda", "q/esc sair")
	}
	return " " + strings.Join(parts, " · ") + " "
}

func (m Model) helpView() string {
	rows := [][2]string{
		{"↑ ↓ ou k j", "mover a seleção"},
		{"/ i a", "campo de busca (filtro incremental)"},
		{"⏎", "selecionar"},
		{"⇥ / espaço", "marcar episódio (intervalo com ⏎)"},
		{"esc", "limpar busca / sair"},
		{"?", "esta ajuda"},
		{"q", "sair"},
	}
	var b strings.Builder
	b.WriteString(styleTitle.Render("Atalhos") + "\n\n")
	for _, r := range rows {
		b.WriteString(styleAccentKey(r[0]) + "  " + styleFg.Render(r[1]) + "\n")
	}
	b.WriteString("\n" + styleMuted.Render("qualquer tecla fecha"))

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colAccent).
		Padding(1, 3).
		Render(strings.TrimRight(b.String(), "\n"))

	w, h := m.width, m.height
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}

func styleAccentKey(s string) string {
	return lipgloss.NewStyle().Foreground(colMarker).Bold(true).Render(s)
}
