// Package service provides document ingestion and processing functionality
package service

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"strings"
	"time"

	"gaas-platform/backend/internal/knowledge/domain"
)

// IngestionService handles document ingestion and processing
type IngestionService struct {
	docRepo     domain.DocumentRepository
	chunkRepo   domain.ChunkRepository
	kbRepo      domain.KnowledgeBaseRepository
	vectorStore domain.VectorStore
	embedding   EmbeddingService
	fileStore   domain.FileStore
}

// NewIngestionService creates a new ingestion service
func NewIngestionService(
	docRepo domain.DocumentRepository,
	chunkRepo domain.ChunkRepository,
	kbRepo domain.KnowledgeBaseRepository,
	vectorStore domain.VectorStore,
	embedding EmbeddingService,
	fileStore domain.FileStore,
) *IngestionService {
	return &IngestionService{
		docRepo:     docRepo,
		chunkRepo:   chunkRepo,
		kbRepo:      kbRepo,
		vectorStore: vectorStore,
		embedding:   embedding,
		fileStore:   fileStore,
	}
}

// ProcessDocument processes a document: extract text, chunk, generate embeddings
func (s *IngestionService) ProcessDocument(ctx context.Context, docID string, content []byte) error {
	// Get document
	doc, err := s.docRepo.GetByID(ctx, docID)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	// Update status to processing
	if err := s.docRepo.UpdateStatus(ctx, docID, domain.DocStatusProcessing, ""); err != nil {
		slog.Error("failed to update document status", "error", err, "doc_id", docID)
	}

	// Extract text based on document type
	text, err := s.extractText(doc.Type, content)
	if err != nil {
		s.docRepo.UpdateStatus(ctx, docID, domain.DocStatusFailed, err.Error())
		return fmt.Errorf("failed to extract text: %w", err)
	}

	// Get knowledge base config for chunking
	chunkSize := 1000
	chunkOverlap := 200
	if kb, err := s.kbRepo.GetByID(ctx, doc.KnowledgeBaseID); err == nil && kb != nil {
		if kb.Config.ChunkSize > 0 {
			chunkSize = kb.Config.ChunkSize
		}
		if kb.Config.ChunkOverlap >= 0 {
			chunkOverlap = kb.Config.ChunkOverlap
		}
	}

	// Chunk the document
	chunks := s.chunkText(text, chunkSize, chunkOverlap)

	// Create chunk records
	chunkRecords := make([]*domain.Chunk, 0, len(chunks))
	for i, chunkText := range chunks {
		chunk := &domain.Chunk{
			DocumentID: docID,
			Content:    chunkText,
			Position:   i,
			Metadata: domain.ChunkMeta{
				StartChar: i * (chunkSize - chunkOverlap),
				EndChar:   i*(chunkSize-chunkOverlap) + len(chunkText),
			},
			CreatedAt: time.Now(),
		}
		chunkRecords = append(chunkRecords, chunk)
	}

	// Save chunks to database
	if err := s.chunkRepo.CreateBatch(ctx, chunkRecords); err != nil {
		s.docRepo.UpdateStatus(ctx, docID, domain.DocStatusFailed, err.Error())
		return fmt.Errorf("failed to save chunks: %w", err)
	}

	// Generate embeddings and save to vector store
	if err := s.indexChunks(ctx, doc.KnowledgeBaseID, docID, chunkRecords); err != nil {
		s.docRepo.UpdateStatus(ctx, docID, domain.DocStatusFailed, err.Error())
		return fmt.Errorf("failed to index chunks: %w", err)
	}

	// Update document status
	now := time.Now()
	doc.ChunkCount = len(chunkRecords)
	doc.Status = domain.DocStatusIndexed
	doc.IndexedAt = &now
	if err := s.docRepo.Update(ctx, doc); err != nil {
		slog.Error("failed to update document", "error", err, "doc_id", docID)
	}

	slog.Info("document processed successfully",
		"doc_id", docID,
		"chunks", len(chunkRecords),
	)

	return nil
}

// extractText extracts text from document based on type
func (s *IngestionService) extractText(docType domain.DocType, content []byte) (string, error) {
	switch docType {
	case domain.DocTypeText, domain.DocTypeMarkdown, domain.DocTypeCode:
		return string(content), nil
	case domain.DocTypeHTML:
		return s.extractTextFromHTML(content)
	case domain.DocTypePDF:
		return s.extractTextFromPDF(content)
	case domain.DocTypeWord:
		return s.extractTextFromWord(content)
	default:
		return string(content), nil
	}
}

// extractTextFromHTML extracts text from HTML
func (s *IngestionService) extractTextFromHTML(content []byte) (string, error) {
	// Simple HTML tag removal
	// In production, use a proper HTML parser like golang.org/x/net/html
	text := string(content)

	// Remove script and style tags with content
	text = removeTag(text, "script")
	text = removeTag(text, "style")

	// Remove all HTML tags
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

	// Clean up whitespace
	lines := strings.Split(result.String(), "\n")
	var cleanLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleanLines = append(cleanLines, line)
		}
	}

	return strings.Join(cleanLines, "\n"), nil
}

// removeTag removes HTML tag and its content
func removeTag(text, tag string) string {
	startTag := "<" + tag
	endTag := "</" + tag + ">"

	for {
		startIdx := strings.Index(strings.ToLower(text), startTag)
		if startIdx == -1 {
			break
		}

		endIdx := strings.Index(strings.ToLower(text[startIdx:]), endTag)
		if endIdx == -1 {
			// Remove from start tag to end of string
			text = text[:startIdx]
			break
		}

		endIdx += startIdx + len(endTag)
		text = text[:startIdx] + text[endIdx:]
	}

	return text
}

// extractTextFromPDF extracts text from PDF using pdftotext if available
func (s *IngestionService) extractTextFromPDF(content []byte) (string, error) {
	// Check if pdftotext is available
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return "", fmt.Errorf("pdftotext not found in PATH; install poppler-utils for PDF extraction")
	}

	cmd := exec.Command("pdftotext", "-", "-")
	cmd.Stdin = bytes.NewReader(content)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("pdftotext failed: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}

// extractTextFromWord extracts text from a .docx file using pure Go
func (s *IngestionService) extractTextFromWord(content []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return "", fmt.Errorf("invalid docx file: %w", err)
	}

	var documentXML io.ReadCloser
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			documentXML, err = f.Open()
			if err != nil {
				return "", fmt.Errorf("failed to open document.xml: %w", err)
			}
			break
		}
	}
	if documentXML == nil {
		return "", fmt.Errorf("document.xml not found in docx")
	}
	defer documentXML.Close()

	data, err := io.ReadAll(documentXML)
	if err != nil {
		return "", fmt.Errorf("failed to read document.xml: %w", err)
	}

	// Simple XML token parsing to extract text between <w:t> tags
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var result strings.Builder
	inTextTag := false

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("failed to parse document.xml: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "t" {
				inTextTag = true
			}
		case xml.EndElement:
			if t.Name.Local == "t" {
				inTextTag = false
			}
		case xml.CharData:
			if inTextTag {
				result.Write(t)
			}
		}
	}

	return strings.TrimSpace(result.String()), nil
}

// chunkText splits text into overlapping chunks
func (s *IngestionService) chunkText(text string, chunkSize, overlap int) []string {
	if chunkSize <= 0 {
		chunkSize = 1000
	}
	if overlap < 0 || overlap >= chunkSize {
		overlap = chunkSize / 5 // Default 20% overlap
	}

	var chunks []string
	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Split(bufio.ScanRunes)

	var currentChunk strings.Builder
	runeCount := 0

	for scanner.Scan() {
		rune := scanner.Text()
		currentChunk.WriteString(rune)
		runeCount++

		if runeCount >= chunkSize {
			chunks = append(chunks, currentChunk.String())

			// Keep overlap for next chunk
			chunkStr := currentChunk.String()
			if len(chunkStr) > overlap {
				currentChunk.Reset()
				currentChunk.WriteString(chunkStr[len(chunkStr)-overlap:])
				runeCount = overlap
			} else {
				currentChunk.Reset()
				runeCount = 0
			}
		}
	}

	// Add remaining content
	if currentChunk.Len() > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks
}

// indexChunks generates embeddings and indexes chunks in vector store
func (s *IngestionService) indexChunks(ctx context.Context, kbID, docID string, chunks []*domain.Chunk) error {
	if len(chunks) == 0 {
		return nil
	}

	// Extract chunk texts
	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		texts[i] = chunk.Content
	}

	// Generate embeddings
	embeddings, err := s.embedding.GenerateEmbeddings(ctx, texts)
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Create vectors
	vectors := make([]*domain.Vector, len(chunks))
	for i, chunk := range chunks {
		vectors[i] = &domain.Vector{
			ID:      chunk.ID,
			DocID:   docID,
			ChunkID: chunk.ID,
			Vector:  embeddings[i],
			Content: chunk.Content,
			Metadata: map[string]interface{}{
				"position": chunk.Position,
			},
		}
	}

	// Upsert to vector store
	if err := s.vectorStore.Upsert(ctx, kbID, vectors); err != nil {
		return fmt.Errorf("failed to upsert vectors: %w", err)
	}

	return nil
}

// ReindexDocument reindexes a document (useful for updating embeddings)
func (s *IngestionService) ReindexDocument(ctx context.Context, docID string, content []byte) error {
	// Delete existing chunks
	if err := s.chunkRepo.DeleteByDocumentID(ctx, docID); err != nil {
		return fmt.Errorf("failed to delete existing chunks: %w", err)
	}

	// Get document to find KB ID
	doc, err := s.docRepo.GetByID(ctx, docID)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	// Delete from vector store
	if err := s.vectorStore.DeleteDocument(ctx, doc.KnowledgeBaseID, docID); err != nil {
		slog.Warn("failed to delete vectors", "error", err, "doc_id", docID)
	}

	// Reprocess
	return s.ProcessDocument(ctx, docID, content)
}

// GetDocumentContent retrieves document content from storage
func (s *IngestionService) GetDocumentContent(ctx context.Context, docID string) ([]byte, error) {
	doc, err := s.docRepo.GetByID(ctx, docID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}
	if doc.StorageKey == "" {
		return nil, fmt.Errorf("document has no storage key")
	}
	content, err := s.fileStore.Download(ctx, doc.StorageKey)
	if err != nil {
		return nil, fmt.Errorf("failed to download document: %w", err)
	}
	return content, nil
}

// BatchProcessDocuments processes multiple documents
func (s *IngestionService) BatchProcessDocuments(ctx context.Context, docIDs []string, getContent func(string) ([]byte, error)) error {
	for _, docID := range docIDs {
		content, err := getContent(docID)
		if err != nil {
			slog.Error("failed to get document content", "error", err, "doc_id", docID)
			continue
		}

		if err := s.ProcessDocument(ctx, docID, content); err != nil {
			slog.Error("failed to process document", "error", err, "doc_id", docID)
			continue
		}
	}

	return nil
}

// IngestionJob represents a document ingestion job
type IngestionJob struct {
	ID          string    `json:"id"`
	DocumentID  string    `json:"document_id"`
	Status      string    `json:"status"`
	Progress    int       `json:"progress"` // 0-100
	Error       string    `json:"error,omitempty"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

// IngestionProgress represents ingestion progress
type IngestionProgress struct {
	TotalChunks     int `json:"total_chunks"`
	ProcessedChunks int `json:"processed_chunks"`
	FailedChunks    int `json:"failed_chunks"`
	CurrentChunk    int `json:"current_chunk"`
}

// Ensure IngestionService is properly implemented
var _ IngestionServiceInterface = (*IngestionService)(nil)

// IngestionServiceInterface defines ingestion service interface
type IngestionServiceInterface interface {
	ProcessDocument(ctx context.Context, docID string, content []byte) error
	ReindexDocument(ctx context.Context, docID string, content []byte) error
	BatchProcessDocuments(ctx context.Context, docIDs []string, getContent func(string) ([]byte, error)) error
}
