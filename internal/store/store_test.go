package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadHistoryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ani-hsts")
	content := "1\tal:111\tAnime A\n12\tal:222\tAnime B\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	entries, err := LoadHistoryFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %d", len(entries))
	}
	// O último assistido vem primeiro.
	if entries[0].Title != "Anime B" || entries[0].Episode != "12" {
		t.Errorf("primeiro = %+v", entries[0])
	}
	if entries[1].Title != "Anime A" || entries[1].ID != "al:111" {
		t.Errorf("segundo = %+v", entries[1])
	}
}

func TestLoadHistoryMissing(t *testing.T) {
	entries, err := LoadHistoryFile(filepath.Join(t.TempDir(), "nada"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %+v", entries)
	}
}

func TestConfigRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg := Config{Language: "en"}
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if got := LoadConfig(); got.Language != "en" {
		t.Errorf("language = %q", got.Language)
	}
	if NextLanguage("en") != "pt-BR" || NextLanguage("pt-BR") != "en" {
		t.Error("NextLanguage não alterna")
	}
	if LanguageLabel("en") != "English" || LanguageLabel("pt-BR") != "PT-BR" {
		t.Error("LanguageLabel")
	}
}

func TestConfigMigratesLegacy(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	legacy := filepath.Join(dir, "ani-cli-ui", "config.json")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte(`{"language":"en"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := LoadConfig(); got.Language != "en" {
		t.Errorf("language = %q", got.Language)
	}
	fresh := filepath.Join(dir, "anibr", "config.json")
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("config nova não foi criada: %v", err)
	}
}

func TestConfigInvalid(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "anibr", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := LoadConfig(); got.Language != DefaultLanguage {
		t.Errorf("language = %q", got.Language)
	}
}
