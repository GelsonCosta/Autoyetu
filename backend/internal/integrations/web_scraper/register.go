package web_scraper

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// Register registers the Web Scraper node into the central NodeRegistry
func Register(r *node_definition.NodeRegistry, icon string) {
	descriptor := GetWebScraperDescriptor(icon)
	r.Register(descriptor, ExecuteWebScraper)
}
