// Package parsers provides document parsing implementations
package parsers

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"gaas-platform/backend/internal/rag/ingestion"
)

// HTMLParser parses HTML documents
type HTMLParser struct {
	stripTags bool
}

// NewHTMLParser creates a new HTML parser
func NewHTMLParser() *HTMLParser {
	return &HTMLParser{
		stripTags: true,
	}
}

// Parse parses HTML content
func (p *HTMLParser) Parse(ctx context.Context, content []byte, filename string) (*ingestion.ParsedDocument, error) {
	html := string(content)
	
	// Extract title
	title := p.extractTitle(html, filename)
	
	// Extract text content
	text := p.extractText(html)
	
	// Clean text
	text = p.cleanText(text)
	
	doc := &ingestion.ParsedDocument{
		ID:      uuid.New().String(),
		Title:   title,
		Content: text,
		Metadata: map[string]string{
			"filename": filename,
			"type":     "html",
		},
	}
	
	return doc, nil
}

// Supports checks if this parser supports the file extension
func (p *HTMLParser) Supports(ext string) bool {
	return ext == ".html" || ext == ".htm"
}

// extractTitle extracts title from HTML
func (p *HTMLParser) extractTitle(html, filename string) string {
	// Try to extract from <title> tag
	titleRegex := regexp.MustCompile(`(?i)<title[^>]*>([^<]*)</title>`)
	matches := titleRegex.FindStringSubmatch(html)
	if len(matches) > 1 {
		title := strings.TrimSpace(matches[1])
		if title != "" {
			return title
		}
	}
	
	// Try to extract from first <h1> tag
	h1Regex := regexp.MustCompile(`(?i)<h1[^>]*>([^<]*)</h1>`)
	matches = h1Regex.FindStringSubmatch(html)
	if len(matches) > 1 {
		title := strings.TrimSpace(matches[1])
		if title != "" {
			return title
		}
	}
	
	// Fallback to filename
	return strings.TrimSuffix(filename, ".html")
}

// extractText extracts text content from HTML
func (p *HTMLParser) extractText(html string) string {
	// Remove script and style tags with their content
	text := removeTag(html, "script")
	text = removeTag(text, "style")
	text = removeTag(text, "nav")
	text = removeTag(text, "footer")
	text = removeTag(text, "header")
	
	// Replace common block elements with newlines
	blockElements := []string{"p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "li", "tr", "br"}
	for _, elem := range blockElements {
		// Replace opening tags with newline
		openRegex := regexp.MustCompile(fmt.Sprintf(`(?i)<%s[^>]*>`, elem))
		text = openRegex.ReplaceAllString(text, "\n")
		
		// Replace closing tags with newline
		closeRegex := regexp.MustCompile(fmt.Sprintf(`(?i)</%s>`, elem))
		text = closeRegex.ReplaceAllString(text, "\n")
	}
	
	// Remove all remaining HTML tags
	tagRegex := regexp.MustCompile(`<[^>]+>`)
	text = tagRegex.ReplaceAllString(text, " ")
	
	// Decode HTML entities
	text = decodeHTMLEntities(text)
	
	return text
}

// removeTag removes a specific HTML tag and its content
func removeTag(html, tag string) string {
	// Match both <tag>...</tag> and <tag />
	pattern := fmt.Sprintf(`(?i)<%s\b[^>]*>.*?</%s>|<%s\b[^>]*/?>`, tag, tag, tag)
	regex := regexp.MustCompile(pattern)
	return regex.ReplaceAllString(html, " ")
}

// decodeHTMLEntities decodes common HTML entities
func decodeHTMLEntities(text string) string {
	entities := map[string]string{
		"&amp;":  "&",
		"&lt;":   "<",
		"&gt;":   ">",
		"&quot;": "\"",
		"&#39;":  "'",
		"&nbsp;": " ",
		"&ndash;": "–",
		"&mdash;": "—",
		"&hellip;": "…",
	}
	
	for entity, char := range entities {
		text = strings.ReplaceAll(text, entity, char)
	}
	
	return text
}

// cleanText cleans extracted text
func (p *HTMLParser) cleanText(text string) string {
	// Remove excessive whitespace
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	
	// Remove multiple consecutive newlines
	for strings.Contains(text, "\n\n\n") {
		text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	}
	
	// Remove multiple spaces
	for strings.Contains(text, "  ") {
		text = strings.ReplaceAll(text, "  ", " ")
	}
	
	return strings.TrimSpace(text)
}
