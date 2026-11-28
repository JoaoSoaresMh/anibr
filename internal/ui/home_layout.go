package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/JoaoSoaresMh/anibr/internal/store"
)

type homeRegionKind int

const (
	homeRegionSearch homeRegionKind = iota
	homeRegionTab
	homeRegionOrder
	homeRegionLang
	homeRegionGenre
	homeRegionRow
)

type homeRegion struct {
	Kind  homeRegionKind
	Index int
	X0    int
	Y0    int
	X1    int
	Y1    int
}

type homeLayout struct {
	Width  int
	Height int

	BodyTop    int
	BodyBottom int
	ListX0     int
	ListX1     int
	DetailX0   int
	DetailX1   int

	Tabs   []homeRegion
	Search homeRegion
	Order  homeRegion
	Lang   homeRegion
	Genre  homeRegion
	Rows   []homeRegion

	Start    int
	Total    int
	RowCount int
}

func (m HomeModel) dims() (int, int) {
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
	if h < 14 {
		h = 14
	}
	return w, h
}

func (m HomeModel) layout() homeLayout {
	w, h := m.dims()
	l := homeLayout{Width: w, Height: h}

	l.BodyTop = 5
	l.BodyBottom = h - 1
	if l.BodyBottom-l.BodyTop < 4 {
		l.BodyBottom = l.BodyTop + 4
	}
	l.RowCount = l.BodyBottom - l.BodyTop - 2
	if l.RowCount < 1 {
		l.RowCount = 1
	}

	listOuter := w
	if w >= 64 {
		listOuter = w * 62 / 100
		if listOuter < 34 {
			listOuter = 34
		}
		l.DetailX0 = listOuter + 1
		l.DetailX1 = w
	}
	l.ListX0 = 0
	l.ListX1 = listOuter

	l.Search = homeRegion{Kind: homeRegionSearch, X0: 0, Y0: 1, X1: w, Y1: 2}

	x := 1
	for i, tab := range []HomeTab{HomeContinue, HomePopular, HomeNew, HomeGenres} {
		label := " " + m.tabLabel(tab) + " "
		width := lipgloss.Width(label)
		l.Tabs = append(l.Tabs, homeRegion{
			Kind: homeRegionTab, Index: i,
			X0: x, Y0: 2, X1: x + width, Y1: 3,
		})
		x += width + 1
	}

	x = 1
	chips := []struct {
		kind  homeRegionKind
		label string
	}{
		{homeRegionGenre, " Gênero: " + m.genreLabel() + " "},
		{homeRegionOrder, " Ordem: " + m.orderLabel() + " "},
		{homeRegionLang, " Idioma: " + store.LanguageLabel(m.language) + " "},
	}
	for _, chip := range chips {
		width := lipgloss.Width(chip.label)
		region := homeRegion{Kind: chip.kind, X0: x, Y0: 3, X1: x + width, Y1: 4}
		switch chip.kind {
		case homeRegionGenre:
			l.Genre = region
		case homeRegionOrder:
			l.Order = region
		case homeRegionLang:
			l.Lang = region
		}
		x += width + 1
	}

	total := m.listLen()
	start := m.offset
	if start > total-l.RowCount {
		start = total - l.RowCount
	}
	if start < 0 {
		start = 0
	}
	if m.cursor < start {
		start = m.cursor
	}
	if m.cursor >= start+l.RowCount {
		start = m.cursor - l.RowCount + 1
	}
	if start < 0 {
		start = 0
	}
	l.Start = start
	l.Total = total

	rowX0 := 1
	rowX1 := listOuter - 1
	if rowX1 <= rowX0 {
		rowX1 = rowX0 + 1
	}
	for i := 0; i < l.RowCount; i++ {
		index := start + i
		if index >= total {
			break
		}
		y := l.BodyTop + 1 + i
		l.Rows = append(l.Rows, homeRegion{
			Kind: homeRegionRow, Index: index,
			X0: rowX0, Y0: y, X1: rowX1, Y1: y + 1,
		})
	}
	return l
}

func (l homeLayout) hit(x, y int) (homeRegion, bool) {
	regions := []homeRegion{l.Search, l.Order, l.Lang, l.Genre}
	regions = append(regions, l.Tabs...)
	regions = append(regions, l.Rows...)
	for _, region := range regions {
		if region.X1 <= region.X0 || region.Y1 <= region.Y0 {
			continue
		}
		if x >= region.X0 && x < region.X1 && y >= region.Y0 && y < region.Y1 {
			return region, true
		}
	}
	return homeRegion{}, false
}
