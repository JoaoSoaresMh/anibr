package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Config guarda preferências da home.
type Config struct {
	Language string `json:"language"`
}

// DefaultLanguage é a preferência inicial (PT-BR > inglês).
const DefaultLanguage = "pt-BR"

// LanguageLabel devolve o rótulo exibido na UI.
func LanguageLabel(language string) string {
	switch normalizeLanguage(language) {
	case "en":
		return "English"
	default:
		return "PT-BR"
	}
}

// NextLanguage alterna entre PT-BR e English.
func NextLanguage(language string) string {
	if normalizeLanguage(language) == "en" {
		return "pt-BR"
	}
	return "en"
}

func normalizeLanguage(language string) string {
	if strings.EqualFold(language, "en") || strings.EqualFold(language, "english") {
		return "en"
	}
	return "pt-BR"
}

// ConfigPath segue XDG_CONFIG_HOME.
func ConfigPath() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "anibr", "config.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "anibr", "config.json")
}

func legacyConfigPath() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "ani-cli-ui", "config.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "ani-cli-ui", "config.json")
}

// LoadConfig lê a configuração; ausente ou inválida vira o padrão.
// Também migra a preferência do nome antigo (ani-cli-ui) uma vez.
func LoadConfig() Config {
	cfg := Config{Language: DefaultLanguage}
	path := ConfigPath()
	if path == "" {
		return cfg
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		legacy := legacyConfigPath()
		if legacy != "" && legacy != path {
			if old, readErr := os.ReadFile(legacy); readErr == nil {
				var migrated Config
				if json.Unmarshal(old, &migrated) == nil {
					migrated.Language = normalizeLanguage(migrated.Language)
					_ = SaveConfig(migrated)
					return migrated
				}
			}
		}
		return cfg
	}
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{Language: DefaultLanguage}
	}
	cfg.Language = normalizeLanguage(cfg.Language)
	return cfg
}

// SaveConfig grava a configuração criando o diretório se preciso.
func SaveConfig(cfg Config) error {
	path := ConfigPath()
	if path == "" {
		return os.ErrInvalid
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(Config{Language: normalizeLanguage(cfg.Language)}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
