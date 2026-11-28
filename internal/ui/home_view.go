package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/JoaoSoaresMh/anibr/internal/miruro"
	"github.com/JoaoSoaresMh/anibr/internal/store"
)

var (
	styleChip       = lipgloss.NewStyle().Foreground(colHeader)
	styleChipActive = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
)

// View desenha a home.
func (m HomeModel) View() string {
	if m.detail != nil {
		return m.detail.View()
	}
	if m.help {
		return m.homeHelpView()
	}
	l := m.layout()
	lines := []string{
		m.homeTopBar(l.Width),
		m.homeSearchLine(l.Width),
		m.homeTabsLine(l),
		m.homeChipsLine(l),
		styleMuted.Render(strings.Repeat("─", l.Width)),
	}
	body := m.homeBody(l)
	footer := styleMuted.Render(fit(m.homeFooter(), l.Width))
	return strings.Join(append(lines, body, footer), "\n")
}

func (m HomeModel) homeTopBar(width int) string {
	left := styleBrand.Render(" AniBr ") + styleTopBar.Render("  ·  Início ")
	right := styleTopBar.Render(m.headerRight())
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return fit(left+styleTopBar.Render(strings.Repeat(" ", gap))+right, width)
}

func (m HomeModel) homeSearchLine(width int) string {
	cursor := ""
	if m.searching {
		cursor = styleCursor.Render(" ")
	}
	content := styleTitle.Render("❯ ")
	if m.query == "" {
		content += styleMuted.Render("buscar anime, gênero…")
	} else {
		content += styleFg.Render(m.query)
	}
	content += cursor

	rightText := "/ buscar "
	switch {
	case m.loading:
		rightText = "carregando… "
	case m.searching:
		rightText = "⏎ buscar "
	}
	right := styleMuted.Render(rightText)
	gap := width - lipgloss.Width(content) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return fit(content+strings.Repeat(" ", gap)+right, width)
}

func (m HomeModel) homeTabsLine(l homeLayout) string {
	var b strings.Builder
	b.WriteString(" ")
	for i, tab := range []HomeTab{HomeContinue, HomePopular, HomeNew, HomeGenres} {
		label := " " + m.tabLabel(tab) + " "
		if m.tab == tab {
			b.WriteString(styleSelected.Render(label))
		} else {
			b.WriteString(styleChip.Render(label))
		}
		if i < 3 {
			b.WriteString(" ")
		}
	}
	return fit(b.String(), l.Width)
}

func (m HomeModel) homeChipsLine(l homeLayout) string {
	genreStyle := styleChip
	if m.genre != "" {
		genreStyle = styleChipActive
	}
	orderStyle := styleChip
	if m.order != HomeOrderPopular {
		orderStyle = styleChipActive
	}
	line := " " +
		genreStyle.Render(" Gênero: "+m.genreLabel()+" ") + " " +
		orderStyle.Render(" Ordem: "+m.orderLabel()+" ") + " " +
		styleChipActive.Render(" Idioma: "+store.LanguageLabel(m.language)+" ")
	return fit(line, l.Width)
}

func (m HomeModel) homeBody(l homeLayout) string {
	listInner := l.ListX1 - l.ListX0 - 2
	if listInner < 1 {
		listInner = 1
	}

	lines := make([]string, 0, l.RowCount)
	if l.Total == 0 {
		message := "nenhum resultado"
		switch {
		case m.loading:
			message = "carregando…"
		case m.err != nil:
			message = miruro.DescribeError(m.err)
		case m.tab == HomeContinue:
			message = "sem histórico ainda"
		}
		lines = append(lines, styleMuted.Render(fit("  "+message, listInner)))
		for len(lines) < l.RowCount {
			lines = append(lines, strings.Repeat(" ", listInner))
		}
	} else {
		for i := 0; i < l.RowCount; i++ {
			index := l.Start + i
			if index >= l.Total {
				lines = append(lines, strings.Repeat(" ", listInner))
				continue
			}
			line := fit("  "+m.homeRowText(index), listInner)
			if index == m.cursor {
				line = styleSelected.Render(fit("▸ "+m.homeRowText(index), listInner))
			}
			lines = append(lines, line)
		}
	}

	list := stylePanelFocus.Width(listInner).Height(l.RowCount).Render(strings.Join(lines, "\n"))
	if l.DetailX1 <= l.DetailX0 {
		return list
	}

	detailInner := l.DetailX1 - l.DetailX0 - 2
	if detailInner < 1 {
		detailInner = 1
	}
	detail := stylePanel.Width(detailInner).Height(l.RowCount).Render(m.homeDetail(detailInner, l.RowCount))
	return lipgloss.JoinHorizontal(lipgloss.Top, list, " ", detail)
}

func (m HomeModel) homeRowText(index int) string {
	switch m.tab {
	case HomeContinue:
		if index < 0 || index >= len(m.history) {
			return ""
		}
		entry := m.history[index]
		text := entry.Title
		if entry.Episode != "" {
			text += "  ·  ep. " + entry.Episode
		}
		return text
	case HomeGenres:
		if index == 0 {
			return "Todos"
		}
		if index-1 < len(m.genres) {
			return m.genres[index-1]
		}
		return ""
	default:
		items := m.sortedItems()
		if index < 0 || index >= len(items) {
			return ""
		}
		anime := items[index]
		parts := []string{anime.Title}
		if m.tab == HomeNew && !anime.StartDate.IsZero() {
			parts = append(parts, anime.StartDate.Format("02/01"))
		}
		if anime.Year > 0 {
			parts = append(parts, fmt.Sprintf("%d", anime.Year))
		}
		if anime.Score > 0 {
			parts = append(parts, fmt.Sprintf("★%d", anime.Score))
		}
		if anime.EpisodeCount > 0 {
			parts = append(parts, fmt.Sprintf("%d eps", anime.EpisodeCount))
		}
		return strings.Join(parts, "  ·  ")
	}
}

func (m HomeModel) homeDetail(width, rows int) string {
	label := func(key, value string) string {
		return styleMuted.Render(key) + "  " + styleFg.Render(value)
	}

	var text string
	switch m.tab {
	case HomeContinue:
		entry, ok := m.currentHistory()
		if !ok {
			text = styleMuted.Render("Nada no histórico.")
		} else {
			text = styleTitle.Render(entry.Title) + "\n\n"
			if entry.Episode != "" {
				text += label("Episódio", entry.Episode) + "\n\n"
			}
			text += styleMuted.Render("⏎ continuar no ani-cli")
		}
	case HomeGenres:
		genre := m.currentGenre()
		if genre == "" {
			genre = "Todos"
		}
		text = styleTitle.Render("Gênero") + "\n\n" +
			label("Nome", genre) + "\n\n" +
			styleMuted.Render("⏎ ver animes deste gênero")
	default:
		anime, ok := m.currentAnime()
		if !ok {
			if m.loading {
				text = styleMuted.Render("carregando…")
			} else if m.err != nil {
				text = styleError.Render(miruro.DescribeError(m.err))
			} else {
				text = styleMuted.Render("Nenhum resultado.")
			}
			break
		}
		text = styleTitle.Render(anime.Title) + "\n\n"
		var meta []string
		if anime.Format != "" {
			meta = append(meta, anime.Format)
		}
		if m.tab == HomeNew && !anime.StartDate.IsZero() {
			meta = append(meta, "Lançamento "+anime.StartDate.Format("02/01/2006"))
		}
		if anime.Year > 0 {
			meta = append(meta, fmt.Sprintf("%d", anime.Year))
		}
		if anime.Score > 0 {
			meta = append(meta, fmt.Sprintf("★%d", anime.Score))
		}
		if anime.EpisodeCount > 0 {
			meta = append(meta, fmt.Sprintf("%d episódios", anime.EpisodeCount))
		}
		if len(meta) > 0 {
			text += styleMuted.Render(strings.Join(meta, " · ")) + "\n\n"
		}
		text += styleMuted.Render("⏎ abrir no ani-cli") + "\n\n"
		if anime.Description != "" {
			text += styleFg.Render(anime.Description)
		}
	}

	lines := wrap(text, width)
	if len(lines) > rows {
		lines = lines[:rows]
	}
	for len(lines) < rows {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (m HomeModel) homeFooter() string {
	switch {
	case m.status != "":
		return " " + m.status + " · q sair "
	case m.err != nil:
		return " r tentar de novo · / buscar · q sair "
	case m.loading:
		return " carregando… · q sair "
	case m.searching:
		return " esc sair da busca · ↑↓ mover · ⏎ buscar "
	default:
		return " ↑↓ mover · ⏎ abrir · / buscar · Tab seções · o ordem · l idioma · ? ajuda · q sair "
	}
}

func (m HomeModel) homeHelpView() string {
	rows := [][2]string{
		{"↑ ↓ / j k", "mover"},
		{"/ ou i", "buscar"},
		{"Tab / 1 2 3 4", "seções"},
		{"⏎", "abrir / ver gênero"},
		{"o / l", "ordenação / idioma"},
		{"r", "recarregar"},
		{"?", "esta ajuda"},
		{"q / esc", "sair"},
	}
	var b strings.Builder
	b.WriteString(styleTitle.Render("Atalhos") + "\n\n")
	for _, row := range rows {
		b.WriteString(styleAccentKey(row[0]) + "  " + styleFg.Render(row[1]) + "\n")
	}
	b.WriteString("\n" + styleMuted.Render("Mouse: clique seleciona; clique de novo abre; roda rola."))
	b.WriteString("\n" + styleMuted.Render("qualquer tecla fecha"))

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colAccent).
		Padding(1, 3).
		Render(strings.TrimRight(b.String(), "\n"))

	w, h := m.dims()
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}
