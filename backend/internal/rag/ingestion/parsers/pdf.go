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

// defaultPDFTextExtraction extracts text from PDF content streams.
// It parses BT/ET text blocks and Tj/TJ operators as a lightweight fallback
// when no external PDF library is available.
func defaultPDFTextExtraction(content []byte) (string, error) {
	text := string(content)

	// Try structured text extraction from PDF content streams
	extracted := extractPDFTextStreams(text)
	if len(extracted) > 0 {
		return extracted, nil
	}

	// Fallback: strip binary data and keep printable ASCII
	var result strings.Builder
	for _, r := range text {
		if r >= 32 && r < 127 || r == '\n' || r == '\t' || r == ' ' {
			result.WriteRune(r)
		}
	}

	extracted = result.String()
	if len(extracted) < 100 {
		return "", fmt.Errorf("unable to extract meaningful text from PDF")
	}

	return extracted, nil
}

// extractPDFTextStreams extracts text from PDF BT/ET blocks and Tj/TJ operators.
func extractPDFTextStreams(text string) string {
	var result strings.Builder

	// Scan for BT ... ET blocks
	btIdx := 0
	for {
		start := strings.Index(text[btIdx:], "BT")
		if start == -1 {
			break
		}
		start += btIdx
		end := strings.Index(text[start:], "ET")
		if end == -1 {
			break
		}
		end += start

		block := text[start:end]
		blockText := extractTextFromPDFBlock(block)
		if blockText != "" {
			if result.Len() > 0 {
				result.WriteString("\n")
			}
			result.WriteString(blockText)
		}

		btIdx = end + 2
	}

	return result.String()
}

// extractTextFromPDFBlock extracts text strings from a single BT/ET block.
func extractTextFromPDFBlock(block string) string {
	var result strings.Builder
	i := 0
	for i < len(block) {
		// Look for Tj operator: (string) Tj
		if i+2 < len(block) && block[i:i+2] == "Tj" {
			// Backtrack to find the string operand
			if s := findPrecedingPDFString(block, i); s != "" {
				if result.Len() > 0 {
					result.WriteString(" ")
				}
				result.WriteString(s)
			}
			i += 2
			continue
		}

		// Look for TJ operator: [...] TJ
		if i+2 < len(block) && block[i:i+2] == "TJ" {
			// Backtrack to find the array operand
			if s := findPrecedingPDFArrayStrings(block, i); s != "" {
				if result.Len() > 0 {
					result.WriteString(" ")
				}
				result.WriteString(s)
			}
			i += 2
			continue
		}

		i++
	}

	return result.String()
}

// findPrecedingPDFString searches backward for a PDF string operand before an operator.
func findPrecedingPDFString(block string, opPos int) string {
	// Skip whitespace before operator
	pos := opPos - 1
	for pos >= 0 && isPDFWhitespace(block[pos]) {
		pos--
	}
	if pos < 0 {
		return ""
	}

	// Hex string: <...>
	if block[pos] == '>' {
		start := strings.LastIndex(block[:pos+1], "<")
		if start != -1 {
			return parsePDFHexString(block[start:pos+1])
		}
		return ""
	}

	// Literal string: (...)
	if block[pos] == ')' {
		// Find matching '('
		depth := 0
		for j := pos; j >= 0; j-- {
			if block[j] == ')' && (j == pos || !isEscaped(block, j)) {
				depth++
			} else if block[j] == '(' && !isEscaped(block, j) {
				depth--
				if depth == 0 {
					return parsePDFLiteralString(block[j:pos+1])
				}
			}
		}
	}

	return ""
}

// findPrecedingPDFArrayStrings searches backward for a PDF array [...] before an operator
// and extracts all string elements from it.
func findPrecedingPDFArrayStrings(block string, opPos int) string {
	// Skip whitespace
	pos := opPos - 1
	for pos >= 0 && isPDFWhitespace(block[pos]) {
		pos--
	}
	if pos < 0 || block[pos] != ']' {
		return ""
	}

	// Find matching '['
	depth := 0
	start := -1
	for j := pos; j >= 0; j-- {
		if block[j] == ']' && !isEscaped(block, j) {
			depth++
		} else if block[j] == '[' && !isEscaped(block, j) {
			depth--
			if depth == 0 {
				start = j
				break
			}
		}
	}
	if start == -1 {
		return ""
	}

	arrayContent := block[start+1 : pos]
	var parts []string

	// Extract strings from array content
	j := 0
	for j < len(arrayContent) {
		// Skip whitespace and numbers (spacing adjustments in TJ)
		for j < len(arrayContent) && (isPDFWhitespace(arrayContent[j]) || (arrayContent[j] >= '0' && arrayContent[j] <= '9') || arrayContent[j] == '-' || arrayContent[j] == '+') {
			j++
		}
		if j >= len(arrayContent) {
			break
		}

		if arrayContent[j] == '(' {
			// Find matching ')'
			depth := 0
			for k := j; k < len(arrayContent); k++ {
				if arrayContent[k] == '(' && !isEscaped(arrayContent, k) {
					depth++
				} else if arrayContent[k] == ')' && !isEscaped(arrayContent, k) {
					depth--
					if depth == 0 {
						if s := parsePDFLiteralString(arrayContent[j:k+1]); s != "" {
							parts = append(parts, s)
						}
						j = k + 1
						break
					}
				}
			}
			if j < len(arrayContent) && arrayContent[j] == '(' {
				j++ // avoid infinite loop on unmatched
			}
		} else if arrayContent[j] == '<' {
			end := strings.Index(arrayContent[j:], ">")
			if end != -1 {
				if s := parsePDFHexString(arrayContent[j:j+end+1]); s != "" {
					parts = append(parts, s)
				}
				j += end + 1
			} else {
				j++
			}
		} else {
			j++
		}
	}

	return strings.Join(parts, "")
}

// isPDFWhitespace checks if a byte is PDF whitespace.
func isPDFWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\x00' || b == '\x0c'
}

// isEscaped checks if the character at position i is escaped by an odd number of backslashes.
func isEscaped(s string, i int) bool {
	count := 0
	for j := i - 1; j >= 0 && s[j] == '\\'; j-- {
		count++
	}
	return count%2 == 1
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
	meta := &PDFMetadata{}
	text := string(content)

	// Extract common metadata fields from the PDF Info dictionary
	meta.Title = extractPDFString(text, "/Title")
	meta.Author = extractPDFString(text, "/Author")
	meta.Subject = extractPDFString(text, "/Subject")
	if meta.Subject == "" {
		meta.Subject = extractPDFString(text, "/Keywords")
	}

	// Count pages by looking for /Type /Page occurrences
	meta.Pages = countPDFPages(text)

	return meta, nil
}

// extractPDFString extracts a PDF literal string value for a given key.
// It handles simple (text) and <hex> string formats found in raw PDF data.
func extractPDFString(text, key string) string {
	idx := strings.Index(text, key)
	if idx == -1 {
		return ""
	}
	start := idx + len(key)
	if start >= len(text) {
		return ""
	}

	// Skip whitespace
	for start < len(text) && (text[start] == ' ' || text[start] == '\t' || text[start] == '\n' || text[start] == '\r') {
		start++
	}
	if start >= len(text) {
		return ""
	}

	// Literal string: (content)
	if text[start] == '(' {
		return parsePDFLiteralString(text[start:])
	}

	// Hex string: <hexdata>
	if text[start] == '<' {
		return parsePDFHexString(text[start:])
	}

	return ""
}

// parsePDFLiteralString parses a PDF literal string starting with '('.
func parsePDFLiteralString(s string) string {
	if len(s) == 0 || s[0] != '(' {
		return ""
	}
	var result strings.Builder
	depth := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '(' {
			if depth > 0 {
				result.WriteByte(ch)
			}
			depth++
			continue
		}
		if ch == ')' {
			depth--
			if depth == 0 {
				break
			}
			result.WriteByte(ch)
			continue
		}
		if ch == '\\' && i+1 < len(s) {
			next := s[i+1]
			switch next {
			case 'n':
				result.WriteByte('\n')
			case 'r':
				result.WriteByte('\r')
			case 't':
				result.WriteByte('\t')
			case 'b':
				result.WriteByte('\b')
			case 'f':
				result.WriteByte('\f')
			case '(':
				result.WriteByte('(')
			case ')':
				result.WriteByte(')')
			case '\\':
				result.WriteByte('\\')
			default:
				// Octal escape or literal next char
				if next >= '0' && next <= '7' {
					val := 0
					count := 0
					for j := i + 1; j < len(s) && count < 3 && s[j] >= '0' && s[j] <= '7'; j++ {
						val = val*8 + int(s[j]-'0')
						count++
					}
					if count > 0 {
						result.WriteByte(byte(val))
						i += count - 1
					}
				} else {
					result.WriteByte(next)
				}
			}
			i++
			continue
		}
		if depth > 0 {
			result.WriteByte(ch)
		}
	}
	return result.String()
}

// parsePDFHexString parses a PDF hex string starting with '<'.
func parsePDFHexString(s string) string {
	if len(s) == 0 || s[0] != '<' {
		return ""
	}
	end := strings.Index(s, ">")
	if end == -1 {
		return ""
	}
	hex := s[1:end]
	// Remove whitespace
	hex = strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			return r
		}
		return -1
	}, hex)

	if len(hex)%2 != 0 {
		hex += "0"
	}

	b, err := hexDecode(hex)
	if err != nil {
		return ""
	}

	// Check for UTF-16 BOM
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		return utf16BEToString(b[2:])
	}
	return string(b)
}

// hexDecode decodes a hex string to bytes.
func hexDecode(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("invalid hex length")
	}
	b := make([]byte, len(s)/2)
	for i := 0; i < len(s); i += 2 {
		v1 := hexValue(s[i])
		v2 := hexValue(s[i+1])
		if v1 < 0 || v2 < 0 {
			return nil, fmt.Errorf("invalid hex character")
		}
		b[i/2] = byte(v1<<4 | v2)
	}
	return b, nil
}

func hexValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// utf16BEToString converts UTF-16 BE bytes to a Go string.
func utf16BEToString(b []byte) string {
	if len(b)%2 != 0 {
		b = b[:len(b)-1]
	}
	var runes []rune
	for i := 0; i < len(b); i += 2 {
		r := rune(b[i])<<8 | rune(b[i+1])
		if r == 0x0000 {
			continue
		}
		runes = append(runes, r)
	}
	return string(runes)
}

// countPDFPages estimates the page count by counting /Type /Page occurrences.
func countPDFPages(text string) int {
	count := 0
	patterns := []string{"/Type /Page", "/Type/Page"}
	for _, pat := range patterns {
		start := 0
		for {
			idx := strings.Index(text[start:], pat)
			if idx == -1 {
				break
			}
			count++
			start += idx + len(pat)
		}
	}
	// PDFs often have /Type /Pages (parent) and /Type /Page (leaf).
	// Subtract one to account for the catalog /Pages object if count > 0.
	if count > 0 {
		count--
	}
	if count < 0 {
		count = 0
	}
	return count
}
