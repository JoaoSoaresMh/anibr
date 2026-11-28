package miruro

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// OriginalAudioCode identifica o áudio japonês original.
const OriginalAudioCode = "original"

// Stream é um servidor de vídeo de um provedor.
type Stream struct {
	Provider string
	Server   string
	URL      string
	Format   string
	Referer  string
	Origin   string
}

// Subtitle é uma legenda disponível no ssub/sub.
type Subtitle struct {
	Language string
	Label    string
	File     string
	Format   string
	Referer  string
	Origin   string
	Default  bool
}

// AudioOption é um idioma de áudio descoberto no master HLS.
type AudioOption struct {
	Code     string
	Name     string
	Provider string
	Server   string
	URL      string
	Referer  string
	Origin   string
	Default  bool
}

// WatchData é o watch page de um episódio.
type WatchData struct {
	Episodes   []string
	SubStreams []Stream
	DubStreams []Stream
	Subtitles  []Subtitle
}

// PlaySpec é o que o player precisa para tocar.
type PlaySpec struct {
	URL        string
	Referer    string
	Origin     string
	SubFile    string
	SubReferer string
	SubOrigin  string
	SubFormat  string
	AudioLang  string
	Title      string
}

var (
	reEpisode   = regexp.MustCompile(`(?:[,{;]number:|[.]number=)([0-9]+(?:\.[0-9]+)?)`)
	reWURL      = regexp.MustCompile(`url:"([^"]+)"`)
	reWFormat   = regexp.MustCompile(`format:"([^"]*)"`)
	reReferer   = regexp.MustCompile(`Referer:"([^"]*)"`)
	reOrigin    = regexp.MustCompile(`Origin:"([^"]*)"`)
	reSubLang   = regexp.MustCompile(`language:"([^"]*)"`)
	reSubLabel  = regexp.MustCompile(`label:"([^"]*)"`)
	reSubFile   = regexp.MustCompile(`file:"([^"]*)"`)
	reSubFormat = regexp.MustCompile(`format:"([^"]*)"`)
	reSubDef    = regexp.MustCompile(`default:(true|false)`)
	reAudioLang = regexp.MustCompile(`LANGUAGE="([^"]*)"`)
	reAudioName = regexp.MustCompile(`NAME="([^"]*)"`)
	reAudioDef  = regexp.MustCompile(`DEFAULT=YES`)
)

// ShowID extrai o show ID de anilist:show:mal.
func ShowID(animeID string) string {
	parts := strings.Split(animeID, ":")
	if len(parts) >= 2 && parts[1] != "" {
		return parts[1]
	}
	return animeID
}

// Watch baixa e parseia o watch page do episódio.
func (c *Client) Watch(ctx context.Context, animeID, episode string) (WatchData, error) {
	show := ShowID(animeID)
	if show == "" {
		return WatchData{}, errors.New("miruro: anime sem show id")
	}
	raw := fmt.Sprintf("%s/watch/%s/x?ep=%s", baseURL, url.PathEscape(show), url.QueryEscape(episode))
	body, err := c.Fetcher.GetURL(ctx, raw, nil)
	if err != nil {
		return WatchData{}, err
	}
	return ParseWatch(body)
}

// ParseWatch extrai episódios, streams e legendas do watch page.
func ParseWatch(body []byte) (WatchData, error) {
	text := string(body)
	lower := strings.ToLower(text)
	if strings.Contains(lower, "just a moment") {
		return WatchData{}, ErrBlocked
	}
	start := strings.Index(text, "tracks:[")
	if start < 0 {
		return WatchData{}, ErrUnsupported
	}
	rest := text[start+len("tracks:["):]
	end := strings.Index(rest, "],config:")
	if end < 0 {
		return WatchData{}, ErrUnsupported
	}
	trackText := rest[:end]

	data := WatchData{Episodes: parseEpisodes(text)}
	seenSub := map[string]bool{}
	seenDub := map[string]bool{}
	seenSubtitle := map[string]bool{}

	for _, part := range strings.Split(trackText, `{track:"`)[1:] {
		part = `{track:"` + part
		kind := part[len(`{track:"`):]
		if i := strings.Index(kind, `"`); i >= 0 {
			kind = kind[:i]
		}
		streams, subtitles := parseTrack(part)
		switch kind {
		case "dub":
			for _, s := range streams {
				if !seenDub[s.URL] {
					seenDub[s.URL] = true
					data.DubStreams = append(data.DubStreams, s)
				}
			}
		case "sub", "ssub":
			for _, s := range streams {
				if !seenSub[s.URL] {
					seenSub[s.URL] = true
					data.SubStreams = append(data.SubStreams, s)
				}
			}
		}
		for _, sub := range subtitles {
			if sub.File == "" || seenSubtitle[sub.File] {
				continue
			}
			seenSubtitle[sub.File] = true
			data.Subtitles = append(data.Subtitles, sub)
		}
	}
	return data, nil
}

func parseEpisodes(text string) []string {
	seen := map[string]bool{}
	var values []float64
	var raw = map[string]string{}
	for _, m := range reEpisode.FindAllStringSubmatch(text, -1) {
		value := m[1]
		number, err := strconv.ParseFloat(value, 64)
		if err != nil || seen[value] {
			continue
		}
		seen[value] = true
		values = append(values, number)
		raw[value] = value
	}
	sort.Float64s(values)
	out := make([]string, 0, len(values))
	for _, number := range values {
		out = append(out, raw[strconv.FormatFloat(number, 'f', -1, 64)])
	}
	return out
}

func parseTrack(track string) ([]Stream, []Subtitle) {
	var streams []Stream
	var subtitles []Subtitle

	for _, p := range strings.Split(track, `{provider:"`)[1:] {
		provider := p
		if i := strings.Index(provider, `"`); i >= 0 {
			provider = provider[:i]
		}
		providerReferer := ""
		providerOrigin := ""
		for _, srv := range strings.Split(p, `{server:"`)[1:] {
			srv = `{server:"` + srv
			server := srv[len(`{server:"`):]
			if i := strings.Index(server, `"`); i >= 0 {
				server = server[:i]
			}
			referer := find(reReferer, srv)
			origin := find(reOrigin, srv)
			if origin == "" {
				origin = originFromReferer(referer)
			}
			if providerReferer == "" {
				providerReferer = referer
				providerOrigin = origin
			}
			body := arrayBody(srv, "streams:[")
			for _, entry := range strings.Split(body, `{url:"`)[1:] {
				entry = `{url:"` + entry
				rawURL := unescapeJS(find(reWURL, entry))
				if rawURL == "" {
					continue
				}
				format := find(reWFormat, entry)
				streams = append(streams, Stream{
					Provider: provider, Server: server,
					URL: rawURL, Format: format,
					Referer: referer, Origin: origin,
				})
			}
		}
		subtitles = append(subtitles, parseSubtitleArrays(p, providerReferer, providerOrigin)...)
	}
	return streams, subtitles
}

func parseSubtitleArrays(s, referer, origin string) []Subtitle {
	var out []Subtitle
	offset := 0
	for {
		i := strings.Index(s[offset:], "subtitles:[")
		if i < 0 {
			break
		}
		start := offset + i + len("subtitles:[")
		body, next := arrayFrom(s, start)
		if next <= start {
			break
		}
		for _, entry := range strings.Split(body, `{language:"`)[1:] {
			entry = `{language:"` + entry
			file := unescapeJS(find(reSubFile, entry))
			if file == "" {
				continue
			}
			out = append(out, Subtitle{
				Language: strings.ToLower(find(reSubLang, entry)),
				Label:    unescapeJS(find(reSubLabel, entry)),
				File:     file,
				Format:   strings.ToLower(find(reSubFormat, entry)),
				Referer:  referer,
				Origin:   origin,
				Default:  find(reSubDef, entry) == "true",
			})
		}
		offset = next
	}
	return out
}

func arrayBody(s, marker string) string {
	i := strings.Index(s, marker)
	if i < 0 {
		return ""
	}
	body, _ := arrayFrom(s, i+len(marker))
	return body
}

func arrayFrom(s string, start int) (string, int) {
	depth := 1
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return s[start:i], i + 1
			}
		}
	}
	return "", start
}

// DiscoverAudio busca os idiomas de áudio nos masters dos provedores dublados.
func (c *Client) DiscoverAudio(ctx context.Context, data WatchData) []AudioOption {
	byProvider := map[string]Stream{}
	var providers []Stream
	for _, stream := range data.DubStreams {
		if stream.URL == "" {
			continue
		}
		if _, ok := byProvider[stream.Provider]; ok {
			continue
		}
		byProvider[stream.Provider] = stream
		providers = append(providers, stream)
	}

	var mu sync.Mutex
	var options []AudioOption
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)

	for _, stream := range providers {
		stream := stream
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			headers := map[string]string{}
			if stream.Referer != "" {
				headers["Referer"] = stream.Referer
			}
			if stream.Origin != "" {
				headers["Origin"] = stream.Origin
			}
			body, err := c.Fetcher.GetURL(ctx, stream.URL, headers)
			if err != nil {
				return
			}
			for _, line := range strings.Split(string(body), "\n") {
				if !strings.Contains(line, "#EXT-X-MEDIA") || !strings.Contains(line, "TYPE=AUDIO") {
					continue
				}
				option := AudioOption{
					Code:     find(reAudioLang, line),
					Name:     find(reAudioName, line),
					Provider: stream.Provider, Server: stream.Server,
					URL: stream.URL, Referer: stream.Referer, Origin: stream.Origin,
					Default: reAudioDef.MatchString(line),
				}
				if option.Name == "" {
					option.Name = option.Code
				}
				mu.Lock()
				options = append(options, option)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if len(options) == 0 && len(providers) > 0 {
		s := providers[0]
		options = append(options, AudioOption{
			Name:     "Dublado (" + s.Provider + ")",
			Provider: s.Provider, Server: s.Server,
			URL: s.URL, Referer: s.Referer, Origin: s.Origin,
		})
	}

	return dedupeAudio(options)
}

func dedupeAudio(options []AudioOption) []AudioOption {
	seen := map[string]bool{}
	out := make([]AudioOption, 0, len(options))
	for _, option := range options {
		key := strings.ToLower(option.Code + "|" + option.Name + "|" + option.Provider)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, option)
	}
	return out
}

// PickSubtitle escolhe a legenda pela preferência (pt-BR/en/off).
func PickSubtitle(subs []Subtitle, pref string) (Subtitle, bool) {
	pref = strings.ToLower(pref)
	if pref == "off" {
		return Subtitle{}, false
	}

	pick := func(lang string) (Subtitle, bool) {
		var candidates []Subtitle
		for _, sub := range subs {
			if subtitleMatches(sub, lang) {
				candidates = append(candidates, sub)
			}
		}
		if len(candidates) == 0 {
			return Subtitle{}, false
		}
		for _, sub := range candidates {
			label := strings.ToLower(sub.Label)
			if strings.Contains(label, "brasil") || strings.Contains(label, "brazil") ||
				strings.Contains(label, "crunchyroll") || sub.Default {
				return sub, true
			}
		}
		return candidates[0], true
	}

	if strings.HasPrefix(pref, "pt") || strings.HasPrefix(pref, "por") {
		if sub, ok := pick("pt"); ok {
			return sub, true
		}
	}
	if strings.HasPrefix(pref, "en") || strings.HasPrefix(pref, "eng") {
		if sub, ok := pick("en"); ok {
			return sub, true
		}
	}
	if sub, ok := pick("en"); ok {
		return sub, true
	}
	return Subtitle{}, false
}

func subtitleMatches(sub Subtitle, lang string) bool {
	code := strings.ToLower(sub.Language)
	label := strings.ToLower(sub.Label)
	switch lang {
	case "pt":
		return code == "por" || code == "pt" || code == "pob" || code == "pt-br" ||
			strings.Contains(label, "portug") || strings.Contains(label, "brasil") || strings.Contains(label, "brazil")
	case "en":
		return code == "eng" || code == "en" || strings.Contains(label, "english")
	}
	return false
}

// AudioMatchesPref informa se um áudio combina com pt-BR/en.
func AudioMatchesPref(option AudioOption, pref string) bool {
	code := strings.ToLower(option.Code)
	name := strings.ToLower(option.Name)
	pref = strings.ToLower(pref)
	if strings.HasPrefix(pref, "pt") || strings.HasPrefix(pref, "por") {
		return code == "por" || code == "pt" || code == "pt-br" || code == "pob" ||
			strings.Contains(name, "portug") || strings.Contains(name, "brasil") || strings.Contains(name, "brazil")
	}
	if strings.HasPrefix(pref, "en") || strings.HasPrefix(pref, "eng") {
		return code == "eng" || code == "en" || strings.Contains(name, "english")
	}
	return false
}

// BuildPlay escolhe o stream e monta os argumentos de reprodução.
func BuildPlay(data WatchData, animeTitle, episode string, audio AudioOption, sub *Subtitle) (PlaySpec, error) {
	var stream Stream
	if audio.Code == OriginalAudioCode {
		stream = pickStream(data.SubStreams)
		if stream.URL == "" {
			stream = pickStream(data.DubStreams)
		}
	} else {
		for _, candidate := range data.DubStreams {
			if candidate.Provider == audio.Provider && candidate.Server == audio.Server {
				stream = candidate
				break
			}
		}
		if stream.URL == "" {
			stream = pickStream(data.DubStreams)
		}
	}
	if stream.URL == "" {
		return PlaySpec{}, errors.New("miruro: nenhum stream para este episódio")
	}

	spec := PlaySpec{
		URL:       stream.URL,
		Referer:   stream.Referer,
		Origin:    stream.Origin,
		AudioLang: audio.Code,
		Title:     animeTitle + " Episode " + episode,
	}
	if audio.Code == OriginalAudioCode {
		spec.AudioLang = ""
	}
	if spec.Referer == "" {
		spec.Referer = audio.Referer
	}
	if spec.Origin == "" {
		spec.Origin = originFromReferer(spec.Referer)
	}
	if sub != nil && sub.File != "" {
		spec.SubFile = sub.File
		spec.SubReferer = sub.Referer
		spec.SubOrigin = sub.Origin
		spec.SubFormat = sub.Format
	}
	return spec, nil
}

func originFromReferer(referer string) string {
	parsed, err := url.Parse(referer)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host
}

func pickStream(streams []Stream) Stream {
	for _, stream := range streams {
		if strings.EqualFold(stream.Format, "hls") || strings.Contains(stream.URL, ".m3u8") {
			return stream
		}
	}
	if len(streams) > 0 {
		return streams[0]
	}
	return Stream{}
}
