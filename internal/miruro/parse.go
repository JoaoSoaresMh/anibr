package miruro

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	reID           = regexp.MustCompile(`\{id:"([^"]+)"`)
	reMAL          = regexp.MustCompile(`mal:\["([^"]*)"\]`)
	reAniList      = regexp.MustCompile(`anilist:\["([^"]*)"\]`)
	reFormat       = regexp.MustCompile(`format:"([^"]*)"`)
	reStatus       = regexp.MustCompile(`status:"([^"]*)"`)
	reEpisodeCount = regexp.MustCompile(`episode_count:(-?[0-9]+)`)
	reScore        = regexp.MustCompile(`average_score:(-?[0-9]+)`)
	reYear         = regexp.MustCompile(`season_year:(-?[0-9]+)`)
	rePopularity   = regexp.MustCompile(`popularity:(-?[0-9]+)`)
	reDescription  = regexp.MustCompile(`description:"((?:\\.|[^"\\])*)"`)
	reEnglish      = regexp.MustCompile(`english:"((?:\\.|[^"\\])*)"`)
	reRomaji       = regexp.MustCompile(`romaji:"((?:\\.|[^"\\])*)"`)
	reNative       = regexp.MustCompile(`native:"((?:\\.|[^"\\])*)"`)
	reNextCursor   = regexp.MustCompile(`nextCursor:"([^"]*)"`)
	reHasMore      = regexp.MustCompile(`hasMore:(true|false)`)
)

// ParseSearch extrai os itens e a paginação do HTML do /search.
func ParseSearch(body []byte) ([]Anime, PageInfo, error) {
	page := PageInfo{}
	text := string(body)

	lower := strings.ToLower(text)
	if strings.Contains(lower, "just a moment") {
		return nil, page, ErrBlocked
	}
	if strings.Contains(lower, "unsupported request parameters") {
		return nil, page, ErrUnsupported
	}

	if m := reNextCursor.FindStringSubmatch(text); len(m) == 2 {
		page.NextCursor = m[1]
	}
	if m := reHasMore.FindStringSubmatch(text); len(m) == 2 {
		page.HasMore = m[1] == "true"
	}

	start := strings.Index(text, "items:[")
	if start < 0 {
		return nil, page, ErrUnsupported
	}
	rest := text[start+len("items:["):]
	end := strings.Index(rest, "],entityItems:")
	if end < 0 {
		return nil, page, ErrUnsupported
	}

	raw := strings.TrimSpace(rest[:end])
	if raw == "" {
		return nil, page, nil
	}

	parts := strings.Split(raw, `},{id:"`)
	items := make([]Anime, 0, len(parts))
	for i, part := range parts {
		if i > 0 {
			part = `{id:"` + part
		}
		if anime, ok := parseItem(part); ok {
			items = append(items, anime)
		}
	}
	return items, page, nil
}

func parseItem(item string) (Anime, bool) {
	showID := find(reID, item)
	if showID == "" {
		return Anime{}, false
	}

	anilistID := find(reAniList, item)
	malID := find(reMAL, item)

	title := ""
	if titlePart := between(item, "title:{", "}"); titlePart != "" {
		title = firstNonEmpty(
			unescapeJS(find(reEnglish, titlePart)),
			unescapeJS(find(reRomaji, titlePart)),
			unescapeJS(find(reNative, titlePart)),
		)
	}
	if title == "" {
		return Anime{}, false
	}

	return Anime{
		ID:           strings.Join([]string{anilistID, showID, malID}, ":"),
		AniListID:    anilistID,
		MALID:        malID,
		Title:        title,
		Format:       find(reFormat, item),
		Status:       find(reStatus, item),
		EpisodeCount: atoi(find(reEpisodeCount, item)),
		Score:        atoi(find(reScore, item)),
		Year:         atoi(find(reYear, item)),
		Popularity:   atoi(find(rePopularity, item)),
		Description:  unescapeJS(find(reDescription, item)),
	}, true
}

func find(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); len(m) == 2 {
		return m[1]
	}
	return ""
}

func between(s, prefix, suffix string) string {
	i := strings.Index(s, prefix)
	if i < 0 {
		return ""
	}
	rest := s[i+len(prefix):]
	j := strings.Index(rest, suffix)
	if j < 0 {
		return ""
	}
	return rest[:j]
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func unescapeJS(s string) string {
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, `\/`, `/`)
	if unquoted, err := strconv.Unquote(`"` + s + `"`); err == nil {
		return unquoted
	}
	replacer := strings.NewReplacer(
		`\\`, `\`,
		`\"`, `"`,
		`\n`, "\n",
		`\r`, "\r",
		`\t`, "\t",
	)
	return replacer.Replace(s)
}
