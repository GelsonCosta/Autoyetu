package web

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/integrations/web_scraper"
)

// localReader reads a page with the extractor the repo already ships, with no external service.
//
// It reuses the scraper's retry, charset, decompression and size-limit machinery, and turns the
// HTML into markdown with ExtractMarkdown — the same path the WEB_SCRAPER workflow node uses.
type localReader struct{}

// NewLocalReader returns the built-in reader.
func NewLocalReader() Reader { return localReader{} }

func (localReader) Name() string { return "local" }

func (localReader) Read(ctx context.Context, target string, maxChars int) (*Page, error) {
	// BlockPrivateNetworks is what makes this safe for a model-chosen URL: the guard is on the
	// dial, so it also covers every redirect hop.
	scraped, err := web_scraper.FetchPage(ctx, web_scraper.ScraperOptions{
		URL:                  target,
		TimeoutSec:           20,
		MaxRetries:           1,
		FollowRedirects:      true,
		MaxRedirects:         5,
		MaxPayloadMB:         5,
		BlockPrivateNetworks: true,
	})
	if err != nil {
		return nil, err
	}

	markdown, err := web_scraper.ExtractMarkdown(scraped.HTML, scraped.FinalURL, true)
	if err != nil {
		return nil, err
	}

	// An empty extraction is a failure, not a page with no words. It is almost always a page that
	// builds itself with JavaScript, which this reader cannot run — saying so turns a puzzling empty
	// result into the one diagnosis that tells the operator whether a browser-backed reader is
	// needed for this site.
	text, truncated := Truncate(strings.TrimSpace(markdown), maxChars)
	if text == "" {
		return nil, fmt.Errorf(
			"%s não devolveu texto legível (a página pode só renderizar com JavaScript)", target)
	}

	finalURL := scraped.FinalURL
	if finalURL == "" {
		finalURL = target
	}

	return &Page{
		URL:         finalURL,
		Status:      scraped.StatusCode,
		ContentType: scraped.ContentType,
		Markdown:    text,
		Truncated:   truncated,
		Chars:       len(text),
		TotalChars:  len(markdown),
		Reader:      "local",
	}, nil
}
