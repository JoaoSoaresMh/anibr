package ui

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JoaoSoaresMh/anibr/internal/miruro"
)

type detailLoadedMsg struct {
	gen    int
	data   miruro.WatchData
	audios []miruro.AudioOption
	err    error
}

type detailPlayReadyMsg struct {
	gen      int
	spec     miruro.PlaySpec
	tempFile string
	err      error
}

type detailPlayedMsg struct{ err error }

// DetailModel é a tela de episódios/idiomas de um anime.
type DetailModel struct {
	client   *miruro.Client
	anime    miruro.Anime
	language string

	width  int
	height int

	loading   bool
	preparing bool
	err       error
	status    string
	done      bool

	data   miruro.WatchData
	audios []miruro.AudioOption
	subs   []miruro.Subtitle

	epCursor    int
	epOffset    int
	audioCursor int
	subCursor   int

	reqGen  int
	playGen int
	tempSub string
}

// NewDetail cria a tela; Init busca o watch page e os idiomas.
func NewDetail(client *miruro.Client, anime miruro.Anime, language string) DetailModel {
	return DetailModel{
		client:   client,
		anime:    anime,
		language: language,
		loading:  true,
		reqGen:   1,
	}
}

// Init baixa os dados do episódio 1.
func (m DetailModel) Init() tea.Cmd {
	return m.loadCmd()
}

func (m DetailModel) loadCmd() tea.Cmd {
	gen := m.reqGen
	client := m.client
	anime := m.anime
	return func() tea.Msg {
		if client == nil {
			return detailLoadedMsg{gen: gen, err: errors.New("cliente do Miruro indisponível")}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		data, err := client.Watch(ctx, anime.ID, "1")
		if err != nil {
			return detailLoadedMsg{gen: gen, err: err}
		}
		audios := client.DiscoverAudio(ctx, data)
		return detailLoadedMsg{gen: gen, data: data, audios: audios}
	}
}

func (m DetailModel) reload() (DetailModel, tea.Cmd) {
	m.reqGen++
	m.loading = true
	m.err = nil
	m.status = ""
	m.epCursor, m.epOffset = 0, 0
	return m, m.loadCmd()
}

// Update implementa tea.Model.
func (m DetailModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampEpisodeOffset()
		return m, nil
	case detailLoadedMsg:
		if msg.gen != m.reqGen {
			return m, nil
		}
		m.loading = false
		m.err = msg.err
		if msg.err == nil {
			m.data = msg.data
			m.audios, m.audioCursor = buildAudioChoices(msg.audios, m.language)
			m.subs, m.subCursor = buildSubChoices(m.data.Subtitles, m.language)
			if len(m.data.Episodes) == 0 {
				m.status = "sem episódios; f abre no ani-cli"
			}
		}
		m.clampEpisodeOffset()
		return m, nil
	case detailPlayReadyMsg:
		if msg.gen != m.playGen {
			return m, nil
		}
		m.preparing = false
		if msg.err != nil {
			m.status = "falha: " + miruro.DescribeError(msg.err)
			return m, nil
		}
		m.tempSub = msg.tempFile
		return m, m.playerCmd(msg.spec)
	case detailPlayedMsg:
		if m.tempSub != "" {
			_ = os.Remove(m.tempSub)
			m.tempSub = ""
		}
		if msg.err != nil {
			m.status = "player: " + msg.err.Error()
		} else {
			m.status = "de volta ao detalhe"
		}
		return m, nil
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m DetailModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	m.status = ""

	switch key {
	case "esc", "q":
		m.done = true
		return m, nil
	case "up", "k", "ctrl+p":
		m.moveEpisode(-1)
	case "down", "j", "ctrl+n":
		m.moveEpisode(1)
	case "g", "home":
		m.epCursor = 0
		m.clampEpisodeOffset()
	case "G", "end":
		m.epCursor = len(m.data.Episodes) - 1
		m.clampEpisodeOffset()
	case "a":
		if len(m.audios) > 0 {
			m.audioCursor = (m.audioCursor + 1) % len(m.audios)
			m.status = "áudio: " + m.audios[m.audioCursor].Name
		}
	case "s":
		if len(m.subs) > 0 {
			m.subCursor = (m.subCursor + 1) % len(m.subs)
			m.status = "legenda: " + m.subs[m.subCursor].Label
		}
	case "enter":
		return m.startPlay()
	case "f":
		return m, m.fallbackCmd()
	case "r":
		return m.reload()
	}
	return m, nil
}

func (m DetailModel) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if tea.MouseEvent(msg).IsWheel() {
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			m.moveEpisode(-1)
		case tea.MouseButtonWheelDown:
			m.moveEpisode(1)
		}
		return m, nil
	}
	if msg.Button != tea.MouseButtonLeft || msg.Action != tea.MouseActionPress {
		return m, nil
	}
	m.status = ""

	region, ok := m.layout().hit(msg.X, msg.Y)
	if !ok {
		return m, nil
	}
	switch region.Kind {
	case detailRegionBack:
		m.done = true
	case detailRegionEpisode:
		if region.Index == m.epCursor {
			return m.startPlay()
		}
		m.epCursor = region.Index
		m.clampEpisodeOffset()
	case detailRegionAudio:
		m.audioCursor = region.Index
	case detailRegionSub:
		m.subCursor = region.Index
	case detailRegionPlay:
		return m.startPlay()
	}
	return m, nil
}

func (m *DetailModel) moveEpisode(delta int) {
	if len(m.data.Episodes) == 0 {
		return
	}
	m.epCursor += delta
	if m.epCursor >= len(m.data.Episodes) {
		m.epCursor = len(m.data.Episodes) - 1
	}
	if m.epCursor < 0 {
		m.epCursor = 0
	}
	m.clampEpisodeOffset()
}

func (m *DetailModel) clampEpisodeOffset() {
	rows := m.layout().RowCount
	if rows < 1 {
		rows = 1
	}
	if m.epOffset > len(m.data.Episodes)-rows {
		m.epOffset = len(m.data.Episodes) - rows
	}
	if m.epCursor < m.epOffset {
		m.epOffset = m.epCursor
	}
	if m.epCursor >= m.epOffset+rows {
		m.epOffset = m.epCursor - rows + 1
	}
	if m.epOffset < 0 {
		m.epOffset = 0
	}
}

func (m DetailModel) currentEpisode() string {
	if m.epCursor < 0 || m.epCursor >= len(m.data.Episodes) {
		return ""
	}
	return m.data.Episodes[m.epCursor]
}

func (m DetailModel) currentAudio() miruro.AudioOption {
	if m.audioCursor >= 0 && m.audioCursor < len(m.audios) {
		return m.audios[m.audioCursor]
	}
	return miruro.AudioOption{Code: miruro.OriginalAudioCode, Name: "Japonês (original)"}
}

func (m DetailModel) currentSubtitle() miruro.Subtitle {
	if m.subCursor >= 0 && m.subCursor < len(m.subs) {
		return m.subs[m.subCursor]
	}
	return miruro.Subtitle{Label: "Desligada"}
}

func (m DetailModel) startPlay() (tea.Model, tea.Cmd) {
	if m.loading || m.preparing || m.err != nil {
		return m, nil
	}
	episode := m.currentEpisode()
	if episode == "" {
		m.status = "sem episódio para tocar"
		return m, nil
	}

	m.playGen++
	gen := m.playGen
	m.preparing = true
	m.status = "preparando episódio " + episode + "…"
	audio := m.currentAudio()
	sub := m.currentSubtitle()
	client := m.client
	anime := m.anime
	cached := m.data

	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()

		data := cached
		if episode != "1" || len(data.Episodes) == 0 {
			next, err := client.Watch(ctx, anime.ID, episode)
			if err != nil {
				return detailPlayReadyMsg{gen: gen, err: err}
			}
			data = next
		}

		var subPtr *miruro.Subtitle
		if sub.File != "" {
			subPtr = &sub
		}
		spec, err := miruro.BuildPlay(data, anime.Title, episode, audio, subPtr)
		if err != nil {
			return detailPlayReadyMsg{gen: gen, err: err}
		}
		temp := ""
		spec.SubFile, temp = downloadSubtitle(ctx, client, spec)
		return detailPlayReadyMsg{gen: gen, spec: spec, tempFile: temp}
	}
}

func downloadSubtitle(ctx context.Context, client *miruro.Client, spec miruro.PlaySpec) (string, string) {
	if spec.SubFile == "" || !strings.HasPrefix(spec.SubFile, "http") {
		return spec.SubFile, ""
	}
	headers := map[string]string{}
	if spec.SubReferer != "" {
		headers["Referer"] = spec.SubReferer
	}
	if spec.SubOrigin != "" {
		headers["Origin"] = spec.SubOrigin
	}
	body, err := client.Fetcher.GetURL(ctx, spec.SubFile, headers)
	if err != nil || len(body) == 0 {
		return "", ""
	}

	ext := subtitleExtension(body, spec.SubFormat)
	file, err := os.CreateTemp("", "ani-sub-*"+ext)
	if err != nil {
		return "", ""
	}
	name := file.Name()
	if _, err := file.Write(body); err != nil {
		file.Close()
		os.Remove(name)
		return "", ""
	}
	if err := file.Close(); err != nil {
		os.Remove(name)
		return "", ""
	}
	return name, name
}

func subtitleExtension(body []byte, format string) string {
	text := strings.TrimSpace(string(body))
	switch {
	case strings.HasPrefix(text, "[Script Info]"), strings.Contains(text[:min(len(text), 300)], "[V4+ Styles]"):
		return ".ass"
	case strings.HasPrefix(text, "WEBVTT"):
		return ".vtt"
	case strings.Contains(text[:min(len(text), 1000)], " --> "):
		return ".srt"
	}
	switch strings.ToLower(format) {
	case "ass", "ssa":
		return ".ass"
	case "srt":
		return ".srt"
	default:
		return ".vtt"
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (m DetailModel) playerCmd(spec miruro.PlaySpec) tea.Cmd {
	wrapper := mpvWrapper()
	if wrapper == "" {
		return func() tea.Msg {
			return detailPlayedMsg{err: errors.New("mpv/anibr-mpv não encontrado")}
		}
	}

	args := []string{}
	if spec.Referer != "" {
		args = append(args, "--referrer="+spec.Referer)
	}
	if spec.Origin != "" {
		args = append(args, "--http-header-fields=Origin: "+spec.Origin)
	}
	if spec.SubFile != "" {
		args = append(args, "--sub-file="+spec.SubFile)
	}
	if spec.AudioLang != "" {
		args = append(args, "--alang="+spec.AudioLang)
	}
	args = append(args, "--force-media-title="+spec.Title, spec.URL)

	cmd := exec.Command(wrapper, args...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return detailPlayedMsg{err: err}
	})
}

func (m DetailModel) fallbackCmd() tea.Cmd {
	bin := os.Getenv("ANIBR_ANI")
	if bin == "" {
		if path, err := exec.LookPath("anibr"); err == nil {
			bin = path
		}
	}
	if bin == "" {
		return func() tea.Msg {
			return detailPlayedMsg{err: errors.New("anibr não encontrado no PATH")}
		}
	}
	args := []string{"-S", "1"}
	if ep := m.currentEpisode(); ep != "" {
		args = append(args, "-e", ep)
	}
	args = append(args, m.anime.Title)
	cmd := exec.Command(bin, args...)
	cmd.Env = withEnv(os.Environ(), "ANI_CLI_EXACT", "1")
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return detailPlayedMsg{err: err}
	})
}

func mpvWrapper() string {
	if wrapper := os.Getenv("ANIBR_MPV"); wrapper != "" {
		return wrapper
	}
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "..", "src", "anibr-mpv")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	if path, err := exec.LookPath("mpv"); err == nil {
		return path
	}
	return ""
}

func buildAudioChoices(options []miruro.AudioOption, pref string) ([]miruro.AudioOption, int) {
	out := []miruro.AudioOption{{Code: miruro.OriginalAudioCode, Name: "Japonês (original)"}}

	labeled := false
	for _, option := range options {
		if option.Code != "" {
			labeled = true
			break
		}
	}

	seen := map[string]bool{}
	for _, option := range options {
		if option.Code == "" && labeled {
			continue
		}
		name := option.Name
		if name == "" {
			name = option.Code
		}
		key := strings.ToLower(option.Code + "|" + name)
		if seen[key] {
			continue
		}
		seen[key] = true
		option.Name = name
		out = append(out, option)
	}

	sort.SliceStable(out[1:], func(i, j int) bool {
		a, b := out[1+i], out[1+j]
		pa, pb := audioPriority(a), audioPriority(b)
		if pa != pb {
			return pa < pb
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	if len(out) > 8 {
		out = out[:8]
	}

	index := 0
	for i, option := range out {
		if i > 0 && miruro.AudioMatchesPref(option, pref) {
			index = i
			break
		}
	}
	return out, index
}

func audioPriority(option miruro.AudioOption) int {
	code := strings.ToLower(option.Code)
	name := strings.ToLower(option.Name)
	switch {
	case code == "por" || code == "pt" || strings.Contains(name, "portug"):
		return 0
	case code == "eng" || code == "en" || strings.Contains(name, "english"):
		return 1
	case code == "spa" || code == "es" || strings.Contains(name, "spanish"):
		return 2
	case code == "fre" || code == "fra" || strings.Contains(name, "french"):
		return 3
	case code == "ger" || code == "deu" || strings.Contains(name, "german"):
		return 4
	case code == "ita" || strings.Contains(name, "italian"):
		return 5
	case code == "jpn" || code == "ja" || strings.Contains(name, "japanese"):
		return 6
	default:
		return 7
	}
}

func buildSubChoices(subs []miruro.Subtitle, pref string) ([]miruro.Subtitle, int) {
	groups := map[string]miruro.Subtitle{}
	for _, sub := range subs {
		key := subtitleGroup(sub)
		if key == "" {
			continue
		}
		current, ok := groups[key]
		if !ok || betterSubtitle(sub, current) {
			groups[key] = sub
		}
	}

	codes := make([]string, 0, len(groups))
	for code := range groups {
		codes = append(codes, code)
	}
	sort.SliceStable(codes, func(i, j int) bool {
		pi, pj := subtitlePriority(codes[i]), subtitlePriority(codes[j])
		if pi != pj {
			return pi < pj
		}
		return codes[i] < codes[j]
	})

	out := make([]miruro.Subtitle, 0, len(codes)+1)
	for _, code := range codes {
		out = append(out, groups[code])
	}
	out = append(out, miruro.Subtitle{Label: "Desligada"})

	index := len(out) - 1
	if best, ok := miruro.PickSubtitle(subs, pref); ok {
		for i, sub := range out {
			if sub.File == best.File {
				index = i
				break
			}
		}
	}
	return out, index
}

func subtitleGroup(sub miruro.Subtitle) string {
	code := strings.ToLower(sub.Language)
	label := strings.ToLower(sub.Label)
	switch {
	case code == "por" || code == "pt" || code == "pob" || strings.Contains(label, "portug") ||
		strings.Contains(label, "brasil") || strings.Contains(label, "brazil"):
		return "pt"
	case code == "eng" || code == "en" || strings.Contains(label, "english"):
		return "en"
	case code == "spa" || code == "es" || strings.Contains(label, "spanish"):
		return "es"
	case code == "fre" || code == "fra" || strings.Contains(label, "french"):
		return "fr"
	case code == "ger" || code == "deu" || strings.Contains(label, "german"):
		return "de"
	case code == "ita" || strings.Contains(label, "italian"):
		return "it"
	case code == "jpn" || code == "ja" || strings.Contains(label, "japanese"):
		return "ja"
	default:
		return code
	}
}

func subtitlePriority(code string) int {
	switch code {
	case "pt":
		return 0
	case "en":
		return 1
	case "es":
		return 2
	case "fr":
		return 3
	case "de":
		return 4
	case "it":
		return 5
	case "ja":
		return 6
	default:
		return 7
	}
}

func betterSubtitle(candidate, current miruro.Subtitle) bool {
	if current.File == "" {
		return true
	}
	if candidate.Default && !current.Default {
		return true
	}
	label := strings.ToLower(candidate.Label)
	currentLabel := strings.ToLower(current.Label)
	return (strings.Contains(label, "brasil") || strings.Contains(label, "brazil") || strings.Contains(label, "crunchyroll")) &&
		!(strings.Contains(currentLabel, "brasil") || strings.Contains(currentLabel, "brazil") || strings.Contains(currentLabel, "crunchyroll"))
}

func chooseLabel(pref string) string {
	if strings.HasPrefix(strings.ToLower(pref), "en") {
		return "English"
	}
	return "PT-BR"
}
