package miruro

import (
	"context"
	"net/url"
	"os"
	"testing"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile("../../tests/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestParseSearch(t *testing.T) {
	items, page, err := ParseSearch(fixture(t, "home-search.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("itens = %d", len(items))
	}

	first := items[0]
	if first.Title != "English A" {
		t.Errorf("título = %q", first.Title)
	}
	if first.ID != "111:showA:11" {
		t.Errorf("id = %q", first.ID)
	}
	if first.AniListID != "111" || first.MALID != "11" {
		t.Errorf("ids = %q/%q", first.AniListID, first.MALID)
	}
	if first.Format != "TV" || first.Status != "FINISHED" {
		t.Errorf("formato/status = %q/%q", first.Format, first.Status)
	}
	if first.EpisodeCount != 12 || first.Score != 88 || first.Year != 2023 {
		t.Errorf("meta = %+v", first)
	}
	if first.Description != "A story about adventure." {
		t.Errorf("descrição = %q", first.Description)
	}

	if items[1].Title != "Romaji B" {
		t.Errorf("fallback romaji = %q", items[1].Title)
	}
	if page.NextCursor != "cursor2" || !page.HasMore {
		t.Errorf("paginação = %+v", page)
	}
}

func TestParseSearchEmpty(t *testing.T) {
	items, page, err := ParseSearch(fixture(t, "home-empty.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Errorf("itens = %d", len(items))
	}
	if page.HasMore || page.NextCursor != "" {
		t.Errorf("paginação = %+v", page)
	}
}

func TestParseSearchBlocked(t *testing.T) {
	if _, _, err := ParseSearch(fixture(t, "home-blocked.html")); err != ErrBlocked {
		t.Errorf("erro = %v", err)
	}
}

func TestParseSearchUnsupported(t *testing.T) {
	if _, _, err := ParseSearch([]byte("<html><title>Unsupported request parameters.</title></html>")); err != ErrUnsupported {
		t.Errorf("erro = %v", err)
	}
}

func TestClientSearchParams(t *testing.T) {
	var got url.Values
	fetcher := FuncFetcher(func(_ context.Context, vals url.Values) ([]byte, error) {
		got = vals
		return fixture(t, "home-empty.html"), nil
	})
	client := NewClient(fetcher)
	_, err := client.Search(context.Background(), SearchParams{
		Query:  "naruto",
		Genre:  "Action",
		Cursor: "abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("q") != "naruto" || got.Get("genres") != "Action" || got.Get("cursor") != "abc" {
		t.Errorf("params = %v", got)
	}
}

func TestUnescapeJS(t *testing.T) {
	got := unescapeJS(`linha 1\nlinha \"2\"`)
	want := "linha 1\nlinha \"2\""
	if got != want {
		t.Errorf("unescape = %q, quer %q", got, want)
	}
}
