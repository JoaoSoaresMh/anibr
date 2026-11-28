package miruro

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"sort"
)

const (
	baseURL = "https://miruro.cx"
	agent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
)

// FileFetcher lê um HTML local; usado por ANI_HOME_SOURCE nos testes.
type FileFetcher struct {
	Path string
}

// Get devolve o conteúdo do arquivo, ignorando os parâmetros.
func (f FileFetcher) Get(context.Context, url.Values) ([]byte, error) {
	body, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, fmt.Errorf("miruro: ler %s: %w", f.Path, err)
	}
	return body, nil
}

// FuncFetcher permite injetar uma função em testes.
type FuncFetcher func(context.Context, url.Values) ([]byte, error)

// Get chama a função.
func (f FuncFetcher) Get(ctx context.Context, vals url.Values) ([]byte, error) {
	return f(ctx, vals)
}

// CurlFetcher usa curl-impersonate, o mesmo transporte do ani-cli.
type CurlFetcher struct {
	Binary string
	Agent  string
}

// NewFetcher escolhe ANI_HOME_SOURCE (testes) ou curl-impersonate.
func NewFetcher() (Fetcher, error) {
	if path := os.Getenv("ANI_HOME_SOURCE"); path != "" {
		return FileFetcher{Path: path}, nil
	}

	bin := os.Getenv("ANI_HOME_CURL")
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
