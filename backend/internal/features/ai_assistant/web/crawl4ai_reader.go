package web

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	json "github.com/goccy/go-json"
)

// crawl4aiReader reads a page with Crawl4AI, which drives a real browser and therefore also handles
// pages that build themselves with JavaScript.
//
// It is the only component here that renders third-party code, so it is expected to run isolated —
// see the docker-compose service. A failure of any kind is not fatal: Client.Read falls back to the
// built-in reader.
type crawl4aiReader struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewCrawl4AIReader returns a reader for a Crawl4AI deployment. From version 0.9 the server refuses
// unauthenticated calls, so the token is required in practice.
func NewCrawl4AIReader(baseURL, token string) Reader {
	return &crawl4aiReader{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		token:   strings.TrimSpace(token),
		client:  httpClient(25 * time.Second),
	}
}

func (r *crawl4aiReader) Name() string { return "crawl4ai" }

func (r *crawl4aiReader) Read(ctx context.Context, target string, maxChars int) (*Page, error) {
	body, err := json.Marshal(map[string]any{
		"url": target,
		// "fit" applies the pruning filter, which drops navigation and boilerplate.
		"f": "fit",
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.baseURL+"/md", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Crawl4AI respondeu %d", resp.StatusCode)
	}

	raw, err := readBounded(resp, 8<<20)
	if err != nil {
		return nil, err
	}

	markdown := extractCrawl4AIMarkdown(raw)
	if strings.TrimSpace(markdown) == "" {
		return nil, fmt.Errorf("Crawl4AI não devolveu markdown para %s", target)
	}

	text, truncated := Truncate(strings.TrimSpace(markdown), maxChars)
	return &Page{
		URL:        target,
		Status:     resp.StatusCode,
		Markdown:   text,
		Truncated:  truncated,
		Chars:      len(text),
		TotalChars: len(markdown),
		Reader:     "crawl4ai",
	}, nil
}

// extractCrawl4AIMarkdown reads the markdown out of a /md response.
//
// The endpoint has changed shape across releases (a bare string, {"markdown": ...}, or a result
// envelope), so all of them are accepted rather than pinning the client to one version.
func extractCrawl4AIMarkdown(raw []byte) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return ""
	}

	if trimmed[0] == '"' {
		var direct string
		if err := json.Unmarshal(trimmed, &direct); err == nil {
			return direct
		}
	}

	var envelope struct {
		Markdown string `json:"markdown"`
		Result   struct {
			Markdown string `json:"markdown"`
		} `json:"result"`
		Results []struct {
			Markdown string `json:"markdown"`
		} `json:"results"`
	}
	if err := json.Unmarshal(trimmed, &envelope); err != nil {
		return ""
	}

	switch {
	case envelope.Markdown != "":
		return envelope.Markdown
	case envelope.Result.Markdown != "":
		return envelope.Result.Markdown
	case len(envelope.Results) > 0:
		return envelope.Results[0].Markdown
	default:
		return ""
	}
}

// readBounded reads a response body with a hard ceiling, so a misbehaving reader cannot exhaust
// memory before the truncation step ever runs.
func readBounded(resp *http.Response, maxBytes int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(resp.Body, maxBytes))
}
