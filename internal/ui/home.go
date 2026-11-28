package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JoaoSoaresMh/anibr/internal/anilist"
	"github.com/JoaoSoaresMh/anibr/internal/miruro"
	"github.com/JoaoSoaresMh/anibr/internal/store"
)

// HomeTab é a seção ativa da home.
type HomeTab int

const (
	HomeContinue HomeTab = iota
	HomePopular
	HomeNew
	HomeGenres
)

// homeSource diz de onde veio a lista atual.
type homeSource int

const (
	homeSourcePopular homeSource = iota
	homeSourceSearch
	homeSourceNew
)

// StartDateProvider descobre datas de lançamento (AniList na produção).
type StartDateProvider interface {
	StartDates(ctx context.Context, ids []int) (map[int]time.Time, error)
}

// HomeOrder é a ordenação aplicada no cliente sobre os itens carregados.
type HomeOrder int

const (
	HomeOrderPopular HomeOrder = iota
	HomeOrderTitle
	HomeOrderScore
	HomeOrderYear
)

// Label devolve o nome exibido da ordenação.
func (o HomeOrder) Label() string {
	switch o {
	case HomeOrderTitle:
		return "Título"
	case HomeOrderScore:
		return "Nota"
	case HomeOrderYear:
		return "Ano"
	default:
		return "Populares"
	}
}

// Next cicla a ordenação.
func (o HomeOrder) Next() HomeOrder {
	return (o + 1) % 4
}

// AnimeGenres é a lista canônica usada pelo Miruro.
var AnimeGenres = []string{
	"Action", "Adventure", "Comedy", "Drama", "Ecchi", "Fantasy",
	"Horror", "Mahou Shoujo", "Mecha", "Music", "Mystery",
	"Psychological", "Romance", "Sci-Fi", "Slice of Life", "Sports",
	"Supernatural", "Thriller",
}

type homeSearchMsg struct {
	gen      int
	items    []miruro.Anime
	pageInfo miruro.PageInfo
	source   homeSource
	note     string
	err      error
}

type homeDebounceMsg struct{ gen int }

type homeExecDoneMsg struct{ err error }

// HomeModel é a TUI principal aberta por `anibr` sem argumentos.
type HomeModel struct {
	client   *miruro.Client
	history  []store.HistoryEntry
	genres   []string
	language string

	width  int
	height int

	tab   HomeTab
	query string
	genre string
	order HomeOrder

	items    []miruro.Anime
	pageInfo miruro.PageInfo
	source   homeSource
	dates    StartDateProvider

	cursor int
	offset int

	searching bool
	help      bool
	loading   bool
	err       error
	status    string
	reqGen    int
	detail    *DetailModel
}

// NewHome cria a home. O Init dispara a busca de populares.
func NewHome(client *miruro.Client, history []store.HistoryEntry, cfg store.Config) HomeModel {
	language := cfg.Language
	if language == "" {
		language = store.DefaultLanguage
	}
	return HomeModel{
		client:   client,
		history:  history,
		genres:   append([]string(nil), AnimeGenres...),
		language: language,
		tab:      HomePopular,
		order:    HomeOrderPopular,
		dates:    anilist.NewClient(),
		loading:  true,
		reqGen:   1,
	}
}

// Init busca os populares.
func (m HomeModel) Init() tea.Cmd {
	return m.fetchCmd()
}

func (m HomeModel) fetchCmd() tea.Cmd {
	gen := m.reqGen
	client := m.client
	dates := m.dates
	newTab := m.tab == HomeNew
	now := time.Now()

	params := miruro.SearchParams{Query: m.query, Genre: m.genre}
	source := homeSourceSearch
	if newTab {
		season, year := currentSeason(now)
		params = miruro.SearchParams{
			Season:   season,
			YearFrom: strconv.Itoa(year),
			YearTo:   strconv.Itoa(year),
		}
		source = homeSourceNew
	} else if m.query == "" && m.genre == "" {
		source = homeSourcePopular
	}

	if client == nil {
		return func() tea.Msg {
			return homeSearchMsg{gen: gen, source: source, err: errors.New("cliente do Miruro indisponível")}
		}
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		res, err := client.Search(ctx, params)
		if err != nil {
			return homeSearchMsg{gen: gen, source: source, err: err}
		}

		items := res.Items
		note := ""
		if newTab && dates != nil {
			ids := make([]int, 0, len(items))
			for _, item := range items {
				if id, err := strconv.Atoi(item.AniListID); err == nil {
					ids = append(ids, id)
				}
			}
			dateMap, dateErr := dates.StartDates(ctx, ids)
			if dateErr != nil {
				note = "ordem por popularidade (AniList indisponível)"
			} else {
				items, note = sortNewItems(items, dateMap, now)
			}
		}
		return homeSearchMsg{gen: gen, items: items, pageInfo: res.Page, source: source, note: note}
	}
}

func currentSeason(now time.Time) (string, int) {
	year := now.Year()
	switch now.Month() {
	case time.January, time.February, time.March:
		return "WINTER", year
	case time.April, time.May, time.June:
		return "SPRING", year
	case time.July, time.August, time.September:
		return "SUMMER", year
	default:
		return "FALL", year
	}
}

func sortNewItems(items []miruro.Anime, dates map[int]time.Time, now time.Time) ([]miruro.Anime, string) {
	if len(dates) == 0 {
		return items, "ordem por popularidade (sem datas)"
	}

	out := make([]miruro.Anime, 0, len(items))
	dated := 0
	for _, item := range items {
		if id, err := strconv.Atoi(item.AniListID); err == nil {
			if date, ok := dates[id]; ok {
				item.StartDate = date
				dated++
				if date.After(now) {
					continue
				}
			}
		}
		out = append(out, item)
	}
	if dated == 0 {
		return items, "ordem por popularidade (sem datas)"
	}

	sort.SliceStable(out, func(i, j int) bool {
		left, right := out[i].StartDate, out[j].StartDate
		if !left.Equal(right) {
			if left.IsZero() {
				return false
			}
			if right.IsZero() {
				return true
			}
			return left.After(right)
		}
		return out[i].Popularity > out[j].Popularity
	})
	return out, ""
}

func seasonLabel(now time.Time) string {
	season, year := currentSeason(now)
	return season + " " + strconv.Itoa(year)
}

func (m HomeModel) reload() (HomeModel, tea.Cmd) {
	m.reqGen++
	m.loading = true
	m.err = nil
	m.cursor, m.offset = 0, 0
	return m, m.fetchCmd()
}

func (m HomeModel) startSearch(immediate bool) (HomeModel, tea.Cmd) {
	m.tab = HomePopular
	m.status = ""
	m.reqGen++
	gen := m.reqGen
	m.loading = true
	m.err = nil
	m.cursor, m.offset = 0, 0
	if immediate {
		return m, m.fetchCmd()
	}
	return m, tea.Tick(280*time.Millisecond, func(time.Time) tea.Msg {
		return homeDebounceMsg{gen: gen}
	})
}

// Update implementa tea.Model.
func (m HomeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.detail != nil {
		next, cmd := m.detail.Update(msg)
		detail := next.(DetailModel)
		if detail.done {
			m.width, m.height = detail.width, detail.height
			m.detail = nil
			m.status = ""
			return m, nil
		}
		m.detail = &detail
		return m, cmd
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampOffset()
		return m, nil
	case homeSearchMsg:
		if msg.gen != m.reqGen {
			return m, nil
		}
		m.loading = false
		m.err = msg.err
		m.status = msg.note
		m.items = msg.items
		m.pageInfo = msg.pageInfo
		m.source = msg.source
		m.cursor, m.offset = 0, 0
		return m, nil
	case homeDebounceMsg:
		if msg.gen != m.reqGen || !m.loading {
			return m, nil
		}
		return m, m.fetchCmd()
	case homeExecDoneMsg:
		if msg.err != nil {
			m.status = "falha ao abrir: " + msg.err.Error()
		} else {
			m.status = ""
		}
		if history, err := store.LoadHistory(); err == nil {
			m.history = history
		}
		m.clampCursor()
		m.clampOffset()
		return m, nil
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m HomeModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.help {
		m.help = false
		return m, nil
	}
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	m.status = ""

	if m.searching {
		switch key {
		case "esc":
			if m.query != "" {
				m.query = ""
				m.searching = false
				return m.startSearch(true)
			}
			m.searching = false
			return m, nil
		case "enter":
			m.searching = false
			return m.startSearch(true)
		case "up", "ctrl+p", "ctrl+k":
			m.move(-1)
		case "down", "ctrl+n", "ctrl+j":
			m.move(1)
		case "tab":
			m.searching = false
			return m.setTab((m.tab + 1) % 4)
		case "backspace":
			if m.query != "" {
				r := []rune(m.query)
				m.query = string(r[:len(r)-1])
				return m.startSearch(false)
			}
		case "ctrl+u":
			m.query = ""
			return m.startSearch(true)
		default:
			if msg.Type == tea.KeyRunes {
				m.query += string(msg.Runes)
				return m.startSearch(false)
			}
		}
		return m, nil
	}

	// Se o terminal agrupar "/" com as primeiras letras, trata como busca.
	if msg.Type == tea.KeyRunes {
		text := string(msg.Runes)
		if strings.HasPrefix(text, "/") {
			m.query += strings.TrimPrefix(text, "/")
			m.searching = true
			return m.startSearch(false)
		}
	}

	switch key {
	case "q", "esc":
		return m, tea.Quit
	case "/", "i":
		m.searching = true
	case "j", "down", "ctrl+n":
		m.move(1)
	case "k", "up", "ctrl+p":
		m.move(-1)
	case "g", "home":
		m.cursor = 0
		m.clampOffset()
	case "G", "end":
		m.cursor = m.listLen() - 1
		m.clampCursor()
		m.clampOffset()
	case "pgup":
		m.move(-m.page())
	case "pgdown":
		m.move(m.page())
	case "tab":
		return m.setTab((m.tab + 1) % 4)
	case "shift+tab":
		return m.setTab((m.tab + 2) % 4)
	case "1":
		return m.setTab(HomeContinue)
	case "2":
		return m.setTab(HomePopular)
	case "3":
		return m.setTab(HomeNew)
	case "4":
		return m.setTab(HomeGenres)
	case "o":
		if m.tab == HomeNew {
			m.status = "Novidades: ordem por lançamento"
		} else {
			m.order = m.order.Next()
			m.cursor, m.offset = 0, 0
		}
	case "l":
		return m.cycleLanguage()
	case "r":
		return m.reload()
	case "?":
		m.help = true
	case "enter":
		return m.activate()
	}
	return m, nil
}

func (m HomeModel) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	m.status = ""
	if tea.MouseEvent(msg).IsWheel() {
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			m.move(-1)
		case tea.MouseButtonWheelDown:
			m.move(1)
		}
		return m, nil
	}
	if msg.Button != tea.MouseButtonLeft || msg.Action != tea.MouseActionPress {
		return m, nil
	}
	if m.help {
		m.help = false
		return m, nil
	}

	region, ok := m.layout().hit(msg.X, msg.Y)
	if !ok {
		return m, nil
	}
	switch region.Kind {
	case homeRegionSearch:
		m.searching = true
	case homeRegionTab:
		return m.setTab(HomeTab(region.Index))
	case homeRegionOrder:
		if m.tab == HomeNew {
			m.status = "Novidades: ordem por lançamento"
		} else {
			m.order = m.order.Next()
			m.cursor, m.offset = 0, 0
		}
	case homeRegionLang:
		return m.cycleLanguage()
	case homeRegionGenre:
		return m.setTab(HomeGenres)
	case homeRegionRow:
		if region.Index == m.cursor {
			return m.activate()
		}
		m.cursor = region.Index
		m.clampOffset()
	}
	return m, nil
}

func (m HomeModel) setTab(tab HomeTab) (HomeModel, tea.Cmd) {
	m.tab = tab
	m.searching = false
	m.status = ""
	m.cursor, m.offset = 0, 0
	if tab == HomeGenres {
		m.cursor = m.genreCursor()
	}
	if tab == HomeNew {
		m.query, m.genre = "", ""
		m.items = nil
		return m.reload()
	}
	if tab == HomePopular && (m.source == homeSourceNew || len(m.items) == 0) {
		m.items = nil
		return m.reload()
	}
	m.clampCursor()
	m.clampOffset()
	return m, nil
}

func (m HomeModel) cycleLanguage() (HomeModel, tea.Cmd) {
	m.language = store.NextLanguage(m.language)
	label := store.LanguageLabel(m.language)
	if err := store.SaveConfig(store.Config{Language: m.language}); err != nil {
		m.status = "preferência: " + label + " (não foi possível salvar)"
	} else {
		m.status = "preferência salva: " + label + " (aplicação na Fase B)"
	}
	return m, nil
}

func (m HomeModel) activate() (tea.Model, tea.Cmd) {
	switch m.tab {
	case HomeContinue:
		entry, ok := m.currentHistory()
		if !ok {
			return m, nil
		}
		m.status = "abrindo no ani-cli…"
		return m, m.handoffCmd(entry.Title, entry.Episode)
	case HomeGenres:
		genre := m.currentGenre()
		m.genre = genre
		m.tab = HomePopular
		m.cursor, m.offset = 0, 0
		m.reqGen++
		m.loading = true
		m.err = nil
		return m, m.fetchCmd()
	case HomeNew, HomePopular:
		anime, ok := m.currentAnime()
		if !ok {
			return m, nil
		}
		detail := NewDetail(m.client, anime, m.language)
		detail.width, detail.height = m.width, m.height
		m.detail = &detail
		m.status = ""
		return m, detail.Init()
	}
	return m, nil
}

func (m HomeModel) handoffCmd(title, episode string) tea.Cmd {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil
	}

	bin := os.Getenv("ANIBR_ANI")
	if bin == "" {
		if path, err := exec.LookPath("anibr"); err == nil {
			bin = path
		}
	}
	if bin == "" {
		return func() tea.Msg {
			return homeExecDoneMsg{err: errors.New("anibr não encontrado no PATH")}
		}
	}

	cmd := exec.Command(bin, handoffArgs(title, episode)...)
	cmd.Env = withEnv(os.Environ(), "ANI_CLI_EXACT", "1")
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return homeExecDoneMsg{err: err}
	})
}

func handoffArgs(title, episode string) []string {
	args := []string{"-S", "1"}
	if episode != "" {
		args = append(args, "-e", episode)
	}
	return append(args, strings.TrimSpace(title))
}

func withEnv(env []string, key, value string) []string {
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, key+"=") {
			out = append(out, entry)
		}
	}
	return append(out, key+"="+value)
}

func (m *HomeModel) move(delta int) {
	total := m.listLen()
	if total == 0 {
		return
	}
	m.cursor += delta
	m.clampCursor()
	m.clampOffset()
}

func (m *HomeModel) clampCursor() {
	total := m.listLen()
	if m.cursor >= total {
		m.cursor = total - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *HomeModel) clampOffset() {
	rows := m.rows()
	total := m.listLen()
	if rows < 1 {
		rows = 1
	}
	if m.offset > total-rows {
		m.offset = total - rows
	}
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

func (m HomeModel) page() int {
	p := m.rows() - 1
	if p < 1 {
		p = 1
	}
	return p
}

func (m HomeModel) rows() int {
	return m.layout().RowCount
}

func (m HomeModel) listLen() int {
	switch m.tab {
	case HomeContinue:
		return len(m.history)
	case HomeGenres:
		return len(m.genres) + 1
	default:
		return len(m.items)
	}
}

func (m HomeModel) sortedItems() []miruro.Anime {
	items := append([]miruro.Anime(nil), m.items...)
	if m.tab == HomeNew {
		return items
	}
	switch m.order {
	case HomeOrderTitle:
		sort.SliceStable(items, func(i, j int) bool {
			return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
		})
	case HomeOrderScore:
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].Score == items[j].Score {
				return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
			}
			return items[i].Score > items[j].Score
		})
	case HomeOrderYear:
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].Year == items[j].Year {
				return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
			}
			return items[i].Year > items[j].Year
		})
	}
	return items
}

func (m HomeModel) currentAnime() (miruro.Anime, bool) {
	items := m.sortedItems()
	if m.cursor < 0 || m.cursor >= len(items) {
		return miruro.Anime{}, false
	}
	return items[m.cursor], true
}

func (m HomeModel) currentHistory() (store.HistoryEntry, bool) {
	if m.cursor < 0 || m.cursor >= len(m.history) {
		return store.HistoryEntry{}, false
	}
	return m.history[m.cursor], true
}

func (m HomeModel) currentGenre() string {
	if m.cursor <= 0 {
		return ""
	}
	if m.cursor-1 < len(m.genres) {
		return m.genres[m.cursor-1]
	}
	return ""
}

func (m HomeModel) genreCursor() int {
	if m.genre == "" {
		return 0
	}
	for i, genre := range m.genres {
		if genre == m.genre {
			return i + 1
		}
	}
	return 0
}

func (m HomeModel) popularLabel() string {
	if m.query != "" || m.genre != "" {
		return "Resultados"
	}
	return "Populares"
}

func (m HomeModel) orderLabel() string {
	if m.tab == HomeNew {
		return "Lançamento"
	}
	return m.order.Label()
}

func (m HomeModel) genreLabel() string {
	if m.genre == "" {
		return "Todos"
	}
	return m.genre
}

func (m HomeModel) tabLabel(tab HomeTab) string {
	switch tab {
	case HomeContinue:
		return "Continuar"
	case HomeNew:
		return "Novos"
	case HomeGenres:
		return "Gêneros"
	default:
		return m.popularLabel()
	}
}

func (m HomeModel) tabCount() int {
	switch m.tab {
	case HomeContinue:
		return len(m.history)
	case HomeGenres:
		return len(m.genres)
	default:
		return len(m.items)
	}
}

func (m HomeModel) headerRight() string {
	switch m.tab {
	case HomeContinue:
		return fmt.Sprintf("%d no histórico ", len(m.history))
	case HomeNew:
		if m.loading {
			return "carregando… "
		}
		return fmt.Sprintf("%s · %d lançados ", seasonLabel(time.Now()), len(m.items))
	case HomeGenres:
		return "18 gêneros "
	default:
		if m.loading && len(m.items) == 0 {
			return "carregando… "
		}
		return fmt.Sprintf("%d resultados ", len(m.items))
	}
}
