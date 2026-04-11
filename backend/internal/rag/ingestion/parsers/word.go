// Package parsers provides document parsing implementations
package parsers

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/google/uuid"
	"gaas-platform/backend/internal/rag/ingestion"
)

// WordParser parses Microsoft Word documents (.docx)
type WordParser struct{}

// NewWordParser creates a new Word parser
func NewWordParser() *WordParser {
	return &WordParser{}
}

// Parse parses Word document content
func (p *WordParser) Parse(ctx context.Context, content []byte, filename string) (*ingestion.ParsedDocument, error) {
	// Extract text from .docx (which is a ZIP file)
	text, err := p.extractTextFromDocx(content)
	if err != nil {
		return nil, fmt.Errorf("failed to extract text from Word document: %w", err)
	}

	// Clean text
	text = p.cleanText(text)

	// Extract title
	title := p.extractTitle(text, filename)

	doc := &ingestion.ParsedDocument{
		ID:      uuid.New().String(),
		Title:   title,
		Content: text,
		Metadata: map[string]string{
			"filename": filename,
			"type":     "docx",
		},
	}

	return doc, nil
}

// Supports checks if this parser supports the file extension
func (p *WordParser) Supports(ext string) bool {
	return ext == ".docx" || ext == ".doc"
}

// extractTextFromDocx extracts text from .docx file
func (p *WordParser) extractTextFromDocx(content []byte) (string, error) {
	// .docx is a ZIP file containing XML files
	zipReader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return "", fmt.Errorf("failed to read docx as zip: %w", err)
	}

	var text strings.Builder

	// Read document.xml which contains the main content
	for _, file := range zipReader.File {
		if file.Name == "word/document.xml" {
			rc, err := file.Open()
			if err != nil {
				return "", fmt.Errorf("failed to open document.xml: %w", err)
			}
			defer rc.Close()

			content, err := io.ReadAll(rc)
			if err != nil {
				return "", fmt.Errorf("failed to read document.xml: %w", err)
			}

			// Parse XML and extract text
			textContent := p.parseDocumentXML(content)
			text.WriteString(textContent)
			break
		}
	}

	result := text.String()
	if result == "" {
		return "", fmt.Errorf("no text content found in document")
	}

	return result, nil
}

// parseDocumentXML parses Word document XML and extracts text
func (p *WordParser) parseDocumentXML(content []byte) string {
	// Word document XML structure:
	// <w:document>
	//   <w:body>
	//     <w:p> (paragraph)
	//       <w:r> (run)
	//         <w:t>Text</w:t>
	//       </w:r>
	//     </w:p>
	//   </w:body>
	// </w:document>

	// Simple XML parsing - extract text between <w:t> tags
	var text strings.Builder
	decoder := xml.NewDecoder(bytes.NewReader(content))
	inTextElement := false

	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}

		switch se := token.(type) {
		case xml.StartElement:
			if se.Name.Local == "t" {
				inTextElement = true
			}
		case xml.EndElement:
			if se.Name.Local == "t" {
				inTextElement = false
			}
			// Add paragraph break after paragraph elements
			if se.Name.Local == "p" {
				text.WriteString("\n")
			}
		case xml.CharData:
			if inTextElement {
				text.Write(se)
			}
		}
	}

	return text.String()
}

// cleanText cleans extracted text
func (p *WordParser) cleanText(text string) string {
	// Remove excessive whitespace
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	
	// Remove multiple consecutive newlines
	for strings.Contains(text, "\n\n\n") {
		text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	}
	
	return strings.TrimSpace(text)
}

// extractTitle extracts title from document
func (p *WordParser) extractTitle(text, filename string) string {
	// Try to find title from first non-empty line
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && len(line) < 200 {
			return line
		}
	}
	
	// Fallback to filename
	return strings.TrimSuffix(filename, ".docx")
}

// DocParser parses legacy .doc files
// Note: .doc is a binary format and requires external tools or libraries
type DocParser struct{}

// NewDocParser creates a new .doc parser
func NewDocParser() *DocParser {
	return &DocParser{}
}

// Parse parses .doc content
func (p *DocParser) Parse(ctx context.Context, content []byte, filename string) (*ingestion.ParsedDocument, error) {
	// .doc is a complex binary format
	// In production, use external tools like antiword, catdoc, or libraries
	// For now, return an error suggesting conversion
	return nil, fmt.Errorf(".doc format not supported directly, please convert to .docx or .pdf")
}

// Supports checks if this parser supports the file extension
func (p *DocParser) Supports(ext string) bool {
	return ext == ".doc"
}
