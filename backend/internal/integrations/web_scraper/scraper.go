package web_scraper

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/pkg/netguard"
	"golang.org/x/net/html/charset"
)

// User-Agent Profiles
const (
	UAChromeDesktop = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	UASafariMac     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_4_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4.1 Safari/605.1.15"
	UAFirefox       = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:125.0) Gecko/20100101 Firefox/125.0"
	UAGooglebot     = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
)

// ScraperOptions defines all parameters for fetching a page
type ScraperOptions struct {
	URL                string
	UserAgentProfile   string // "chrome_desktop", "safari_mac", "firefox", "googlebot", "custom"
	CustomUserAgent    string
	ProxyURL           string
	Headers            map[string]string
	Cookies            string
	TimeoutSec         int
	MaxRetries         int
	FollowRedirects    bool
	MaxRedirects       int
	InsecureSkipVerify bool
	MaxPayloadMB       int
	// BlockPrivateNetworks refuses loopback, private, link-local and cloud-metadata addresses at
	// connect time and on every redirect hop. Workflow nodes leave it false (an operator may
	// legitimately scrape their own network); anything fetching a URL chosen by a user or a model
	// sets it true.
	BlockPrivateNetworks bool
}

// FetchResult contains the scraped raw output and response metadata
type FetchResult struct {
	HTML         string
	StatusCode   int
	FinalURL     string
	ContentType  string
	DurationMs   int64
	Headers      map[string]string
	SizeInBytes  int
}

// FetchPage executes a resilient, anti-blocking HTTP request with retries and charset decoding
func FetchPage(ctx context.Context, opts ScraperOptions) (*FetchResult, error) {
	rawURL := strings.TrimSpace(opts.URL)
	if rawURL == "" {
		return nil, fmt.Errorf("a URL para scraping é obrigatória")
	}
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	timeoutSec := opts.TimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 30
	}

	maxRetries := opts.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	} else if maxRetries > 4 {
		maxRetries = 4
	}

	maxPayloadBytes := int64(opts.MaxPayloadMB) * 1024 * 1024
	if maxPayloadBytes <= 0 {
		maxPayloadBytes = 20 * 1024 * 1024 // 20 MB default
	}

	// 1. Resolve User-Agent and Headers
	selectedUA := UAChromeDesktop
	switch opts.UserAgentProfile {
	case "safari_mac":
		selectedUA = UASafariMac
	case "firefox":
		selectedUA = UAFirefox
	case "googlebot":
		selectedUA = UAGooglebot
	case "custom":
		if strings.TrimSpace(opts.CustomUserAgent) != "" {
			selectedUA = strings.TrimSpace(opts.CustomUserAgent)
		}
	}

	// 2. Build HTTP Transport (with Proxy & TLS)
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	if opts.BlockPrivateNetworks {
		dialer = netguard.SecureDialer(false)
	}
	transport := &http.Transport{
		DialContext: dialer.DialContext,
		MaxIdleConns:          50,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: opts.InsecureSkipVerify,
		},
	}

	if strings.TrimSpace(opts.ProxyURL) != "" {
		proxyParsed, err := url.Parse(strings.TrimSpace(opts.ProxyURL))
		if err != nil {
			return nil, fmt.Errorf("formato de proxy inválido '%s': %w", opts.ProxyURL, err)
		}
		transport.Proxy = http.ProxyURL(proxyParsed)
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   time.Duration(timeoutSec) * time.Second,
	}

	maxRedirects := opts.MaxRedirects
	if maxRedirects <= 0 {
		maxRedirects = 10
	}

	if !opts.FollowRedirects && opts.MaxRedirects == -1 {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	} else {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("limite de %d redirecionamentos atingido", maxRedirects)
			}
			if opts.BlockPrivateNetworks {
				if err := netguard.CheckRedirectTarget(req); err != nil {
					return err
				}
			}
			return nil
		}
	}

	// 3. Retry loop with exponential backoff for transient 429/503 errors
	var lastErr error
	var resp *http.Response
	var finalURL string
	startTime := time.Now()

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			backoffMs := (1 << attempt) * 500 + rand.Intn(300)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(backoffMs) * time.Millisecond):
			}
		}

		req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
		if err != nil {
			return nil, fmt.Errorf("falha ao criar requisição HTTP para '%s': %w", rawURL, err)
		}

		// Set Realistic Browser Headers
		req.Header.Set("User-Agent", selectedUA)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
		req.Header.Set("Accept-Language", "pt-PT,pt;q=0.9,en-US;q=0.8,en;q=0.7")
		req.Header.Set("Accept-Encoding", "gzip, deflate, br")
		req.Header.Set("Cache-Control", "no-cache")
		req.Header.Set("Pragma", "no-cache")
		req.Header.Set("Sec-Ch-Ua", `"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`)
		req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
		req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
		req.Header.Set("Sec-Fetch-Dest", "document")
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-Site", "none")
		req.Header.Set("Sec-Fetch-User", "?1")
		req.Header.Set("Upgrade-Insecure-Requests", "1")

		// Apply Custom Headers
		for k, v := range opts.Headers {
			if strings.TrimSpace(k) != "" && strings.TrimSpace(v) != "" {
				req.Header.Set(strings.TrimSpace(k), strings.TrimSpace(v))
			}
		}

		// Apply Custom Cookies
		if strings.TrimSpace(opts.Cookies) != "" {
			req.Header.Set("Cookie", strings.TrimSpace(opts.Cookies))
		}

		resp, err = client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		finalURL = resp.Request.URL.String()

		// Retry on 429 Too Many Requests or 503 Service Unavailable
		if resp.StatusCode == 429 || resp.StatusCode == 503 || resp.StatusCode == 502 {
			resp.Body.Close()
			lastErr = fmt.Errorf("servidor retornou HTTP %d (%s)", resp.StatusCode, resp.Status)
			continue
		}

		break
	}

	if resp == nil {
		return nil, fmt.Errorf("falha ao obter resposta de '%s' após %d tentativas: %w", rawURL, maxRetries+1, lastErr)
	}
	defer resp.Body.Close()

	durationMs := time.Since(startTime).Milliseconds()

	// 4. Limit payload reader to protect against OOM / zip bombs
	limitedReader := io.LimitReader(resp.Body, maxPayloadBytes)
	rawBytes, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler o corpo da resposta de '%s': %w", rawURL, err)
	}

	// 5. Automatic Transparent Decompression (GZIP / Deflate / Zlib)
	contentEncoding := resp.Header.Get("Content-Encoding")
	decompressedBytes := decompressResponseBody(rawBytes, contentEncoding)

	// 6. Automatic Charset Detection and UTF-8 Decoding
	contentType := resp.Header.Get("Content-Type")
	utf8Reader, err := charset.NewReader(bytes.NewReader(decompressedBytes), contentType)
	var finalHTML string
	if err == nil {
		decodedBytes, err := io.ReadAll(utf8Reader)
		if err == nil {
			finalHTML = string(decodedBytes)
		} else {
			finalHTML = string(decompressedBytes)
		}
	} else {
		finalHTML = string(decompressedBytes)
	}

	// Extract response headers
	respHeaders := make(map[string]string)
	for k, v := range resp.Header {
		if len(v) > 0 {
			respHeaders[k] = strings.Join(v, ", ")
		}
	}

	return &FetchResult{
		HTML:        finalHTML,
		StatusCode:  resp.StatusCode,
		FinalURL:    finalURL,
		ContentType: contentType,
		DurationMs:  durationMs,
		Headers:     respHeaders,
		SizeInBytes: len(finalHTML),
	}, nil
}

func decompressResponseBody(rawBytes []byte, contentEncoding string) []byte {
	if len(rawBytes) == 0 {
		return rawBytes
	}

	encoding := strings.ToLower(strings.TrimSpace(contentEncoding))

	// 1. Check GZIP (either via Content-Encoding or Magic Bytes 0x1F 0x8B)
	if encoding == "gzip" || (len(rawBytes) >= 2 && rawBytes[0] == 0x1f && rawBytes[1] == 0x8b) {
		gzReader, err := gzip.NewReader(bytes.NewReader(rawBytes))
		if err == nil {
			defer gzReader.Close()
			decompressed, err := io.ReadAll(gzReader)
			if err == nil && len(decompressed) > 0 {
				return decompressed
			}
		}
	}

	// 2. Check Deflate / Zlib (either via Content-Encoding or Zlib Magic Bytes)
	if encoding == "deflate" || (len(rawBytes) >= 2 && rawBytes[0] == 0x78 && (rawBytes[1] == 0x01 || rawBytes[1] == 0x9c || rawBytes[1] == 0xda)) {
		zReader, err := zlib.NewReader(bytes.NewReader(rawBytes))
		if err == nil {
			defer zReader.Close()
			decompressed, err := io.ReadAll(zReader)
			if err == nil && len(decompressed) > 0 {
				return decompressed
			}
		}

		fReader := flate.NewReader(bytes.NewReader(rawBytes))
		defer fReader.Close()
		decompressed, err := io.ReadAll(fReader)
		if err == nil && len(decompressed) > 0 {
			return decompressed
		}
	}

	return rawBytes
}
