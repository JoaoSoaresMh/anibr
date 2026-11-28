package ui

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JoaoSoaresMh/anibr/internal/miruro"
	"github.com/JoaoSoaresMh/anibr/internal/store"
)

func homeFixture() HomeModel {
	m := NewHome(nil, nil, store.Config{Language: "pt-BR"})
	m.width, m.height = 100, 30
	m.loading = false
	m.items = []miruro.Anime{
		{Title: "Zeta", Year: 2020, Score: 70, EpisodeCount: 12, Format: "TV"},
		{Title: "Alpha", Year: 2023, Score: 90, EpisodeCount: 24, Format: "TV"},
	}
	return m
}

func TestHomeLayoutRegions(t *testing.T) {
	m := homeFixture()
	l := m.layout()

	if l.Width != 100 || l.Height != 30 {
		t.Fatalf("layout = %dx%d", l.Width, l.Height)
	}
	if l.RowCount != 22 {
		t.Errorf("RowCount = %d", l.RowCount)
	}
	if len(l.Tabs) != 4 || len(l.Rows) != 2 {
		t.Fatalf("tabs=%d rows=%d", len(l.Tabs), len(l.Rows))
	}
	if _, ok := l.hit(l.Search.X0+1, l.Search.Y0); !ok {
		t.Error("busca não é clicável")
	}
	if _, ok := l.hit(l.Tabs[2].X0+1, l.Tabs[2].Y0); !ok {
		t.Error("aba não é clicável")
	}
	if region, ok := l.hit(l.Rows[0].X0+1, l.Rows[0].Y0); !ok || region.Index != 0 {
		t.Errorf("linha 0 não é clicável: %+v %v", region, ok)
	}
}

func TestHomeMouseClickTab(t *testing.T) {
	m := homeFixture()
	l := m.layout()
	msg := tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: l.Tabs[3].X0 + 1, Y: l.Tabs[3].Y0}
	next, _ := m.Update(msg)
	m = next.(HomeModel)
	if m.tab != HomeGenres {
		t.Errorf("tab = %v", m.tab)
	}
}

func TestHomeMouseClickNewTab(t *testing.T) {
	m := homeFixture()
	l := m.layout()
	msg := tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: l.Tabs[2].X0 + 1, Y: l.Tabs[2].Y0}
	next, _ := m.Update(msg)
	m = next.(HomeModel)
	if m.tab != HomeNew {
		t.Errorf("tab = %v", m.tab)
	}
	if m.query != "" || m.genre != "" {
		t.Errorf("novos deveria limpar filtros: q=%q g=%q", m.query, m.genre)
	}
}

func TestHomeOrder(t *testing.T) {
	m := homeFixture()
	m.order = HomeOrderTitle
	if got := m.sortedItems()[0].Title; got != "Alpha" {
		t.Errorf("título = %q", got)
	}
	m.order = HomeOrderScore
	if got := m.sortedItems()[0].Title; got != "Alpha" {
		t.Errorf("nota = %q", got)
	}
	m.order = HomeOrderYear
	if got := m.sortedItems()[0].Title; got != "Alpha" {
		t.Errorf("ano = %q", got)
	}
}

func TestHomeGenreActivation(t *testing.T) {
	m := homeFixture()
	m.tab = HomeGenres
	m.cursor = 1 // primeiro gênero (Action)
	next, cmd := m.activate()
	m = next.(HomeModel)
	if m.tab != HomePopular || m.genre != "Action" || !m.loading {
		t.Errorf("tab=%v genre=%q loading=%v", m.tab, m.genre, m.loading)
	}
	if cmd == nil {
		t.Error("esperava busca após escolher gênero")
	}
}

func TestHomeSearchTyping(t *testing.T) {
	m := homeFixture()
	next, _ := m.Update(runeKey("/"))
	m = next.(HomeModel)
	if !m.searching {
		t.Fatal("não entrou em busca")
	}
	next, _ = m.Update(runeKey("n"))
	m = next.(HomeModel)
	if m.query != "n" || !m.loading {
		t.Fatalf("query=%q loading=%v", m.query, m.loading)
	}
	old := m.reqGen - 1
	if _, cmd := m.Update(homeDebounceMsg{gen: old}); cmd != nil {
		t.Error("debounce antigo não deveria buscar")
	}
}

func TestHomeLanguagePersistence(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := homeFixture()
	next, _ := m.Update(runeKey("l"))
	m = next.(HomeModel)
	if m.language != "en" {
		t.Errorf("language = %q", m.language)
	}
	if got := store.LoadConfig().Language; got != "en" {
		t.Errorf("config salva = %q", got)
	}
}

func TestHandoffArgs(t *testing.T) {
	got := strings.Join(handoffArgs("Jujutsu Kaisen", "3"), " ")
	if got != "-S 1 -e 3 Jujutsu Kaisen" {
		t.Errorf("args = %q", got)
	}
	got = strings.Join(handoffArgs("Frieren", ""), " ")
	if got != "-S 1 Frieren" {
		t.Errorf("args = %q", got)
	}
}

func TestHomeView(t *testing.T) {
	m := homeFixture()
	view := m.View()
	for _, want := range []string{"AniBr", "Continuar", "Populares", "Novos", "Gêneros", "Alpha", "PT-BR"} {
		if !strings.Contains(view, want) {
			t.Errorf("view não contém %q", want)
		}
	}
}

type fakeDates map[int]time.Time

func (f fakeDates) StartDates(context.Context, []int) (map[int]time.Time, error) {
	return map[int]time.Time(f), nil
}

func TestHomeNewOpensDetail(t *testing.T) {
	m := homeFixture()
	m.tab = HomeNew
	m.cursor = 0
	next, cmd := m.activate()
	m = next.(HomeModel)
	if m.detail == nil {
		t.Fatal("detalhe não abriu na aba Novos")
	}
	if cmd == nil {
		t.Error("esperava comando de carregamento do detalhe")
	}
}

func TestHomeNewTab(t *testing.T) {
	body, err := os.ReadFile("../../tests/fixtures/home-search.html")
	if err != nil {
		t.Fatal(err)
	}
	fetcher := miruro.FuncFetcher(func(context.Context, url.Values) ([]byte, error) {
		return body, nil
	})
	m := NewHome(miruro.NewClient(fetcher), nil, store.Config{Language: "pt-BR"})
	m.dates = fakeDates{
		111: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		222: time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	m.tab = HomeNew
	msg, ok := m.fetchCmd()().(homeSearchMsg)
	if !ok {
		t.Fatal("mensagem inesperada")
	}
	if msg.err != nil || msg.source != homeSourceNew {
		t.Fatalf("msg = %+v", msg)
	}
	if len(msg.items) != 1 || msg.items[0].Title != "English A" {
		t.Fatalf("itens = %+v", msg.items)
	}
	if msg.items[0].StartDate.Month() != time.October {
		t.Errorf("data = %v", msg.items[0].StartDate)
	}
}

func TestHomeNarrowView(t *testing.T) {
	m := homeFixture()
	m.width, m.height = 40, 20
	view := m.View()
	if !strings.Contains(view, "AniBr") || !strings.Contains(view, "Alpha") {
		t.Error("view estreita não renderizou")
	}
}

func TestHomeGroupedSlash(t *testing.T) {
	m := homeFixture()
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/frieren")})
	m = next.(HomeModel)
	if !m.searching || m.query != "frieren" {
		t.Fatalf("searching=%v query=%q", m.searching, m.query)
	}
	if cmd == nil {
		t.Error("esperava debounce de busca")
	}
}

func TestHomeHistoryTab(t *testing.T) {
	history := []store.HistoryEntry{{Title: "Anime A", Episode: "12"}}
	m := NewHome(nil, history, store.Config{Language: "pt-BR"})
	m.loading = false
	m.width, m.height = 100, 30
	m.tab = HomeContinue
	if m.listLen() != 1 || !strings.Contains(m.homeRowText(0), "ep. 12") {
		t.Errorf("histórico: len=%d row=%q", m.listLen(), m.homeRowText(0))
	}
	view := m.View()
	if !strings.Contains(view, "Anime A") {
		t.Error("histórico não apareceu")
	}
}
