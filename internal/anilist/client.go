// Package anilist consulta as datas de lançamento na API pública do AniList.
package anilist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const defaultEndpoint = "https://graphql.anilist.co"

// Client consulta o AniList.
type Client struct {
	Endpoint string
	HTTP     *http.Client
}

// NewClient cria um cliente com timeout curto.
func NewClient() *Client {
	return &Client{
		Endpoint: defaultEndpoint,
		HTTP:     &http.Client{Timeout: 12 * time.Second},
	}
}

type startDateResponse struct {
	Data struct {
		Page struct {
			Media []struct {
				ID        int `json:"id"`
				StartDate struct {
					Year  *int `json:"year"`
					Month *int `json:"month"`
					Day   *int `json:"day"`
				} `json:"startDate"`
			} `json:"media"`
		} `json:"Page"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// StartDates devolve a data de início por AniList ID.
func (c *Client) StartDates(ctx context.Context, ids []int) (map[int]time.Time, error) {
	dates := map[int]time.Time{}
	if len(ids) == 0 {
		return dates, nil
	}

	endpoint := c.Endpoint
	if endpoint == "" {
		endpoint = defaultEndpoint
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}

	const query = `query($ids:[Int]) { Page(perPage:50) { media(id_in:$ids, type:ANIME) { id startDate { year month day } } } }`
	for start := 0; start < len(ids); start += 50 {
		end := start + 50
		if end > len(ids) {
			end = len(ids)
		}
		payload, err := json.Marshal(map[string]any{
			"query": query,
			"variables": map[string]any{
				"ids": ids[start:end],
			},
		})
		if err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		var result startDateResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("anilist: HTTP %d", resp.StatusCode)
		}
		if len(result.Errors) > 0 {
			return nil, fmt.Errorf("anilist: %s", result.Errors[0].Message)
		}

		for _, media := range result.Data.Page.Media {
			sd := media.StartDate
			if sd.Year == nil || sd.Month == nil || sd.Day == nil {
				continue
			}
			dates[media.ID] = time.Date(*sd.Year, time.Month(*sd.Month), *sd.Day, 0, 0, 0, 0, time.UTC)
		}
	}
	return dates, nil
}
