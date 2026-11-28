package miruro

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"sort"
	"strings"
)

const (
	baseURL = "https://miruro.cx"
	agent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
)

// FileFetcher lê um HTML local; usado por ANIBR_HOME_SOURCE nos testes.
type FileFetcher struct {
	Path       string
	WatchPath  string
	MasterPath string
}

// Get devolve o conteúdo do arquivo, ignorando os parâmetros.
func (f FileFetcher) Get(context.Context, url.Values) ([]byte, error) {
	body, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, fmt.Errorf("miruro: ler %s: %w", f.Path, err)
	}
	return body, nil
}

// GetURL devolve um fixture específico por tipo de URL (testes).
func (f FileFetcher) GetURL(_ context.Context, rawURL string, _ map[string]string) ([]byte, error) {
	path := f.Path
	if strings.Contains(rawURL, "/watch/") && f.WatchPath != "" {
		path = f.WatchPath
	} else if f.MasterPath != "" {
		path = f.MasterPath
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("miruro: ler %s: %w", path, err)
	}
	return body, nil
}

// FuncFetcher permite injetar uma função em testes.
type FuncFetcher func(context.Context, url.Values) ([]byte, error)

// Get chama a função.
func (f FuncFetcher) Get(ctx context.Context, vals url.Values) ([]byte, error) {
	return f(ctx, vals)
}

// GetURL não é implementado por FuncFetcher; use um fetcher próprio.
func (f FuncFetcher) GetURL(context.Context, string, map[string]string) ([]byte, error) {
	return nil, errors.New("miruro: GetURL não implementado")
}

// CurlFetcher usa curl-impersonate, o mesmo transporte do ani-cli.
type CurlFetcher struct {
	Binary string
	Agent  string
}

// NewFetcher escolhe ANIBR_HOME_SOURCE (testes) ou curl-impersonate.
func NewFetcher() (Fetcher, error) {
	if path := os.Getenv("ANIBR_HOME_SOURCE"); path != "" {
		return FileFetcher{
			Path:       path,
			WatchPath:  os.Getenv("ANIBR_HOME_WATCH_SOURCE"),
			MasterPath: os.Getenv("ANIBR_HOME_MASTER_SOURCE"),
		}, nil
	}

	bin := os.Getenv("ANIBR_HOME_CURL")
	if bin == "" {
		for _, candidate := range []string{"curl_firefox135", "curl_chrome136", "curl_chrome116", "curl_ff117", "curl"} {
			if path, err := exec.LookPath(candidate); err == nil {
				bin = path
				break
			}
		}
	}
	if bin == "" {
		return nil, errors.New("miruro: curl-impersonate/curl não encontrado")
	}
	return &CurlFetcher{Binary: bin, Agent: agent}, nil
}

// Get executa curl --get com os parâmetros codificados.
func (f *CurlFetcher) Get(ctx context.Context, vals url.Values) ([]byte, error) {
	args := []string{"-sL", "-A", f.Agent, "--max-time", "20", "--get"}

	// Ordem fixa para facilitar logs/testes.
	keys := make([]string, 0, len(vals))
	for key := range vals {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		for _, value := range vals[key] {
			args = append(args, "--data-urlencode", key+"="+value)
		}
	}
	args = append(args, baseURL+"/search")

	cmd := exec.CommandContext(ctx, f.Binary, args...)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("miruro: curl: %w", err)
	}
	return out, nil
}

// GetURL baixa uma URL arbitrária (watch page, master HLS) com headers.
func (f *CurlFetcher) GetURL(ctx context.Context, rawURL string, headers map[string]string) ([]byte, error) {
	args := []string{"-sL", "-A", f.Agent, "--max-time", "20"}

	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if headers[key] != "" {
			args = append(args, "-H", key+": "+headers[key])
		}
	}
	args = append(args, rawURL)

	cmd := exec.CommandContext(ctx, f.Binary, args...)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("miruro: curl: %w", err)
	}
	return out, nil
}
