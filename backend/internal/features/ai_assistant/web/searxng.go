package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	json "github.com/goccy/go-json"
)

// maxSnippetChars bounds what is taken from a search snippet.
//
// Snippets come from third-party pages and are attacker-controllable; they are hints for choosing
// what to read, not content worth spending the budget on.
const maxSnippetChars = 300

// searxngSearcher queries a self-hosted SearXNG instance.
//
// SearXNG serves JSON only when `search.formats` includes `json` in its settings; without that it
// answers the API with an HTML page or a 403, which surfaces here as a decoding error.
type searxngSearcher struct {
	baseURL string
	client  *http.Client
}

// NewSearXNG returns a searcher for a SearXNG base URL.
func NewSearXNG(baseURL string) Searcher {
	return &searxngSearcher{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		client:  httpClient(10 * time.Second),
	}
}

func (s *searxngSearcher) Name() string { return "searxng" }

func (s *searxngSearcher) Search(ctx context.Context, query string, limit int) ([]Result, error) {
	if limit <= 0 {
		limit = 5
	}

	endpoint, err := url.Parse(s.baseURL + "/search")
	if err != nil {
		return nil, fmt.Errorf("SEARXNG_URL inválido: %w", err)
	}
	params := endpoint.Query()
	params.Set("q", query)
	params.Set("format", "json")
	params.Set("safesearch", "1")
	endpoint.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SearXNG respondeu %d (confirma que 'search.formats' inclui 'json')", resp.StatusCode)
	}

	raw, err := readBounded(resp, 4<<20)
	if err != nil {
		return nil, err
	}

	var payload struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
			Engine  string `json:"engine"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("resposta do SearXNG não é JSON válido: %w", err)
	}

	results := make([]Result, 0, limit)
	for _, item := range payload.Results {
		link := strings.TrimSpace(item.URL)
		if link == "" {
			continue
		}
		// Only pages the reader could actually fetch are worth offering.
		if parsed, parseErr := url.Parse(link); parseErr != nil ||
			(parsed.Scheme != "http" && parsed.Scheme != "https") {
			continue
		}

		snippet, _ := Truncate(strings.TrimSpace(item.Content), maxSnippetChars)
		results = append(results, Result{
			Title:   strings.TrimSpace(item.Title),
			URL:     link,
			Snippet: snippet,
			Engine:  item.Engine,
		})
		if len(results) >= limit {
			break
		}
	}

	return results, nil
}
