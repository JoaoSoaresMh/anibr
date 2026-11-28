// Package store lê o histórico do ani-cli e a configuração da ANI CLI.
package store

import (
	"os"
	"path/filepath"
	"strings"
)

// HistoryEntry é uma linha do ani-hsts.
type HistoryEntry struct {
	Episode string
	ID      string
	Title   string
}

// HistoryPath segue as mesmas variáveis do ani-cli.
func HistoryPath() string {
	if dir := os.Getenv("ANI_CLI_HIST_DIR"); dir != "" {
		return filepath.Join(dir, "ani-hsts")
	}
	if state := os.Getenv("XDG_STATE_HOME"); state != "" {
		return filepath.Join(state, "ani-cli", "ani-hsts")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "state", "ani-cli", "ani-hsts")
}

// LoadHistory lê o histórico do caminho padrão.
func LoadHistory() ([]HistoryEntry, error) {
	return LoadHistoryFile(HistoryPath())
}

// LoadHistoryFile lê e inverte o histórico (o último assistido vem primeiro).
func LoadHistoryFile(path string) ([]HistoryEntry, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var entries []HistoryEntry
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 3 || strings.TrimSpace(parts[2]) == "" {
			continue
		}
		entries = append(entries, HistoryEntry{
			Episode: strings.TrimSpace(parts[0]),
			ID:      strings.TrimSpace(parts[1]),
			Title:   strings.TrimSpace(parts[2]),
		})
	}

	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
	return entries, nil
}
