package menu

import (
	"bytes"
	"strings"
	"testing"
)

func TestDetectScreen(t *testing.T) {
	cases := []struct {
		prompt string
		want   Screen
	}{
		{"Search anime: ", ScreenSearch},
		{"Select genre: ", ScreenGenre},
		{"Select anime: ", ScreenAnime},
		{"Select episode: ", ScreenEpisode},
		{"Select Quality: ", ScreenQuality},
		{"Playing episode 3 of Naruto... ", ScreenPostPlay},
		{"anything else", ScreenGeneric},
	}
	for _, c := range cases {
		if got := DetectScreen(c.prompt); got != c.want {
			t.Errorf("DetectScreen(%q) = %v, quer %v", c.prompt, got, c.want)
		}
	}
}

func TestParseInvocation(t *testing.T) {
	inv, err := ParseInvocation([]string{"--filter", "^7$", "Select episode: "})
	if err != nil {
		t.Fatal(err)
	}
	if inv.Prompt != "Select episode: " {
		t.Errorf("prompt = %q", inv.Prompt)
	}
	if !inv.HasFilter || inv.Filter != "^7$" {
		t.Errorf("filter = %q (set=%v)", inv.Filter, inv.HasFilter)
	}
	if inv.Screen != ScreenEpisode || !inv.Multi {
		t.Errorf("screen = %v, multi = %v", inv.Screen, inv.Multi)
	}

	inv, err = ParseInvocation([]string{"--filter=quit", "Playing episode 1 of X... "})
	if err != nil {
		t.Fatal(err)
	}
	if inv.Filter != "quit" || inv.Screen != ScreenPostPlay {
		t.Errorf("filter = %q, screen = %v", inv.Filter, inv.Screen)
	}
	if inv.Multi {
		t.Error("pós-play não deve habilitar multi")
	}

	if _, err := ParseInvocation(nil); err == nil {
		t.Error("esperava erro sem argumentos")
	}
}

func TestReadItems(t *testing.T) {
	in := "1 Naruto\n20\tNaruto Shippuden\n\n3 Boruto: Naruto Next Generations\r\n"
	items, err := ReadItems(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"1 Naruto", "20\tNaruto Shippuden", "3 Boruto: Naruto Next Generations"}
	if len(items) != len(want) {
		t.Fatalf("itens = %q", items)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Errorf("item %d = %q, quer %q", i, items[i], want[i])
		}
	}
}

func TestMatches(t *testing.T) {
	cases := []struct {
		line, query string
		want        bool
	}{
		{"2 Naruto: Shippuden", "shippuden", true},
		{"2 Naruto: Shippuden", "^2 ", true},
		{"2 Naruto: Shippuden", "^1 ", false},
		{"2 Naruto: Shippuden", "shippuden$", true},
		{"2 Naruto: Shippuden", "^2 Naruto: Shippuden$", true},
		{"1 Naruto", "naruto ship", false},
		{"2 Naruto: Shippuden", "naruto ship", true},
		{"2 Naruto: Shippuden", "naruto !ship", false},
		{"1 Naruto", "^7$", false},
	}
	for _, c := range cases {
		if got := Matches(c.line, c.query); got != c.want {
			t.Errorf("Matches(%q, %q) = %v, quer %v", c.line, c.query, got, c.want)
		}
	}
}

func TestFilterPreservesOrder(t *testing.T) {
	items := []string{"1 Naruto", "2 Naruto: Shippuden", "3 Boruto"}
	got := Filter(items, "naruto")
	want := []int{0, 1}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Filter = %v, quer %v", got, want)
	}
}

func TestEmitSelection(t *testing.T) {
	var buf bytes.Buffer
	if err := EmitSelection(&buf, []string{"1 Naruto", "3"}); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "1 Naruto\n3\n" {
		t.Errorf("saída = %q", buf.String())
	}
}

func TestReadTextFromSource(t *testing.T) {
	t.Setenv("ANIBR_MENU_TEXT_SOURCE", "../../tests/fixtures/search.txt")
	q, err := ReadText(strings.NewReader("ignorado\n"))
	if err != nil {
		t.Fatal(err)
	}
	if q != "naruto" {
		t.Errorf("query = %q", q)
	}
}
