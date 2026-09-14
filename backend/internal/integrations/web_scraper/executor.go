package web_scraper

import (
	"context"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// ExecuteWebScraper is the main executor function for WEB_SCRAPER
func ExecuteWebScraper(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	rawURL := parseParamString(params.Data, "url", params.Context, "")
	if rawURL == "" {
		rawURL = parseParamString(params.Data, "link", params.Context, "")
	}
	if rawURL == "" {
		if u, ok := params.Context["url"].(string); ok && u != "" {
			rawURL = u
		}
	}
	if rawURL == "" {
		return nil, fmt.Errorf("a URL da página a ser raspada não foi informada")
	}

	mode := getString(params.Data, "mode", "markdown")
	if mode == "" {
		mode = "markdown"
	}

	varName := getString(params.Data, "variableName", "scrapedData")
	if varName == "" {
		varName = "scrapedData"
	}

	// Advanced HTTP Options
	uaProfile := getString(params.Data, "userAgentProfile", "chrome_desktop")
	customUA := parseParamString(params.Data, "customUserAgent", params.Context, "")
	proxyURL := parseParamString(params.Data, "proxyUrl", params.Context, "")
	cookies := parseParamString(params.Data, "cookies", params.Context, "")
	timeoutSec := int(parseParamFloat(params.Data, "timeout", params.Context, 30))
	maxRetries := int(parseParamFloat(params.Data, "maxRetries", params.Context, 2))

	// Parse Custom Headers
	customHeaders := make(map[string]string)
	rawHeaders := parseParamString(params.Data, "headers", params.Context, "")
	if rawHeaders != "" {
		// Try JSON parsing
		var jsonHeaders map[string]string
		if err := json.Unmarshal([]byte(rawHeaders), &jsonHeaders); err == nil {
			customHeaders = jsonHeaders
		} else {
			// Line-by-line parsing (Key: Value)
			lines := strings.Split(rawHeaders, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if idx := strings.Index(line, ":"); idx > 0 {
					k := strings.TrimSpace(line[:idx])
					v := strings.TrimSpace(line[idx+1:])
					if k != "" {
						customHeaders[k] = v
					}
				}
			}
		}
	}

	// 1. Fetch Web Page
	fetchOpts := ScraperOptions{
		URL:              rawURL,
		UserAgentProfile: uaProfile,
		CustomUserAgent:  customUA,
		ProxyURL:         proxyURL,
		Headers:          customHeaders,
		Cookies:          cookies,
		TimeoutSec:       timeoutSec,
		MaxRetries:       maxRetries,
		FollowRedirects:  true,
		MaxRedirects:     10,
		MaxPayloadMB:     20,
		// Set by callers whose URL is not under the user's control — the AI Agent tool path, where
		// the model picks the address. Nodes on a canvas leave it false.
		BlockPrivateNetworks: getBool(params.Data, "blockPrivateNetworks", false),
	}

	fetchRes, err := FetchPage(ctx, fetchOpts)
	if err != nil {
		return nil, fmt.Errorf("falha ao raspar a página '%s': %w", rawURL, err)
	}

	// 2. Execute Extraction based on Mode
	var extractedData any
	var extractErr error

	switch mode {
	case "markdown":
		removeNav := true
		if b, ok := params.Data["removeNav"].(bool); ok {
			removeNav = b
		}
		extractedData, extractErr = ExtractMarkdown(fetchRes.HTML, fetchRes.FinalURL, removeNav)

	case "css_selectors":
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(fetchRes.HTML))
		if err != nil {
			return nil, fmt.Errorf("falha ao processar HTML: %w", err)
		}

		isList := false
		if b, ok := params.Data["isList"].(bool); ok {
			isList = b
		}
		listSelector := parseParamString(params.Data, "listSelector", params.Context, "")

		// Parse Fields
		var fields []FieldMapping
		rawFields := params.Data["fields"]
		if fieldStr, ok := rawFields.(string); ok && fieldStr != "" {
			_ = json.Unmarshal([]byte(fieldStr), &fields)
		} else if fieldList, ok := rawFields.([]any); ok {
			jb, _ := json.Marshal(fieldList)
			_ = json.Unmarshal(jb, &fields)
		}

		if len(fields) == 0 {
			// Fallback: extract title and main body
			fields = []FieldMapping{
				{Name: "title", Selector: "h1, title", Attribute: "text"},
				{Name: "content", Selector: "article, main, body", Attribute: "text"},
			}
		}

		extractedData = ExtractCSSSelectors(doc, fetchRes.FinalURL, fields, isList, listSelector)

	case "table":
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(fetchRes.HTML))
		if err != nil {
			return nil, fmt.Errorf("falha ao processar HTML: %w", err)
		}
		tableSelector := parseParamString(params.Data, "tableSelector", params.Context, "")
		extractedData = ExtractTables(doc, tableSelector)

	case "metadata":
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(fetchRes.HTML))
		if err != nil {
			return nil, fmt.Errorf("falha ao processar HTML: %w", err)
		}
		extractedData = ExtractMetadata(doc, fetchRes.FinalURL)

	case "links":
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(fetchRes.HTML))
		if err != nil {
			return nil, fmt.Errorf("falha ao processar HTML: %w", err)
		}
		onlyInternal := false
		if b, ok := params.Data["onlyInternal"].(bool); ok {
			onlyInternal = b
		}
		extractedData = ExtractLinks(doc, fetchRes.FinalURL, onlyInternal)

	case "text":
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(fetchRes.HTML))
		if err != nil {
			return nil, fmt.Errorf("falha ao processar HTML: %w", err)
		}
		doc.Find("script, style, noscript, svg, iframe").Remove()
		cleanedText := strings.TrimSpace(doc.Text())
		lines := strings.Split(cleanedText, "\n")
		var cleanLines []string
		for _, l := range lines {
			t := strings.TrimSpace(l)
			if t != "" {
				cleanLines = append(cleanLines, t)
			}
		}
		extractedData = strings.Join(cleanLines, "\n")

	case "raw_html":
		extractedData = fetchRes.HTML

	default:
		extractedData, extractErr = ExtractMarkdown(fetchRes.HTML, fetchRes.FinalURL, true)
	}

	if extractErr != nil {
		return nil, fmt.Errorf("erro durante a extração dos dados (%s): %w", mode, extractErr)
	}

	resultMap := map[string]any{
		"success":     fetchRes.StatusCode >= 200 && fetchRes.StatusCode < 400,
		"statusCode":  fetchRes.StatusCode,
		"url":         fetchRes.FinalURL,
		"mode":        mode,
		"contentType": fetchRes.ContentType,
		"durationMs":  fetchRes.DurationMs,
		"sizeBytes":   fetchRes.SizeInBytes,
		"data":        extractedData,
		"content":     extractedData, // Direct access property for LLMs
	}

	return orchestrator.WorkflowContext{
		varName: resultMap,
	}, nil
}

// -----------------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------------

func parseParamString(data map[string]any, key string, ctx orchestrator.WorkflowContext, defaultVal string) string {
	val, ok := data[key]
	if !ok || val == nil {
		return defaultVal
	}
	s, ok := val.(string)
	if !ok {
		s = fmt.Sprintf("%v", val)
	}
	if ctx != nil && strings.Contains(s, "{{") {
		rendered, err := template.Render(s, ctx)
		if err == nil {
			return strings.TrimSpace(rendered)
		}
	}
	return strings.TrimSpace(s)
}

func parseParamFloat(data map[string]any, key string, ctx orchestrator.WorkflowContext, defaultVal float64) float64 {
	val, ok := data[key]
	if !ok || val == nil {
		return defaultVal
	}
	switch v := val.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		if ctx != nil && strings.Contains(v, "{{") {
			rendered, err := template.Render(v, ctx)
			if err == nil {
				var f float64
				if _, scanErr := fmt.Sscanf(rendered, "%f", &f); scanErr == nil {
					return f
				}
			}
		}
		var f float64
		if _, err := fmt.Sscanf(v, "%f", &f); err == nil {
			return f
		}
	}
	return defaultVal
}

func getString(data map[string]any, key, fallback string) string {
	if val, ok := data[key].(string); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

func getBool(data map[string]any, key string, fallback bool) bool {
	switch val := data[key].(type) {
	case bool:
		return val
	case string:
		return strings.EqualFold(strings.TrimSpace(val), "true") || val == "1"
	default:
		return fallback
	}
}
