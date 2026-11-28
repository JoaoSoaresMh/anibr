package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/JoaoSoaresMh/anibr/internal/miruro"
)

type detailRegionKind int

const (
	detailRegionEpisode detailRegionKind = iota
	detailRegionAudio
	detailRegionSub
	detailRegionPlay
	detailRegionBack
)

type detailRegion struct {
	Kind  detailRegionKind
	Index int
	X0    int
	Y0    int
	X1    int
	Y1    int
}

type detailLayout struct {
	Width  int
	Height int

	BodyTop    int
	BodyBottom int
	ListX0     int
	ListX1     int
	OptX0      int
	OptX1      int
	RowCount   int

	Episodes []detailRegion
	Audios   []detailRegion
	Subs     []detailRegion
	Play     detailRegion
	Back     detailRegion
}

func (m DetailModel) dims() (int, int) {
	w, h := m.width, m.height
	if w <= 0 {
		w = 100
	}
	if h <= 0 {
		h = 30
	}
	if w < 40 {
		w = 40
	}
	if h < 16 {
		h = 16
	}
	return w, h
}

func (m DetailModel) layout() detailLayout {
	w, h := m.dims()
	l := detailLayout{Width: w, Height: h}

	l.BodyTop = 3
	l.BodyBottom = h - 1
	l.RowCount = l.BodyBottom - l.BodyTop - 2
	if l.RowCount < 1 {
		l.RowCount = 1
	}

	listOuter := w * 26 / 100
	if listOuter < 20 {
		listOuter = 20
	}
	l.ListX0 = 0
	l.ListX1 = listOuter
	l.OptX0 = listOuter + 1
	l.OptX1 = w

	l.Back = detailRegion{Kind: detailRegionBack, X0: w - 14, Y0: 0, X1: w, Y1: 1}
	if l.Back.X0 < 0 {
		l.Back.X0 = 0
	}

	epX0 := 1
	epX1 := listOuter - 1
	if epX1 <= epX0 {
		epX1 = epX0 + 1
	}
	for i := 0; i < l.RowCount; i++ {
		index := m.epOffset + i
		if index >= len(m.data.Episodes) {
			break
		}
		y := l.BodyTop + 1 + i
		l.Episodes = append(l.Episodes, detailRegion{
			Kind: detailRegionEpisode, Index: index,
			X0: epX0, Y0: y, X1: epX1, Y1: y + 1,
		})
	}

	optX0 := l.OptX0 + 1
	optX1 := l.OptX1 - 1
	if optX1 <= optX0 {
		optX1 = optX0 + 1
	}
	audioY := l.BodyTop + 2
	for i := range m.audios {
		y := audioY + i
		l.Audios = append(l.Audios, detailRegion{
			Kind: detailRegionAudio, Index: i,
			X0: optX0, Y0: y, X1: optX1, Y1: y + 1,
		})
	}
	subY := audioY + len(m.audios) + 2
	for i := range m.subs {
		y := subY + i
		l.Subs = append(l.Subs, detailRegion{
			Kind: detailRegionSub, Index: i,
			X0: optX0, Y0: y, X1: optX1, Y1: y + 1,
		})
	}
	playY := subY + len(m.subs) + 1
	l.Play = detailRegion{Kind: detailRegionPlay, X0: optX0, Y0: playY, X1: optX1, Y1: playY + 1}
	return l
}

func (l detailLayout) hit(x, y int) (detailRegion, bool) {
	regions := []detailRegion{l.Back, l.Play}
	regions = append(regions, l.Episodes...)
	regions = append(regions, l.Audios...)
	regions = append(regions, l.Subs...)
	for _, region := range regions {
		if region.X1 <= region.X0 || region.Y1 <= region.Y0 {
			continue
		}
		if x >= region.X0 && x < region.X1 && y >= region.Y0 && y < region.Y1 {
			return region, true
		}
	}
	return detailRegion{}, false
}

// View desenha o detalhe.
func (m DetailModel) View() string {
	l := m.layout()
	lines := []string{
		m.detailTopBar(l),
		m.detailMeta(l.Width),
		styleMuted.Render(strings.Repeat("─", l.Width)),
	}
	body := m.detailBody(l)
	footer := styleMuted.Render(fit(m.detailFooter(), l.Width))
	return strings.Join(append(lines, body, footer), "\n")
}

func (m DetailModel) detailTopBar(l detailLayout) string {
	title := m.anime.Title
	if title == "" {
		title = "Detalhe"
	}
	left := styleBrand.Render(" AniBr ") + styleTopBar.Render("  ·  "+title+" ")
	right := styleTopBar.Render(" esc voltar ")
	gap := l.Width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	if l.Width < 50 {
		right = styleTopBar.Render(" esc ")
		gap = l.Width - lipgloss.Width(left) - lipgloss.Width(right)
		if gap < 1 {
			gap = 1
		}
	}
	return fit(left+styleTopBar.Render(strings.Repeat(" ", gap))+right, l.Width)
}

func (m DetailModel) detailMeta(width int) string {
	var parts []string
	if m.anime.Format != "" {
		parts = append(parts, m.anime.Format)
	}
	if m.anime.Year > 0 {
		parts = append(parts, fmt.Sprintf("%d", m.anime.Year))
	}
	if m.anime.Score > 0 {
		parts = append(parts, fmt.Sprintf("★%d", m.anime.Score))
	}
	parts = append(parts, fmt.Sprintf("%d episódios", len(m.data.Episodes)))
	parts = append(parts, "preferência: "+chooseLabel(m.language))
	return fit(" "+styleMuted.Render(strings.Join(parts, " · ")), width)
}

func (m DetailModel) detailBody(l detailLayout) string {
	listInner := l.ListX1 - l.ListX0 - 2
	if listInner < 1 {
		listInner = 1
	}
	epLines := make([]string, 0, l.RowCount)
	if len(m.data.Episodes) == 0 {
		message := "sem episódios"
		if m.loading {
			message = "carregando…"
		}
		epLines = append(epLines, styleMuted.Render(fit("  "+message, listInner)))
	}
	for len(epLines) < l.RowCount {
		index := m.epOffset + len(epLines)
		if index >= len(m.data.Episodes) {
			epLines = append(epLines, strings.Repeat(" ", listInner))
			continue
		}
		text := "Episódio " + m.data.Episodes[index]
		line := fit("  "+text, listInner)
		if index == m.epCursor {
			line = styleSelected.Render(fit("▸ "+text, listInner))
		}
		epLines = append(epLines, line)
	}
	list := stylePanelFocus.Width(listInner).Height(l.RowCount).Render(strings.Join(epLines, "\n"))

	optInner := l.OptX1 - l.OptX0 - 2
	if optInner < 1 {
		optInner = 1
	}
	var optLines []string
	if m.loading {
		optLines = append(optLines, styleMuted.Render("carregando watch page…"))
	} else if m.err != nil {
		optLines = append(optLines, styleError.Render(miruro.DescribeError(m.err)))
		optLines = append(optLines, "", styleMuted.Render("f abrir no ani-cli · r tentar de novo"))
	} else {
		optLines = append(optLines, styleTitle.Render("Áudio"))
		for i, option := range m.audios {
			text := option.Name
			if text == "" {
				text = option.Code
			}
			if i == m.audioCursor {
				optLines = append(optLines, styleSelected.Render(fit("▸ "+text, optInner)))
			} else {
				optLines = append(optLines, fit("  "+text, optInner))
			}
		}
		optLines = append(optLines, "", styleTitle.Render("Legenda"))
		for i, sub := range m.subs {
			text := sub.Label
			if text == "" {
				text = sub.Language
			}
			if i == m.subCursor {
				optLines = append(optLines, styleSelected.Render(fit("▸ "+text, optInner)))
			} else {
				optLines = append(optLines, fit("  "+text, optInner))
			}
		}
		optLines = append(optLines, "")
		if m.preparing {
			optLines = append(optLines, styleMuted.Render("preparando…"))
		} else {
			optLines = append(optLines, styleChipActive.Render("⏎ tocar"))
		}
	}

	if len(optLines) > l.RowCount {
		optLines = optLines[:l.RowCount]
	}
	for len(optLines) < l.RowCount {
		optLines = append(optLines, "")
	}
	opt := stylePanel.Width(optInner).Height(l.RowCount).Render(strings.Join(optLines, "\n"))
	return lipgloss.JoinHorizontal(lipgloss.Top, list, " ", opt)
}

func (m DetailModel) detailFooter() string {
	switch {
	case m.preparing:
		return " preparando player… · esc voltar "
	case m.status != "":
		return " " + m.status + " · esc voltar "
	case m.err != nil:
		return " f abrir no ani-cli · r tentar de novo · esc voltar "
	default:
		return " ↑↓ episódio · a áudio · s legenda · ⏎ tocar · f ani-cli · esc voltar "
	}
}
