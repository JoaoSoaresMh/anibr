package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JoaoSoaresMh/anibr/internal/miruro"
)

func detailFixture() DetailModel {
	m := NewDetail(nil, miruro.Anime{ID: "1:show:1", Title: "Anime", Format: "TV", Year: 2023, Score: 88}, "pt-BR")
	m.loading = false
	m.width, m.height = 100, 30
	m.data = miruro.WatchData{
		Episodes: []string{"1", "2"},
		Subtitles: []miruro.Subtitle{
			{Language: "por", Label: "Portuguese (Netflix)", File: "pt-netflix.vtt"},
			{Language: "por", Label: "Portuguese (Brasil, Crunchyroll)", File: "pt-br.vtt"},
			{Language: "eng", Label: "English", File: "en.vtt"},
			{Language: "spa", Label: "Spanish", File: "es.vtt"},
		},
	}
	m.audios, m.audioCursor = buildAudioChoices([]miruro.AudioOption{
		{Code: "eng", Name: "English"},
		{Code: "por", Name: "Portuguese"},
		{Code: "jpn", Name: "Japanese"},
	}, "pt-BR")
	m.subs, m.subCursor = buildSubChoices(m.data.Subtitles, "pt-BR")
	return m
}

func TestBuildAudioChoices(t *testing.T) {
	options, index := buildAudioChoices([]miruro.AudioOption{
		{Code: "eng", Name: "English"},
		{Code: "por", Name: "Portuguese"},
	}, "pt-BR")
	if len(options) != 3 || options[0].Code != miruro.OriginalAudioCode {
		t.Fatalf("options = %+v", options)
	}
	if index != 1 || options[index].Code != "por" {
		t.Errorf("default = %d %+v", index, options[index])
	}
}

func TestBuildSubChoices(t *testing.T) {
	choices, index := buildSubChoices([]miruro.Subtitle{
		{Language: "por", Label: "Portuguese (Netflix)", File: "pt-netflix.vtt"},
		{Language: "por", Label: "Portuguese (Brasil, Crunchyroll)", File: "pt-br.vtt"},
		{Language: "eng", Label: "English", File: "en.vtt"},
	}, "pt-BR")
	if len(choices) != 3 { // pt, en, desligada
		t.Fatalf("choices = %+v", choices)
	}
	if !strings.Contains(choices[0].Label, "Brasil") {
		t.Errorf("preferência BR não venceu: %+v", choices[0])
	}
	if index != 0 {
		t.Errorf("default = %d", index)
	}
	if choices[len(choices)-1].File != "" || choices[len(choices)-1].Label != "Desligada" {
		t.Errorf("off = %+v", choices[len(choices)-1])
	}
}

func TestDetailView(t *testing.T) {
	m := detailFixture()
	view := m.View()
	for _, want := range []string{"AniBr", "Áudio", "Legenda", "Portuguese", "Episódio 1", "⏎ tocar"} {
		if !strings.Contains(view, want) {
			t.Errorf("view não contém %q", want)
		}
	}
}

func TestDetailMouseSelectsOptions(t *testing.T) {
	m := detailFixture()
	l := m.layout()
	if len(l.Audios) < 3 || len(l.Subs) < 2 {
		t.Fatalf("regiões: audios=%d subs=%d", len(l.Audios), len(l.Subs))
	}

	audioMsg := tea.MouseMsg{
		Button: tea.MouseButtonLeft, Action: tea.MouseActionPress,
		X: l.Audios[2].X0 + 1, Y: l.Audios[2].Y0,
	}
	next, _ := m.Update(audioMsg)
	m = next.(DetailModel)
	if m.audioCursor != 2 {
		t.Errorf("audioCursor = %d", m.audioCursor)
	}

	subMsg := tea.MouseMsg{
		Button: tea.MouseButtonLeft, Action: tea.MouseActionPress,
		X: l.Subs[1].X0 + 1, Y: l.Subs[1].Y0,
	}
	next, _ = m.Update(subMsg)
	m = next.(DetailModel)
	if m.subCursor != 1 {
		t.Errorf("subCursor = %d", m.subCursor)
	}
}

func TestDetailEpisodeNavigation(t *testing.T) {
	m := detailFixture()
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = next.(DetailModel)
	if m.epCursor != 1 {
		t.Errorf("epCursor = %d", m.epCursor)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(DetailModel)
	if !m.done {
		t.Error("esc deveria voltar")
	}
}

func TestHomePopularOpensDetail(t *testing.T) {
	m := homeFixture()
	next, cmd := m.activate()
	m = next.(HomeModel)
	if m.detail == nil {
		t.Fatal("detalhe não abriu")
	}
	if cmd == nil {
		t.Error("esperava comando de carregamento")
	}
	m.detail.loading = false
	m.detail.data.Episodes = []string{"1"}
	if !strings.Contains(m.View(), "Áudio") {
		t.Error("view do detalhe não apareceu")
	}
}
