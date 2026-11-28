package anilist

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStartDates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("método = %s", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"ids":[1,2]`) {
			t.Errorf("corpo = %s", body)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":{"Page":{"media":[{"id":1,"startDate":{"year":2026,"month":10,"day":3}},{"id":2,"startDate":{"year":null,"month":null,"day":null}}]}}}`)
	}))
	defer server.Close()

	client := &Client{Endpoint: server.URL, HTTP: server.Client()}
	dates, err := client.StartDates(context.Background(), []int{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 1 || dates[1].Month() != 10 || dates[1].Day() != 3 {
		t.Errorf("dates = %+v", dates)
	}
	if _, ok := dates[2]; ok {
		t.Error("id 2 não deveria ter data")
	}
}

func TestStartDatesError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := &Client{Endpoint: server.URL, HTTP: server.Client()}
	if _, err := client.StartDates(context.Background(), []int{1}); err == nil {
		t.Error("esperava erro de HTTP")
	}
}

func TestStartDatesEmpty(t *testing.T) {
	client := NewClient()
	dates, err := client.StartDates(context.Background(), nil)
	if err != nil || len(dates) != 0 {
		t.Errorf("dates=%v err=%v", dates, err)
	}
}
