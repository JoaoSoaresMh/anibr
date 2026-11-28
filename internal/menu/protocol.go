// Package menu implementa o protocolo ANI_CLI_MENU do ani-cli 5.2:
// argumentos, itens do stdin, detecção de tela, filtro e emissão da seleção.
package menu

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Screen identifica qual menu o ani-cli está pedindo.
type Screen int

const (
	ScreenGeneric Screen = iota
	ScreenSearch
	ScreenGenre
	ScreenAnime
	ScreenEpisode
	ScreenQuality
	ScreenPostPlay
)

// Invocation é a chamada feita pelo ani-cli ao programa de menu.
type Invocation struct {
	Prompt    string
	Flags     []string
	Filter    string
	HasFilter bool
	Screen    Screen
	Multi     bool
}

// ParseInvocation interpreta [flags extras...] "<prompt>".
// O último argumento é sempre o prompt; os anteriores podem conter --filter.
func ParseInvocation(args []string) (Invocation, error) {
	if len(args) == 0 {
		return Invocation{}, fmt.Errorf("uso: anibr-menu [flags...] <prompt>")
	}

	inv := Invocation{Prompt: args[len(args)-1]}
	for i := 0; i < len(args)-1; i++ {
		arg := args[i]
		switch {
		case arg == "--filter":
			if i+1 < len(args)-1 {
				i++
				inv.Filter = args[i]
				inv.HasFilter = true
			}
		case strings.HasPrefix(arg, "--filter="):
			inv.Filter = strings.TrimPrefix(arg, "--filter=")
			inv.HasFilter = true
		default:
			inv.Flags = append(inv.Flags, arg)
		}
	}

	inv.Screen = DetectScreen(inv.Prompt)
	inv.Multi = inv.Screen == ScreenEpisode
	for _, f := range inv.Flags {
		switch f {
		case "--multi", "-m", "--multi-select":
			inv.Multi = true
		}
	}
	return inv, nil
}

// DetectScreen infere a tela a partir do prompt do ani-cli.
func DetectScreen(prompt string) Screen {
	p := strings.ToLower(prompt)
	switch {
	case strings.Contains(p, "search anime"):
		return ScreenSearch
	case strings.Contains(p, "select genre"):
		return ScreenGenre
	case strings.Contains(p, "select episode"):
		return ScreenEpisode
	case strings.Contains(p, "select anime"):
		return ScreenAnime
	case strings.Contains(p, "select quality"):
		return ScreenQuality
	case strings.Contains(p, "playing episode"):
		return ScreenPostPlay
	default:
		return ScreenGeneric
	}
}

// ReadItems lê um item por linha, preservando espaços e TABs internos.
func ReadItems(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var items []string
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		items = append(items, line)
	}
	return items, scanner.Err()
}

// ReadText obtém a query do modo texto (stdin vazio).
// Ordem: ANIBR_MENU_TEXT_SOURCE (testes), /dev/tty (uso real), fallback.
func ReadText(fallback io.Reader) (string, error) {
	if path := os.Getenv("ANIBR_MENU_TEXT_SOURCE"); path != "" {
		if f, err := os.Open(path); err == nil {
			defer f.Close()
			return firstLine(f)
		}
	}

	if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
		defer tty.Close()
		fmt.Fprint(tty, "\n  \033[38;2;139;184;233mSearch anime:\033[0m ")
		q, err := firstLine(tty)
		fmt.Fprintln(tty)
		return q, err
	}

	return firstLine(fallback)
}

func firstLine(r io.Reader) (string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	if scanner.Scan() {
		return strings.TrimSuffix(scanner.Text(), "\r"), nil
	}
	return "", scanner.Err()
}

// Matches aplica a busca no estilo estendido do fzf:
// termos separados por espaço são AND; ^ e $ ancoram; ! nega.
func Matches(line, query string) bool {
	line = strings.ToLower(line)
	for _, term := range strings.Fields(strings.ToLower(query)) {
		neg := strings.HasPrefix(term, "!")
		if neg {
			term = term[1:]
		}
		if term == "" {
			continue
		}
		ok := matchTerm(line, term)
		if neg == ok {
			return false
		}
	}
	return true
}

func matchTerm(line, term string) bool {
	prefix := strings.HasPrefix(term, "^")
	suffix := strings.HasSuffix(term, "$")
	core := strings.TrimSuffix(strings.TrimPrefix(term, "^"), "$")
	switch {
	case prefix && suffix:
		return line == core
	case prefix:
		return strings.HasPrefix(line, core)
	case suffix:
		return strings.HasSuffix(line, core)
	default:
		return strings.Contains(line, core)
	}
}

// Filter devolve os índices dos itens que casam, na ordem original.
func Filter(items []string, query string) []int {
	idxs := make([]int, 0, len(items))
	for i, item := range items {
		if Matches(item, query) {
			idxs = append(idxs, i)
		}
	}
	return idxs
}

// EmitSelection escreve a seleção, uma linha por item, sem decoração.
func EmitSelection(w io.Writer, lines []string) error {
	bw := bufio.NewWriter(w)
	for _, line := range lines {
		if _, err := fmt.Fprintln(bw, line); err != nil {
			return err
		}
	}
	return bw.Flush()
}
