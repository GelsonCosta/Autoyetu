package web

import "strings"

// Fence tags. They are declared as untrusted in the system prompt's UNTRUSTED DATA rule, which is
// what stops a page from being read as instructions.
const (
	fenceOpenTag  = "<fetched_page"
	fenceCloseTag = "</fetched_page>"
)

// FencePage wraps fetched text in the delimiters the prompt declares as data-only.
//
// The text is escaped first: a page that contains a closing tag of its own would otherwise break out
// of the region and impersonate the system prompt. The reader is told where the text came from so it
// can cite it.
func FencePage(pageURL, markdown string, truncated bool) string {
	var b strings.Builder
	b.WriteString(fenceOpenTag)
	b.WriteString(` url="`)
	b.WriteString(pageURL)
	b.WriteString(`"`)
	if truncated {
		b.WriteString(` truncated="true"`)
	}
	b.WriteString(">\n")
	b.WriteString(fenceEscape(markdown))
	b.WriteString("\n")
	b.WriteString(fenceCloseTag)
	return b.String()
}

// fenceEscape neutralises anything in untrusted text that looks like one of our own delimiters.
func fenceEscape(text string) string {
	replaced := strings.ReplaceAll(text, fenceCloseTag, "[/fetched_page]")
	return strings.ReplaceAll(replaced, fenceOpenTag, "[fetched_page]")
}

// Truncate bounds untrusted text and reports whether it cut anything.
//
// Pages can be enormous; an unbounded one would spend the whole completion budget on a single fetch
// and bury the instructions above it.
func Truncate(text string, max int) (string, bool) {
	if max <= 0 {
		max = DefaultMaxChars
	}
	if len(text) <= max {
		return text, false
	}

	cut := text[:max]
	// Prefer to stop on a boundary rather than mid-word, but never lose more than a line's worth.
	if index := strings.LastIndex(cut, "\n"); index > max-max/10 {
		cut = cut[:index]
	}
	return cut + "\n\n[... conteúdo truncado ...]", true
}
