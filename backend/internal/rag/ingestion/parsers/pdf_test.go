package parsers

import (
	"context"
	"strings"
	"testing"
)

func TestPDFParser_Parse(t *testing.T) {
	parser := NewPDFParser()
	ctx := context.Background()

	t.Run("parse simple PDF text stream", func(t *testing.T) {
		// Minimal PDF-like content with BT/ET blocks and Tj operator
		content := []byte(
			"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n" +
				"BT\n/F1 12 Tf\n100 700 Td\n(Hello World) Tj\nET\n" +
				"BT\n/F1 12 Tf\n100 680 Td\n(This is a test document.) Tj\nET\n",
		)

		doc, err := parser.Parse(ctx, content, "test.pdf")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if doc == nil {
			t.Fatal("expected document, got nil")
		}

		if !strings.Contains(doc.Content, "Hello World") {
			t.Errorf("expected content to contain 'Hello World', got: %s", doc.Content)
		}

		if !strings.Contains(doc.Content, "This is a test document.") {
			t.Errorf("expected content to contain 'This is a test document.', got: %s", doc.Content)
		}
	})

	t.Run("parse PDF with TJ operator", func(t *testing.T) {
		content := []byte(
			"BT\n[(Hello ) -20 (World)] TJ\nET",
		)

		doc, err := parser.Parse(ctx, content, "test-tj.pdf")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if doc == nil {
			t.Fatal("expected document, got nil")
		}

		if !strings.Contains(doc.Content, "Hello World") {
			t.Errorf("expected content to contain 'Hello World', got: %s", doc.Content)
		}
	})

	t.Run("fallback for binary-only content", func(t *testing.T) {
		// Content with enough printable ASCII but no BT/ET blocks
		content := []byte(strings.Repeat("This is plain text content that should be extracted via fallback. ", 5))

		doc, err := parser.Parse(ctx, content, "test-fallback.pdf")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if doc == nil {
			t.Fatal("expected document, got nil")
		}

		if !strings.Contains(doc.Content, "plain text content") {
			t.Errorf("expected fallback extraction, got: %s", doc.Content)
		}
	})

	t.Run("error for insufficient content", func(t *testing.T) {
		content := []byte("abc")

		_, err := parser.Parse(ctx, content, "empty.pdf")
		if err == nil {
			t.Fatal("expected error for insufficient content")
		}
	})
}

func TestExtractPDFMetadata(t *testing.T) {
	content := []byte(
		"<< /Type /Catalog /Title (Test Document) /Author (John Doe) /Subject (Testing) /Pages 5 0 R >>",
	)

	meta, err := ExtractPDFMetadata(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if meta.Title != "Test Document" {
		t.Errorf("expected title 'Test Document', got %q", meta.Title)
	}

	if meta.Author != "John Doe" {
		t.Errorf("expected author 'John Doe', got %q", meta.Author)
	}

	if meta.Subject != "Testing" {
		t.Errorf("expected subject 'Testing', got %q", meta.Subject)
	}
}
