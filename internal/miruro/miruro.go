// Package miruro expõe a busca do Miruro usada pela home da ANI CLI.
// A reprodução continua no ani-cli; aqui só há descoberta.
package miruro

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"
)

// Anime é um resultado de busca.
type Anime struct {
	ID           string
	AniListID    string
	MALID        string
	Title        string
	Format       string
	Status       string
	EpisodeCount int
	Score        int
	Year         int
	Popularity   int
	Description  string
	StartDate    time.Time
}

// SearchParams são os filtros aceitos pela busca. Sort fica no cliente
// porque o Miruro só aceita o padrão, "title" e "duration" no servidor.
type SearchParams struct {
	Query    string
	Genre    string
	Cursor   string
	Season   string
	YearFrom string
	YearTo   string
}

// PageInfo é a paginação por cursor do Miruro (page=N responde 400).
type PageInfo struct {
	NextCursor string
	HasMore    bool
}

// SearchResult é uma página de resultados.
type SearchResult struct {
	Items []Anime
	Page  PageInfo
}

// Erros classificados para a UI mostrar uma mensagem útil.
var (
	ErrBlocked     = errors.New("miruro: bloqueado pelo Cloudflare")
	ErrUnsupported = errors.New("miruro: resposta não reconhecida")
)

// Fetcher abstrai o HTTP (curl-impersonate na produção, arquivo nos testes).
type Fetcher interface {
	Get(ctx context.Context, params url.Values) ([]byte, error)
	GetURL(ctx context.Context, rawURL string, headers map[string]string) ([]byte, error)
}

// Client consulta a busca do Miruro.
type Client struct {
	Fetcher Fetcher
}

// NewClient cria um cliente com o fetcher informado.
func NewClient(fetcher Fetcher) *Client {
	return &Client{Fetcher: fetcher}
}

// Search executa /search e devolve itens + paginação.
func (c *Client) Search(ctx context.Context, p SearchParams) (SearchResult, error) {
	if c == nil || c.Fetcher == nil {
		return SearchResult{}, errors.New("miruro: cliente sem fetcher")
	}

	vals := url.Values{}
	if p.Query != "" {
		vals.Set("q", p.Query)
	}
	if p.Genre != "" {
		vals.Set("genres", p.Genre)
	}
	if p.Cursor != "" {
		vals.Set("cursor", p.Cursor)
	}
	if p.Season != "" {
		vals.Set("season", p.Season)
	}
	if p.YearFrom != "" {
		vals.Set("yearFrom", p.YearFrom)
	}
	if p.YearTo != "" {
		vals.Set("yearTo", p.YearTo)
	}

	body, err := c.Fetcher.Get(ctx, vals)
	if err != nil {
		return SearchResult{}, err
	}
	items, page, err := ParseSearch(body)
	if err != nil {
		return SearchResult{}, err
	}
	return SearchResult{Items: items, Page: page}, nil
}

// DescribeError traduz os erros mais comuns para a UI.
func DescribeError(err error) string {
	switch {
	case errors.Is(err, ErrBlocked):
		return "Cloudflare bloqueou a busca; verifique o curl-impersonate."
	case errors.Is(err, ErrUnsupported):
		return "O Miruro respondeu num formato inesperado."
	default:
		return fmt.Sprintf("Falha na busca: %v", err)
	}
}
