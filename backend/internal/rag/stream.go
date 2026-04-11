// Package rag provides streaming support for the RAG engine
package rag

import (
	"gaas-platform/backend/internal/rag/generation"
	"gaas-platform/backend/internal/rag/ingestion"
	"gaas-platform/backend/internal/rag/types"
	"context"
	"fmt"
	"strings"
	"time"
)

// StreamChunk represents a chunk of streaming response
type StreamChunk struct {
	Content string `json:"content"`
	Done    bool   `json:"done"`
	Error   error  `json:"error,omitempty"`
}

// StreamResult represents the final result of a streaming query
type StreamResult struct {
	Answer           string
	Sources          []*Source
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	Latency          time.Duration
}

// QueryStream performs a RAG query with streaming response
func (e *Engine) QueryStream(ctx context.Context, req *QueryRequest) (<-chan StreamChunk, *StreamResult, error) {
	
	if e.closed {
		return nil, nil, fmt.Errorf("engine is closed")
	}

	// Set defaults
	if req.TopK == 0 {
		req.TopK = e.config.TopK
	}
	if req.Model == "" {
		req.Model = e.config.DefaultModel
	}
	if req.Temperature == 0 {
		req.Temperature = e.config.DefaultTemperature
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = e.config.DefaultMaxTokens
	}

	// Retrieve chunks first (non-streaming)
	retrievalStart := time.Now()
	sources, err := e.retrieve(ctx, req)
	if err != nil {
		return nil, nil, fmt.Errorf("retrieval failed: %w", err)
	}
	retrievalLatency := time.Since(retrievalStart)

	// Convert sources to generation sources
	genSources := make([]*generation.Source, len(sources))
	for i, s := range sources {
		genSources[i] = &generation.Source{
			ChunkID:       s.ChunkID,
			DocumentID:    s.DocumentID,
			DocumentTitle: s.DocumentTitle,
			Content:       s.Content,
			Score:         s.Score,
		}
	}

	// Build generation request
	genReq := &generation.GenerateRequest{
		Query:               req.Query,
		Sources:             genSources,
		SystemPrompt:        req.SystemPrompt,
		ConversationHistory: req.ConversationHistory,
		Config: &generation.GenerationConfig{
			Model:       req.Model,
			Temperature: req.Temperature,
			MaxTokens:   req.MaxTokens,
			Stream:      true,
		},
	}

	// Start streaming
	streamStart := time.Now()
	genStream, err := e.generator.GenerateStream(ctx, genReq)
	if err != nil {
		return nil, nil, fmt.Errorf("generation failed: %w", err)
	}

	// Transform generation stream to RAG stream
	outputStream := make(chan StreamChunk, 10)
	
	go func() {
		defer close(outputStream)
		
		var fullContent strings.Builder
		for chunk := range genStream {
			if chunk.Error != nil {
				outputStream <- StreamChunk{
					Error: chunk.Error,
				}
				return
			}
			
			fullContent.WriteString(chunk.Content)
			outputStream <- StreamChunk{
				Content: chunk.Content,
				Done:    chunk.Done,
			}
		}
	}()

	// Prepare result (will be populated when streaming completes)
	result := &StreamResult{
		Sources:          sources,
		Latency:          time.Since(streamStart) + retrievalLatency,
	}

	return outputStream, result, nil
}

// IngestStream represents a stream of ingestion progress updates
type IngestStream struct {
	Stage    string  `json:"stage"`    // parsing, embedding, storing, completed, error
	Progress float64 `json:"progress"` // 0.0 to 1.0
	ChunkID  string  `json:"chunk_id,omitempty"`
	Error    error   `json:"error,omitempty"`
}

// IngestWithStream ingests a document with progress updates
func (e *Engine) IngestWithStream(ctx context.Context, req *IngestRequest) (<-chan IngestStream, *IngestResult, error) {
	
	if e.closed {
		return nil, nil, fmt.Errorf("engine is closed")
	}

	progress := make(chan IngestStream, 10)
	start := time.Now()

	go func() {
		defer close(progress)

		// Stage 1: Parsing
		progress <- IngestStream{Stage: "parsing", Progress: 0.1}
		parsedDoc, err := e.ingestionPipeline.ProcessDocument(ctx, req.Content, req.Filename)
		if err != nil {
			progress <- IngestStream{Stage: "error", Progress: 0, Error: err}
			return
		}
		progress <- IngestStream{Stage: "parsing", Progress: 0.3}

		// Stage 2: Embedding generation
		progress <- IngestStream{Stage: "embedding", Progress: 0.4}
		chunkTexts := make([]string, len(parsedDoc.Chunks))
		for i, chunk := range parsedDoc.Chunks {
			chunkTexts[i] = chunk.Content
		}

		embeddings, err := e.embedService.EmbedBatch(ctx, chunkTexts)
		if err != nil {
			progress <- IngestStream{Stage: "error", Progress: 0, Error: err}
			return
		}
		progress <- IngestStream{Stage: "embedding", Progress: 0.7}

		// Stage 3: Storing
		progress <- IngestStream{Stage: "storing", Progress: 0.8}
		for i, chunk := range parsedDoc.Chunks {
			if i >= len(embeddings) {
				break
			}

			chunkRecord := &types.Chunk{
				ID:              chunk.ID,
				DocumentID:      parsedDoc.ID,
				KnowledgeBaseID: req.KnowledgeBaseID,
				Content:         chunk.Content,
				Position:        chunk.Position,
				TokenCount:      ingestion.TokenCount(chunk.Content),
				Metadata:        types.JSONB(e.mergeMetadata(chunk.Metadata, req.Metadata)),
				CreatedAt:       time.Now(),
			}

			if err := e.retrievalService.StoreChunk(ctx, chunkRecord, embeddings[i]); err != nil {
				e.logger.Error("Failed to store chunk",
					"chunk_id", chunk.ID,
					"error", err,
				)
			}

			progress <- IngestStream{
				Stage:    "storing",
				Progress: 0.8 + 0.2*float64(i+1)/float64(len(parsedDoc.Chunks)),
				ChunkID:  chunk.ID,
			}
		}

		progress <- IngestStream{
			Stage:    "completed",
			Progress: 1.0,
		}
	}()

	result := &IngestResult{
		DocumentID: "", // Will be populated
		Status:     "processing",
		Duration:   time.Since(start),
	}

	return progress, result, nil
}
