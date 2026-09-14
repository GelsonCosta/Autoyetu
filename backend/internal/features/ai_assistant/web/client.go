// Package web gives the copilot two outbound capabilities: reading a page and searching for one.
//
// The reader is deliberately pluggable. Crawl4AI handles pages that only render with JavaScript,
// while the built-in reader (the repo's own scraper) needs no service at all — so a deployment with
// no extra containers still gets fetch_url, and a Crawl4AI that is down degrades instead of failing.
//
// Nothing here decides what is safe to fetch: callers validate the URL with pkg/netguard first.
package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// DefaultMaxChars bounds how much page text one read may return.
const DefaultMaxChars = 20000

// DefaultWebCallBudget is how many outbound calls one copilot request may spend on the web.
//
// The agentic loop already caps itself at a handful of turns; this keeps a model that has learned
// the tool from spending every turn on it.
const DefaultWebCallBudget = 6

// Page is a URL turned into LLM-ready text.
type Page struct {
	URL         string
	Status      int
	ContentType string
	Markdown    string
	Truncated   bool
	Chars       int
	TotalChars  int
	// Reader names the component that produced the text ("local" or "crawl4ai"), which is worth
	// surfacing: the two disagree on JavaScript-heavy pages.
	Reader string
}

// Result is one search hit.
type Result struct {
	Title   string
	URL     string
	Snippet string
	Engine  string
}

// Reader turns a URL into text.
type Reader interface {
	Name() string
	Read(ctx context.Context, target string, maxChars int) (*Page, error)
}

// Searcher discovers pages for a query.
//
// The interface exists so a hosted provider can be added later without touching the copilot; the
// shipped implementation speaks SearXNG's JSON API.
type Searcher interface {
	Name() string
	Search(ctx context.Context, query string, limit int) ([]Result, error)
}

// Client holds the configured reader and searcher. It carries no workspace state, so a single
// instance is shared by the whole service.
type Client struct {
	reader   Reader
	fallback Reader
	searcher Searcher
	maxChars int
	calls    int
}

// FromEnv builds the client from the deployment's configuration.
//
// No configuration is a valid state: the built-in reader keeps fetch_url working, and search simply
// is not offered.
func FromEnv() *Client {
	local := NewLocalReader()
	client := &Client{
		reader:   local,
		fallback: local,
		maxChars: envInt("AI_COPILOT_WEB_MAX_CHARS", DefaultMaxChars),
		calls:    envInt("AI_COPILOT_WEB_CALLS", DefaultWebCallBudget),
	}
	if client.maxChars <= 0 {
		client.maxChars = DefaultMaxChars
	}

	if url := strings.TrimSpace(os.Getenv("CRAWL4AI_URL")); url != "" {
		client.reader = NewCrawl4AIReader(url, strings.TrimSpace(os.Getenv("CRAWL4AI_API_TOKEN")))
	}
	if url := strings.TrimSpace(os.Getenv("SEARXNG_URL")); url != "" {
		client.searcher = NewSearXNG(url)
	}

	if !envFlagDefault("AI_COPILOT_WEB", true) {
		client.reader = nil
		client.fallback = nil
		client.searcher = nil
	}

	return client
}

// NewClient builds a client around explicit components.
//
// FromEnv is the production path; this exists so tests can supply a stub reader or searcher without
// reaching the network, and so a hosted provider can be wired in later.
func NewClient(reader Reader, searcher Searcher, maxChars int) *Client {
	if maxChars <= 0 {
		maxChars = DefaultMaxChars
	}
	// The provided reader is also the fallback: a caller that supplied its own reader does not want
	// the built-in one quietly fetching instead.
	return &Client{reader: reader, fallback: reader, searcher: searcher, maxChars: maxChars}
}

// CanFetch reports whether reading a page is possible.
func (c *Client) CanFetch() bool { return c != nil && c.reader != nil }

// CanSearch reports whether a search backend is configured.
func (c *Client) CanSearch() bool { return c != nil && c.searcher != nil }

// MaxChars is the per-read text cap.
func (c *Client) MaxChars() int {
	if c == nil || c.maxChars <= 0 {
		return DefaultMaxChars
	}
	return c.maxChars
}

// CallBudget is how many outbound web calls one copilot request may spend.
func (c *Client) CallBudget() int {
	if c == nil || c.calls <= 0 {
		return DefaultWebCallBudget
	}
	return c.calls
}

// Read fetches a page, falling back to the built-in reader when the configured one fails.
//
// The fallback is the point of the whole package: a specialist reader that is slow or down must
// degrade to reading the page anyway, not turn into a failed tool call.
func (c *Client) Read(ctx context.Context, target string) (*Page, error) {
	if !c.CanFetch() {
		return nil, errors.New("leitura de páginas desativada neste deployment")
	}

	page, err := c.reader.Read(ctx, target, c.MaxChars())
	if err == nil && page != nil && strings.TrimSpace(page.Markdown) != "" {
		return page, nil
	}

	if c.fallback == nil || c.reader == c.fallback {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("a página %s não devolveu conteúdo legível", target)
	}

	fallbackPage, fallbackErr := c.fallback.Read(ctx, target, c.MaxChars())
	if fallbackErr != nil {
		// Report the configured reader's failure: it is the one the operator chose, so its error is
		// the actionable one.
		if err != nil {
			return nil, fmt.Errorf("%s falhou (%v) e o leitor local também (%w)", c.reader.Name(), err, fallbackErr)
		}
		return nil, fallbackErr
	}
	return fallbackPage, nil
}

// Search runs a query against the configured provider.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Result, error) {
	if !c.CanSearch() {
		return nil, errors.New("pesquisa web não está configurada neste deployment")
	}
	return c.searcher.Search(ctx, query, limit)
}

// httpClient builds the shared HTTP client used by the readers and the searcher. None of them fetch
// user-chosen URLs directly (the searcher talks to SearXNG, the reader to Crawl4AI), so they need
// ordinary timeouts rather than the SSRF dialer.
func httpClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

func envInt(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func envFlagDefault(name string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return strings.EqualFold(value, "true") || value == "1"
}
