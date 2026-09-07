package web_scraper

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	json "github.com/goccy/go-json"
)

// FieldMapping defines a single CSS selector extraction rule
type FieldMapping struct {
	Name      string `json:"name"`
	Selector  string `json:"selector"`
	Attribute string `json:"attribute"` // "text", "html", "href", "src", or any custom attribute
}

// -----------------------------------------------------------------------------
// 1. Markdown Extractor (Optimized for LLMs / AI Agents)
// -----------------------------------------------------------------------------

// ExtractMarkdown converts HTML to clean, structured Markdown
func ExtractMarkdown(htmlContent string, baseURL string, removeNav bool) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return "", fmt.Errorf("falha ao parsear HTML para Markdown: %w", err)
	}

	// 1. Strip Non-Content & Clutter Tags
	doc.Find("script, style, noscript, svg, canvas, iframe, link, meta").Remove()
	if removeNav {
		doc.Find("nav, header, footer, .cookie-banner, .advertisement, #comments, .sidebar").Remove()
	}

	// Select primary content container if available, else body
	root := doc.Find("main, article, #content, .content, body").First()
	if root.Length() == 0 {
		root = doc.Selection
	}

	var sb strings.Builder
	renderNodeToMarkdown(root, &sb, baseURL, 0)

	// Clean up multi-newlines and trailing spaces
	result := sb.String()
	reWhitespaceLines := regexp.MustCompile(`(?m)^[ \t]+$`)
	result = reWhitespaceLines.ReplaceAllString(result, "")
	reMultiNewline := regexp.MustCompile(`\n{3,}`)
	result = reMultiNewline.ReplaceAllString(result, "\n\n")

	return strings.TrimSpace(result), nil
}

func renderNodeToMarkdown(s *goquery.Selection, sb *strings.Builder, baseURL string, depth int) {
	s.Contents().Each(func(_ int, child *goquery.Selection) {
		if goquery.NodeName(child) == "#text" {
			text := child.Text()
			// Normalize inner whitespace
			cleaned := regexp.MustCompile(`[ \t\r\f]+`).ReplaceAllString(text, " ")
			sb.WriteString(cleaned)
			return
		}

		tag := strings.ToLower(goquery.NodeName(child))
		switch tag {
		case "h1":
			sb.WriteString("\n\n# ")
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
			sb.WriteString("\n\n")
		case "h2":
			sb.WriteString("\n\n## ")
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
			sb.WriteString("\n\n")
		case "h3":
			sb.WriteString("\n\n### ")
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
			sb.WriteString("\n\n")
		case "h4":
			sb.WriteString("\n\n#### ")
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
			sb.WriteString("\n\n")
		case "h5":
			sb.WriteString("\n\n##### ")
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
			sb.WriteString("\n\n")
		case "h6":
			sb.WriteString("\n\n###### ")
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
			sb.WriteString("\n\n")
		case "p", "div", "section", "article":
			sb.WriteString("\n\n")
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
			sb.WriteString("\n")
		case "br":
			sb.WriteString("\n")
		case "hr":
			sb.WriteString("\n\n---\n\n")
		case "b", "strong":
			sb.WriteString("**")
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
			sb.WriteString("**")
		case "i", "em":
			sb.WriteString("*")
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
			sb.WriteString("*")
		case "a":
			href, exists := child.Attr("href")
			var linkText strings.Builder
			renderNodeToMarkdown(child, &linkText, baseURL, depth+1)
			cleanText := strings.TrimSpace(linkText.String())
			if exists && href != "" && cleanText != "" && !strings.HasPrefix(href, "javascript:") {
				fullURL := resolveAbsoluteURL(baseURL, href)
				sb.WriteString(fmt.Sprintf("[%s](%s)", cleanText, fullURL))
			} else {
				sb.WriteString(cleanText)
			}
		case "img":
			src, exists := child.Attr("src")
			if exists && src != "" {
				alt, _ := child.Attr("alt")
				if alt == "" {
					alt = "imagem"
				}
				fullURL := resolveAbsoluteURL(baseURL, src)
				sb.WriteString(fmt.Sprintf("![%s](%s)", alt, fullURL))
			}
		case "blockquote":
			sb.WriteString("\n\n> ")
			var bqText strings.Builder
			renderNodeToMarkdown(child, &bqText, baseURL, depth+1)
			lines := strings.Split(strings.TrimSpace(bqText.String()), "\n")
			sb.WriteString(strings.Join(lines, "\n> "))
			sb.WriteString("\n\n")
		case "pre", "code":
			codeText := child.Text()
			if strings.Contains(codeText, "\n") || tag == "pre" {
				sb.WriteString("\n\n```\n")
				sb.WriteString(strings.TrimSpace(codeText))
				sb.WriteString("\n```\n\n")
			} else {
				sb.WriteString("`" + strings.TrimSpace(codeText) + "`")
			}
		case "ul":
			sb.WriteString("\n")
			child.Children().Each(func(_ int, li *goquery.Selection) {
				sb.WriteString("\n* ")
				renderNodeToMarkdown(li, sb, baseURL, depth+1)
			})
			sb.WriteString("\n\n")
		case "ol":
			sb.WriteString("\n")
			child.Children().Each(func(idx int, li *goquery.Selection) {
				sb.WriteString(fmt.Sprintf("\n%d. ", idx+1))
				renderNodeToMarkdown(li, sb, baseURL, depth+1)
			})
			sb.WriteString("\n\n")
		case "table":
			tableMd := renderHTMLTableToMarkdown(child)
			if tableMd != "" {
				sb.WriteString("\n\n" + tableMd + "\n\n")
			}
		default:
			renderNodeToMarkdown(child, sb, baseURL, depth+1)
		}
	})
}

func renderHTMLTableToMarkdown(table *goquery.Selection) string {
	var rows [][]string
	table.Find("tr").Each(func(_ int, tr *goquery.Selection) {
		var row []string
		tr.Find("th, td").Each(func(_ int, cell *goquery.Selection) {
			cleanCell := strings.TrimSpace(regexp.MustCompile(`\s+`).ReplaceAllString(cell.Text(), " "))
			cleanCell = strings.ReplaceAll(cleanCell, "|", "\\|")
			row = append(row, cleanCell)
		})
		if len(row) > 0 {
			rows = append(rows, row)
		}
	})

	if len(rows) == 0 {
		return ""
	}

	maxCols := 0
	for _, r := range rows {
		if len(r) > maxCols {
			maxCols = len(r)
		}
	}

	var sb strings.Builder
	// Header
	header := rows[0]
	sb.WriteString("|")
	for c := 0; c < maxCols; c++ {
		val := ""
		if c < len(header) {
			val = header[c]
		}
		sb.WriteString(" " + val + " |")
	}
	sb.WriteString("\n|")
	for c := 0; c < maxCols; c++ {
		sb.WriteString(" --- |")
	}

	// Data rows
	for i := 1; i < len(rows); i++ {
		r := rows[i]
		sb.WriteString("\n|")
		for c := 0; c < maxCols; c++ {
			val := ""
			if c < len(r) {
				val = r[c]
			}
			sb.WriteString(" " + val + " |")
		}
	}

	return sb.String()
}

// -----------------------------------------------------------------------------
// 2. CSS Selector Extractor
// -----------------------------------------------------------------------------

// ExtractCSSSelectors extracts structured fields via CSS selectors
func ExtractCSSSelectors(doc *goquery.Document, baseURL string, fields []FieldMapping, isList bool, listSelector string) any {
	extractField := func(scope *goquery.Selection, f FieldMapping) any {
		sel := strings.TrimSpace(f.Selector)
		attr := strings.ToLower(strings.TrimSpace(f.Attribute))
		if attr == "" {
			attr = "text"
		}

		target := scope
		if sel != "" {
			target = scope.Find(sel)
		}
		if target.Length() == 0 {
			return nil
		}

		if attr == "text" {
			return strings.TrimSpace(target.Text())
		}
		if attr == "html" {
			h, _ := target.Html()
			return strings.TrimSpace(h)
		}
		if attr == "href" || attr == "src" {
			val, _ := target.Attr(attr)
			if val != "" {
				return resolveAbsoluteURL(baseURL, val)
			}
			return ""
		}

		val, _ := target.Attr(attr)
		return val
	}

	if isList {
		listSel := strings.TrimSpace(listSelector)
		if listSel == "" {
			listSel = "body"
		}

		var items []map[string]any
		doc.Find(listSel).Each(func(_ int, scope *goquery.Selection) {
			item := make(map[string]any)
			for _, f := range fields {
				val := extractField(scope, f)
				item[f.Name] = val
			}
			if len(item) > 0 {
				items = append(items, item)
			}
		})
		return items
	}

	// Single Item Mode
	item := make(map[string]any)
	for _, f := range fields {
		val := extractField(doc.Selection, f)
		item[f.Name] = val
	}
	return item
}

// -----------------------------------------------------------------------------
// 3. Table Extractor (HTML Table to JSON)
// -----------------------------------------------------------------------------

// ExtractTables parses HTML tables into structured JSON arrays
func ExtractTables(doc *goquery.Document, tableSelector string) any {
	sel := strings.TrimSpace(tableSelector)
	if sel == "" {
		sel = "table"
	}

	var allTables [][]map[string]any
	doc.Find(sel).Each(func(_ int, table *goquery.Selection) {
		var headers []string
		table.Find("thead th, tr th").Each(func(_ int, th *goquery.Selection) {
			headers = append(headers, strings.TrimSpace(th.Text()))
		})

		var rows []map[string]any
		table.Find("tbody tr, tr").Each(func(trIdx int, tr *goquery.Selection) {
			// Skip header row if it only has th
			if tr.Find("th").Length() > 0 && len(headers) == 0 {
				tr.Find("th").Each(func(_ int, th *goquery.Selection) {
					headers = append(headers, strings.TrimSpace(th.Text()))
				})
				return
			}

			cells := tr.Find("td")
			if cells.Length() == 0 {
				return
			}

			rowMap := make(map[string]any)
			cells.Each(func(colIdx int, td *goquery.Selection) {
				key := fmt.Sprintf("column_%d", colIdx+1)
				if colIdx < len(headers) && headers[colIdx] != "" {
					key = headers[colIdx]
				}
				rowMap[key] = strings.TrimSpace(td.Text())
			})

			if len(rowMap) > 0 {
				rows = append(rows, rowMap)
			}
		})

		if len(rows) > 0 {
			allTables = append(allTables, rows)
		}
	})

	if len(allTables) == 1 {
		return allTables[0]
	}
	if len(allTables) == 0 {
		return []map[string]any{}
	}
	return allTables
}

// -----------------------------------------------------------------------------
// 4. Metadata & SEO / OpenGraph / JSON-LD Extractor
// -----------------------------------------------------------------------------

// ExtractMetadata collects SEO tags, OpenGraph, Twitter Cards, and JSON-LD schema
func ExtractMetadata(doc *goquery.Document, baseURL string) map[string]any {
	meta := make(map[string]any)

	// Standard SEO
	title := strings.TrimSpace(doc.Find("title").Text())
	if title == "" {
		title, _ = doc.Find("meta[property='og:title']").Attr("content")
	}
	meta["title"] = title

	desc, _ := doc.Find("meta[name='description']").Attr("content")
	if desc == "" {
		desc, _ = doc.Find("meta[property='og:description']").Attr("content")
	}
	meta["description"] = strings.TrimSpace(desc)

	canonical, _ := doc.Find("link[rel='canonical']").Attr("href")
	if canonical != "" {
		meta["canonicalUrl"] = resolveAbsoluteURL(baseURL, canonical)
	}

	author, _ := doc.Find("meta[name='author']").Attr("content")
	meta["author"] = strings.TrimSpace(author)

	keywords, _ := doc.Find("meta[name='keywords']").Attr("content")
	meta["keywords"] = strings.TrimSpace(keywords)

	favicon, _ := doc.Find("link[rel*='icon']").Attr("href")
	if favicon != "" {
		meta["favicon"] = resolveAbsoluteURL(baseURL, favicon)
	}

	// OpenGraph
	og := make(map[string]any)
	doc.Find("meta[property^='og:']").Each(func(_ int, s *goquery.Selection) {
		prop, _ := s.Attr("property")
		content, _ := s.Attr("content")
		key := strings.TrimPrefix(prop, "og:")
		if key == "image" || key == "url" {
			content = resolveAbsoluteURL(baseURL, content)
		}
		og[key] = content
	})
	meta["openGraph"] = og

	// Twitter Cards
	twitter := make(map[string]any)
	doc.Find("meta[name^='twitter:']").Each(func(_ int, s *goquery.Selection) {
		name, _ := s.Attr("name")
		content, _ := s.Attr("content")
		key := strings.TrimPrefix(name, "twitter:")
		if key == "image" {
			content = resolveAbsoluteURL(baseURL, content)
		}
		twitter[key] = content
	})
	meta["twitter"] = twitter

	// JSON-LD Structured Data
	var jsonLDs []any
	doc.Find("script[type='application/ld+json']").Each(func(_ int, s *goquery.Selection) {
		raw := strings.TrimSpace(s.Text())
		if raw != "" {
			var parsed any
			if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
				jsonLDs = append(jsonLDs, parsed)
			}
		}
	})
	meta["jsonLd"] = jsonLDs

	return meta
}

// -----------------------------------------------------------------------------
// 5. Link Extractor
// -----------------------------------------------------------------------------

// ExtractLinks finds all links on the page with absolute URL resolution
func ExtractLinks(doc *goquery.Document, baseURL string, onlyInternal bool) []map[string]any {
	var links []map[string]any
	seen := make(map[string]bool)

	baseParsed, _ := url.Parse(baseURL)
	baseHost := ""
	if baseParsed != nil {
		baseHost = baseParsed.Host
	}

	doc.Find("a[href]").Each(func(_ int, a *goquery.Selection) {
		href, _ := a.Attr("href")
		href = strings.TrimSpace(href)
		if href == "" || strings.HasPrefix(href, "javascript:") || strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "tel:") || strings.HasPrefix(href, "#") {
			return
		}

		fullURL := resolveAbsoluteURL(baseURL, href)
		if seen[fullURL] {
			return
		}
		seen[fullURL] = true

		parsed, err := url.Parse(fullURL)
		isInternal := false
		if err == nil && parsed.Host != "" && baseHost != "" {
			isInternal = strings.EqualFold(parsed.Host, baseHost) || strings.HasSuffix(parsed.Host, "."+baseHost)
		}

		if onlyInternal && !isInternal {
			return
		}

		links = append(links, map[string]any{
			"url":        fullURL,
			"text":       strings.TrimSpace(a.Text()),
			"isInternal": isInternal,
		})
	})

	return links
}

// -----------------------------------------------------------------------------
// Helper: Resolve Absolute URL
// -----------------------------------------------------------------------------

func resolveAbsoluteURL(baseURLStr, relativeURLStr string) string {
	relativeURLStr = strings.TrimSpace(relativeURLStr)
	if strings.HasPrefix(relativeURLStr, "http://") || strings.HasPrefix(relativeURLStr, "https://") || strings.HasPrefix(relativeURLStr, "data:") {
		return relativeURLStr
	}

	base, err := url.Parse(baseURLStr)
	if err != nil {
		return relativeURLStr
	}

	rel, err := url.Parse(relativeURLStr)
	if err != nil {
		return relativeURLStr
	}

	return base.ResolveReference(rel).String()
}
