// Package ingestion provides document parsing and chunking
package ingestion

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// DocumentParser defines the interface for document parsing
type DocumentParser interface {
	Parse(ctx context.Context, content []byte, filename string) (*ParsedDocument, error)
	Supports(ext string) bool
}

// ParsedDocument represents a parsed document
type ParsedDocument struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata"`
	Chunks   []*Chunk          `json:"chunks"`
}

// Chunk represents a text chunk
type Chunk struct {
	ID       string `json:"id"`
	Content  string `json:"content"`
	Position int    `json:"position"`
	Metadata map[string]string `json:"metadata"`
}

// ParserRegistry manages document parsers
type ParserRegistry struct {
	parsers map[string]DocumentParser
}

// NewParserRegistry creates a new parser registry with default parsers
func NewParserRegistry() *ParserRegistry {
	registry := &ParserRegistry{
		parsers: make(map[string]DocumentParser),
	}

	// Register default parsers
	registry.Register(".txt", &TextParser{})
	registry.Register(".md", &MarkdownParser{})
	registry.Register(".markdown", &MarkdownParser{})
	registry.Register(".json", &JSONParser{})
	registry.Register(".csv", &CSVParser{})
	registry.Register(".html", &HTMLParser{})
	registry.Register(".htm", &HTMLParser{})
	registry.Register(".xml", &XMLParser{})
	registry.Register(".yaml", &YAMLParser{})
	registry.Register(".yml", &YAMLParser{})

	return registry
}

// NewParserRegistryWithAdvancedParsers creates a registry with all parsers including PDF and Word
// Note: This requires the parsers package to be imported
func NewParserRegistryWithAdvancedParsers(pdfParser, wordParser DocumentParser) *ParserRegistry {
	registry := NewParserRegistry()

	// Register advanced parsers if provided
	if pdfParser != nil {
		registry.Register(".pdf", pdfParser)
	}
	if wordParser != nil {
		registry.Register(".docx", wordParser)
	}

	return registry
}

// Register registers a parser for file extensions
func (r *ParserRegistry) Register(ext string, parser DocumentParser) {
	r.parsers[strings.ToLower(ext)] = parser
}

// GetParser returns a parser for the given file extension
func (r *ParserRegistry) GetParser(filename string) (DocumentParser, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	parser, ok := r.parsers[ext]
	if !ok {
		return nil, fmt.Errorf("no parser registered for extension: %s", ext)
	}
	return parser, nil
}

// TextParser parses plain text files
type TextParser struct{}

// Parse parses plain text content
func (p *TextParser) Parse(ctx context.Context, content []byte, filename string) (*ParsedDocument, error) {
	text := string(content)
	if !utf8.ValidString(text) {
		// Try to detect and convert encoding
		text = string(bytes.ToValidUTF8(content, []byte("")))
	}

	doc := &ParsedDocument{
		ID:      uuid.New().String(),
		Title:   filepath.Base(filename),
		Content: text,
		Metadata: map[string]string{
			"filename": filename,
			"type":     "text",
		},
	}

	return doc, nil
}

// Supports checks if this parser supports the file extension
func (p *TextParser) Supports(ext string) bool {
	return ext == ".txt"
}

// MarkdownParser parses Markdown files
type MarkdownParser struct{}

// Parse parses Markdown content
func (p *MarkdownParser) Parse(ctx context.Context, content []byte, filename string) (*ParsedDocument, error) {
	text := string(content)
	if !utf8.ValidString(text) {
		text = string(bytes.ToValidUTF8(content, []byte("")))
	}

	// Extract title from first heading
	title := filepath.Base(filename)
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			title = strings.TrimPrefix(line, "# ")
			break
		}
	}

	doc := &ParsedDocument{
		ID:      uuid.New().String(),
		Title:   title,
		Content: text,
		Metadata: map[string]string{
			"filename": filename,
			"type":     "markdown",
		},
	}

	return doc, nil
}

// Supports checks if this parser supports the file extension
func (p *MarkdownParser) Supports(ext string) bool {
	return ext == ".md" || ext == ".markdown"
}

// JSONParser parses JSON files
type JSONParser struct{}

// Parse parses JSON content
func (p *JSONParser) Parse(ctx context.Context, content []byte, filename string) (*ParsedDocument, error) {
	text := string(content)
	if !utf8.ValidString(text) {
		text = string(bytes.ToValidUTF8(content, []byte("")))
	}

	doc := &ParsedDocument{
		ID:      uuid.New().String(),
		Title:   filepath.Base(filename),
		Content: text,
		Metadata: map[string]string{
			"filename": filename,
			"type":     "json",
		},
	}

	return doc, nil
}

// Supports checks if this parser supports the file extension
func (p *JSONParser) Supports(ext string) bool {
	return ext == ".json"
}

// CSVParser parses CSV files
type CSVParser struct{}

// Parse parses CSV content
func (p *CSVParser) Parse(ctx context.Context, content []byte, filename string) (*ParsedDocument, error) {
	text := string(content)
	if !utf8.ValidString(text) {
		text = string(bytes.ToValidUTF8(content, []byte("")))
	}

	doc := &ParsedDocument{
		ID:      uuid.New().String(),
		Title:   filepath.Base(filename),
		Content: text,
		Metadata: map[string]string{
			"filename": filename,
			"type":     "csv",
		},
	}

	return doc, nil
}

// Supports checks if this parser supports the file extension
func (p *CSVParser) Supports(ext string) bool {
	return ext == ".csv"
}

// ChunkingStrategy defines text chunking strategies
type ChunkingStrategy interface {
	Chunk(text string) []*Chunk
}

// RecursiveChunker implements recursive text chunking
type RecursiveChunker struct {
	ChunkSize    int
	ChunkOverlap int
	Separators   []string
}

// NewRecursiveChunker creates a new recursive chunker with default settings
func NewRecursiveChunker() *RecursiveChunker {
	return &RecursiveChunker{
		ChunkSize:    1000,
		ChunkOverlap: 200,
		Separators:   []string{"\n\n", "\n", ". ", " ", ""},
	}
}

// Chunk splits text into chunks using recursive separator approach
func (c *RecursiveChunker) Chunk(text string) []*Chunk {
	if text == "" {
		return nil
	}

	var chunks []*Chunk
	position := 0

	// Split by paragraphs first
	paragraphs := c.splitBySeparators(text, c.Separators)

	var currentChunk strings.Builder
	for _, para := range paragraphs {
		if currentChunk.Len()+len(para) > c.ChunkSize && currentChunk.Len() > 0 {
			// Save current chunk
			chunk := &Chunk{
				ID:       uuid.New().String(),
				Content:  strings.TrimSpace(currentChunk.String()),
				Position: position,
			}
			chunks = append(chunks, chunk)
			position++

			// Start new chunk with overlap
			content := currentChunk.String()
			currentChunk.Reset()
			if len(content) > c.ChunkOverlap {
				currentChunk.WriteString(content[len(content)-c.ChunkOverlap:])
			}
		}
		currentChunk.WriteString(para)
	}

	// Don't forget the last chunk
	if currentChunk.Len() > 0 {
		chunk := &Chunk{
			ID:       uuid.New().String(),
			Content:  strings.TrimSpace(currentChunk.String()),
			Position: position,
		}
		chunks = append(chunks, chunk)
	}

	return chunks
}

// splitBySeparators splits text by separators in order of priority
func (c *RecursiveChunker) splitBySeparators(text string, separators []string) []string {
	if len(separators) == 0 {
		return []string{text}
	}

	separator := separators[0]
	if separator == "" {
		// Final fallback: split by chunk size
		return c.splitBySize(text, c.ChunkSize)
	}

	parts := strings.Split(text, separator)
	var result []string

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if len(part) <= c.ChunkSize {
			result = append(result, part+separator)
		} else {
			// Recursively split with next separator
			subParts := c.splitBySeparators(part, separators[1:])
			result = append(result, subParts...)
		}
	}

	return result
}

// splitBySize splits text by fixed size
func (c *RecursiveChunker) splitBySize(text string, size int) []string {
	var parts []string
	for len(text) > 0 {
		if len(text) <= size {
			parts = append(parts, text)
			break
		}
		parts = append(parts, text[:size])
		text = text[size:]
	}
	return parts
}

// TokenCount estimates token count (rough approximation: 1 token ~ 4 characters)
func TokenCount(text string) int {
	return len(text) / 4
}

// IngestionPipeline orchestrates document parsing and chunking
type IngestionPipeline struct {
	parserRegistry *ParserRegistry
	chunker        ChunkingStrategy
}

// NewIngestionPipeline creates a new ingestion pipeline
func NewIngestionPipeline() *IngestionPipeline {
	return &IngestionPipeline{
		parserRegistry: NewParserRegistry(),
		chunker:        NewRecursiveChunker(),
	}
}

// ProcessDocument processes a document through the pipeline
func (p *IngestionPipeline) ProcessDocument(ctx context.Context, content []byte, filename string) (*ParsedDocument, error) {
	// 1. Parse document
	parser, err := p.parserRegistry.GetParser(filename)
	if err != nil {
		// Fallback to text parser
		parser = &TextParser{}
	}

	doc, err := parser.Parse(ctx, content, filename)
	if err != nil {
		return nil, fmt.Errorf("failed to parse document: %w", err)
	}

	// 2. Chunk document
	doc.Chunks = p.chunker.Chunk(doc.Content)

	// 3. Add metadata to chunks
	for _, chunk := range doc.Chunks {
		chunk.Metadata = map[string]string{
			"document_id":   doc.ID,
			"document_title": doc.Title,
			"source":        filename,
		}
	}

	return doc, nil
}

// SetChunker sets a custom chunking strategy
func (p *IngestionPipeline) SetChunker(chunker ChunkingStrategy) {
	p.chunker = chunker
}

// RegisterParser registers a custom parser
func (p *IngestionPipeline) RegisterParser(ext string, parser DocumentParser) {
	p.parserRegistry.Register(ext, parser)
}

// ReadFile reads file content from various sources
func ReadFile(r io.Reader) ([]byte, error) {
	return io.ReadAll(r)
}

// HTMLParser parses HTML files
type HTMLParser struct{}

// Parse parses HTML content
func (p *HTMLParser) Parse(ctx context.Context, content []byte, filename string) (*ParsedDocument, error) {
	text := string(content)
	if !utf8.ValidString(text) {
		text = string(bytes.ToValidUTF8(content, []byte("")))
	}

	// Basic HTML tag removal (simplified)
	text = stripHTMLTags(text)

	doc := &ParsedDocument{
		ID:      uuid.New().String(),
		Title:   filepath.Base(filename),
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

// stripHTMLTags removes HTML tags from text (simplified implementation)
func stripHTMLTags(text string) string {
	var result strings.Builder
	inTag := false
	for _, r := range text {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// XMLParser parses XML files
type XMLParser struct{}

// Parse parses XML content
func (p *XMLParser) Parse(ctx context.Context, content []byte, filename string) (*ParsedDocument, error) {
	text := string(content)
	if !utf8.ValidString(text) {
		text = string(bytes.ToValidUTF8(content, []byte("")))
	}

	// Basic XML tag removal
	text = stripHTMLTags(text) // Reuse HTML tag stripper for XML

	doc := &ParsedDocument{
		ID:      uuid.New().String(),
		Title:   filepath.Base(filename),
		Content: text,
		Metadata: map[string]string{
			"filename": filename,
			"type":     "xml",
		},
	}

	return doc, nil
}

// Supports checks if this parser supports the file extension
func (p *XMLParser) Supports(ext string) bool {
	return ext == ".xml"
}

// YAMLParser parses YAML files
type YAMLParser struct{}

// Parse parses YAML content
func (p *YAMLParser) Parse(ctx context.Context, content []byte, filename string) (*ParsedDocument, error) {
	text := string(content)
	if !utf8.ValidString(text) {
		text = string(bytes.ToValidUTF8(content, []byte("")))
	}

	doc := &ParsedDocument{
		ID:      uuid.New().String(),
		Title:   filepath.Base(filename),
		Content: text,
		Metadata: map[string]string{
			"filename": filename,
			"type":     "yaml",
		},
	}

	return doc, nil
}

// Supports checks if this parser supports the file extension
func (p *YAMLParser) Supports(ext string) bool {
	return ext == ".yaml" || ext == ".yml"
}
