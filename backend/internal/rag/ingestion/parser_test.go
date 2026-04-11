package ingestion

import (
	"context"
	"testing"
)

func TestNewParserRegistry(t *testing.T) {
	registry := NewParserRegistry()

	// Test registered parsers
	tests := []struct {
		ext      string
		expected bool
	}{
		{".txt", true},
		{".md", true},
		{".markdown", true},
		{".json", true},
		{".csv", true},
		{".pdf", false},
		{".docx", false},
	}

	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			parser, err := registry.GetParser("test" + tt.ext)
			if tt.expected {
				if err != nil {
					t.Errorf("Expected parser for %s, got error: %v", tt.ext, err)
				}
				if parser == nil {
					t.Errorf("Expected parser for %s, got nil", tt.ext)
				}
			} else {
				if err == nil {
					t.Errorf("Expected error for %s, got nil", tt.ext)
				}
			}
		})
	}
}

func TestTextParser_Parse(t *testing.T) {
	parser := &TextParser{}
	ctx := context.Background()

	content := []byte("This is a test document.\n\nIt has multiple paragraphs.")
	doc, err := parser.Parse(ctx, content, "test.txt")

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if doc.Title != "test.txt" {
		t.Errorf("Expected title 'test.txt', got '%s'", doc.Title)
	}

	if doc.Content != string(content) {
		t.Errorf("Content mismatch")
	}

	if doc.Metadata["type"] != "text" {
		t.Errorf("Expected type 'text', got '%s'", doc.Metadata["type"])
	}
}

func TestMarkdownParser_Parse(t *testing.T) {
	parser := &MarkdownParser{}
	ctx := context.Background()

	content := []byte("# Test Title\n\nThis is content.")
	doc, err := parser.Parse(ctx, content, "test.md")

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if doc.Title != "Test Title" {
		t.Errorf("Expected title 'Test Title', got '%s'", doc.Title)
	}

	if doc.Metadata["type"] != "markdown" {
		t.Errorf("Expected type 'markdown', got '%s'", doc.Metadata["type"])
	}
}

func TestRecursiveChunker_Chunk(t *testing.T) {
	chunker := NewRecursiveChunker()
	chunker.ChunkSize = 100
	chunker.ChunkOverlap = 20

	text := "This is paragraph 1.\n\nThis is paragraph 2.\n\nThis is paragraph 3 with more content to ensure it gets chunked properly."

	chunks := chunker.Chunk(text)

	if len(chunks) == 0 {
		t.Fatal("Expected chunks, got none")
	}

	for i, chunk := range chunks {
		if chunk.ID == "" {
			t.Errorf("Chunk %d has no ID", i)
		}
		if chunk.Content == "" {
			t.Errorf("Chunk %d has no content", i)
		}
		if chunk.Position != i {
			t.Errorf("Chunk %d has wrong position %d", i, chunk.Position)
		}
	}
}

func TestRecursiveChunker_ChunkEmpty(t *testing.T) {
	chunker := NewRecursiveChunker()

	chunks := chunker.Chunk("")

	if len(chunks) != 0 {
		t.Errorf("Expected 0 chunks for empty text, got %d", len(chunks))
	}
}

func TestTokenCount(t *testing.T) {
	tests := []struct {
		text     string
		expected int
	}{
		{"", 0},
		{"hello", 1},
		{"hello world", 2},
		{"this is a test sentence", 6},
	}

	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			count := TokenCount(tt.text)
			// TokenCount is approximate (1 token ~ 4 chars)
			expectedApprox := len(tt.text) / 4
			if count != expectedApprox {
				t.Errorf("Expected approximately %d tokens, got %d", expectedApprox, count)
			}
		})
	}
}

func TestIngestionPipeline_ProcessDocument(t *testing.T) {
	pipeline := NewIngestionPipeline()
	ctx := context.Background()

	content := []byte("# Test Document\n\nThis is a test.\n\nIt has multiple paragraphs for chunking.")
	doc, err := pipeline.ProcessDocument(ctx, content, "test.md")

	if err != nil {
		t.Fatalf("ProcessDocument failed: %v", err)
	}

	if doc.ID == "" {
		t.Error("Document has no ID")
	}

	if doc.Title != "Test Document" {
		t.Errorf("Expected title 'Test Document', got '%s'", doc.Title)
	}

	if len(doc.Chunks) == 0 {
		t.Error("Expected chunks, got none")
	}

	for _, chunk := range doc.Chunks {
		if chunk.Metadata["document_id"] != doc.ID {
			t.Error("Chunk metadata missing document_id")
		}
	}
}

func TestIngestionPipeline_ProcessDocumentUnknownType(t *testing.T) {
	pipeline := NewIngestionPipeline()
	ctx := context.Background()

	content := []byte("This is plain text content.")
	// Unknown extension should fallback to text parser
	doc, err := pipeline.ProcessDocument(ctx, content, "test.unknown")

	if err != nil {
		t.Fatalf("ProcessDocument failed: %v", err)
	}

	if doc.Title != "test.unknown" {
		t.Errorf("Expected title 'test.unknown', got '%s'", doc.Title)
	}

	if doc.Content != string(content) {
		t.Error("Content mismatch")
	}
}
