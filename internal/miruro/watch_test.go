package miruro

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
)

type watchFetcher struct {
	watch  string
	master string
	urls   []string
}

func (f *watchFetcher) Get(context.Context, url.Values) ([]byte, error) {
	return nil, errors.New("não usado")
}

func (f *watchFetcher) GetURL(_ context.Context, rawURL string, _ map[string]string) ([]byte, error) {
	f.urls = append(f.urls, rawURL)
	if strings.Contains(rawURL, "dub.example") {
		return os.ReadFile(f.master)
	}
	return os.ReadFile(f.watch)
}

func watchFixture(t *testing.T) (*watchFetcher, WatchData) {
	t.Helper()
	fetcher := &watchFetcher{
		watch:  "../../tests/fixtures/watch.html",
		master: "../../tests/fixtures/master.m3u8",
	}
	body, err := os.ReadFile(fetcher.watch)
	if err != nil {
		t.Fatal(err)
	}
	data, err := ParseWatch(body)
	if err != nil {
		t.Fatal(err)
	}
	return fetcher, data
}

func TestParseWatch(t *testing.T) {
	_, data := watchFixture(t)

	wantEps := []string{"1", "2", "2.5"}
	if len(data.Episodes) != len(wantEps) {
		t.Fatalf("episódios = %v", data.Episodes)
	}
	for i := range wantEps {
		if data.Episodes[i] != wantEps[i] {
			t.Errorf("episódio %d = %q", i, data.Episodes[i])
		}
	}
	if len(data.SubStreams) != 2 || len(data.DubStreams) != 1 {
		t.Fatalf("sub=%d dub=%d", len(data.SubStreams), len(data.DubStreams))
	}
	if data.DubStreams[0].Provider != "dubsrc" || data.DubStreams[0].Referer != "https://dub.example/" {
		t.Errorf("dub = %+v", data.DubStreams[0])
	}
	if len(data.Subtitles) != 3 {
		t.Fatalf("legendas = %d", len(data.Subtitles))
	}
	if data.Subtitles[0].Format != "vtt" || data.Subtitles[0].Referer != "https://ref.example/" {
		t.Errorf("metadados da legenda = %+v", data.Subtitles[0])
	}
}

func TestDiscoverAudio(t *testing.T) {
	fetcher, data := watchFixture(t)
	client := NewClient(fetcher)
	options := client.DiscoverAudio(context.Background(), data)
	if len(options) != 2 {
		t.Fatalf("options = %+v", options)
	}
	foundPT := false
	for _, option := range options {
		if option.Code == "por" && option.Name == "Portuguese" {
			foundPT = true
		}
	}
	if !foundPT {
		t.Errorf("português não encontrado: %+v", options)
	}
	if len(fetcher.urls) != 1 {
		t.Errorf("urls = %v", fetcher.urls)
	}
}

func TestPickSubtitle(t *testing.T) {
	_, data := watchFixture(t)
	sub, ok := PickSubtitle(data.Subtitles, "pt-BR")
	if !ok || !strings.Contains(sub.Label, "Brasil") {
		t.Errorf("pt = %+v %v", sub, ok)
	}
	sub, ok = PickSubtitle(data.Subtitles, "en")
	if !ok || sub.Language != "eng" {
		t.Errorf("en = %+v %v", sub, ok)
	}
}

func TestBuildPlay(t *testing.T) {
	_, data := watchFixture(t)

	sub, _ := PickSubtitle(data.Subtitles, "pt-BR")
	original, err := BuildPlay(data, "Frieren", "1", AudioOption{Code: OriginalAudioCode}, &sub)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(original.URL, "sub.m3u8") {
		t.Errorf("url = %q", original.URL)
	}
	if original.AudioLang != "" {
		t.Errorf("audio lang original = %q", original.AudioLang)
	}
	if !strings.Contains(original.SubFile, "pt.vtt") {
		t.Errorf("sub = %q", original.SubFile)
	}

	dub, err := BuildPlay(data, "Frieren", "2", AudioOption{Code: "por", Provider: "dubsrc", Server: "d1"}, &sub)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(dub.URL, "dub.example") || dub.AudioLang != "por" {
		t.Errorf("dub = %+v", dub)
	}
}

func TestAudioMatchesPref(t *testing.T) {
	if !AudioMatchesPref(AudioOption{Code: "por", Name: "Portuguese"}, "pt-BR") {
		t.Error("português não casou")
	}
	if !AudioMatchesPref(AudioOption{Code: "eng", Name: "English"}, "en") {
		t.Error("inglês não casou")
	}
	if AudioMatchesPref(AudioOption{Code: "jpn", Name: "Japanese"}, "pt-BR") {
		t.Error("japonês casou com pt-BR")
	}
}
