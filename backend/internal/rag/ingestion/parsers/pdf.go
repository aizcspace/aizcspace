// Package parsers provides document parsing implementations
package parsers

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gaas-platform/backend/internal/rag/ingestion"
)

// PDFParser parses PDF documents
// Note: This is a simplified implementation. In production, use a proper PDF parsing library
// like github.com/ledongthuc/pdf or call an external service

type PDFParser struct {
	// In production, this would hold a PDF parsing library client
	extractTextFunc func(content []byte) (string, error)
}

// NewPDFParser creates a new PDF parser
func NewPDFParser() *PDFParser {
	return &PDFParser{
		extractTextFunc: defaultPDFTextExtraction,
	}
}

// NewPDFParserWithExtractor creates a PDF parser with custom text extractor
func NewPDFParserWithExtractor(extractor func(content []byte) (string, error)) *PDFParser {
	return &PDFParser{
		extractTextFunc: extractor,
	}
}

// Parse parses PDF content
func (p *PDFParser) Parse(ctx context.Context, content []byte, filename string) (*ingestion.ParsedDocument, error) {
	// Extract text from PDF
	text, err := p.extractTextFunc(content)
	if err != nil {
		return nil, fmt.Errorf("failed to extract text from PDF: %w", err)
	}

	// Clean and normalize text
	text = p.cleanText(text)

	// Extract title from filename or first line
	title := p.extractTitle(text, filename)

	doc := &ingestion.ParsedDocument{
		ID:      uuid.New().String(),
		Title:   title,
		Content: text,
		Metadata: map[string]string{
			"filename": filename,
			"type":     "pdf",
			"pages":    "unknown", // Would be populated by real PDF parser
		},
	}

	return doc, nil
}

// Supports checks if this parser supports the file extension
func (p *PDFParser) Supports(ext string) bool {
	return ext == ".pdf"
}

// cleanText cleans and normalizes extracted text
func (p *PDFParser) cleanText(text string) string {
	// Remove excessive whitespace
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	
	// Remove multiple consecutive newlines
	for strings.Contains(text, "\n\n\n") {
		text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	}
	
	// Remove null bytes
	text = strings.ReplaceAll(text, "\x00", "")
	
	return strings.TrimSpace(text)
}

// extractTitle extracts title from document
func (p *PDFParser) extractTitle(text, filename string) string {
	// Try to find title from first non-empty line
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && len(line) < 200 {
			// Check if it looks like a title (not a header/footer)
			if !strings.Contains(line, "Page") && !strings.Contains(line, "http") {
				return line
			}
		}
	}
	
	// Fallback to filename
	return strings.TrimSuffix(filename, ".pdf")
}

// defaultPDFTextExtraction is a placeholder for PDF text extraction
// In production, this would use a proper PDF library
func defaultPDFTextExtraction(content []byte) (string, error) {
	// This is a simplified implementation
	// In production, use github.com/ledongthuc/pdf or similar
	
	// For now, try to extract text between common PDF text markers
	text := string(content)
	
	// Basic text extraction - remove binary data
	var result strings.Builder
	for _, r := range text {
		if r >= 32 && r < 127 || r == '\n' || r == '\t' || r == ' ' {
			result.WriteRune(r)
		}
	}
	
	extracted := result.String()
	if len(extracted) < 100 {
		return "", fmt.Errorf("unable to extract meaningful text from PDF")
	}
	
	return extracted, nil
}

// PDFMetadata represents metadata extracted from PDF
type PDFMetadata struct {
	Title    string
	Author   string
	Subject  string
	Pages    int
	Creation string
}

// ExtractPDFMetadata extracts metadata from PDF content
func ExtractPDFMetadata(content []byte) (*PDFMetadata, error) {
	// Placeholder implementation
	// In production, use proper PDF metadata extraction
	return &PDFMetadata{
		Title:   "",
		Author:  "",
		Subject: "",
		Pages:   0,
	}, nil
}
