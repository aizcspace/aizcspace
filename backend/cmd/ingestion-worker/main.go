// GAAS Platform Ingestion Worker
// 处理文档解析、Embedding生成、向量存储
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	ragingestion "gaas-platform/backend/internal/rag/ingestion"
	"gaas-platform/backend/internal/rag/ingestion/parsers"
	knowledgeservice "gaas-platform/backend/internal/knowledge/service"
)

// TaskPayload represents a document processing task
type TaskPayload struct {
	DocumentID      string `json:"document_id"`
	KnowledgeBaseID string `json:"knowledge_base_id"`
	StorageKey      string `json:"storage_key"`
	Filename        string `json:"filename"`
	ContentType     string `json:"content_type"`
	UserID          string `json:"user_id"`
}

// ProcessingResult represents the processing result
type ProcessingResult struct {
	DocumentID string `json:"document_id"`
	Status     string `json:"status"` // success, failed
	Chunks     int    `json:"chunks"`
	Error      string `json:"error,omitempty"`
}

// IngestionWorker processes documents
type IngestionWorker struct {
	id              string
	parserRegistry  *ragingestion.ParserRegistry
	embeddingSvc    *knowledgeservice.SimpleEmbeddingService
	weaviateClient  *knowledgeservice.WeaviateClient
	minioClient     *MinioClient
	workflowClient  *WorkflowClient
}

// NewIngestionWorker creates a new worker
func NewIngestionWorker(id string) (*IngestionWorker, error) {
	// Initialize parser registry with advanced parsers
	pdfParser := parsers.NewPDFParser()
	wordParser := parsers.NewWordParser()
	registry := ragingestion.NewParserRegistryWithAdvancedParsers(pdfParser, wordParser)

	// Initialize embedding service (LiteLLM BGE-M3)
	embeddingSvc := knowledgeservice.NewLiteLLMEmbeddingService()

	// Initialize Weaviate client
	weaviateHost := getEnv("WEAVIATE_HOST", "10.54.0.17:8080")
	weaviateScheme := getEnv("WEAVIATE_SCHEME", "http")
	weaviateClient, err := knowledgeservice.NewWeaviateClient(weaviateScheme, weaviateHost)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Weaviate: %w", err)
	}

	// Initialize MinIO client for file storage
	minioClient, err := NewMinioClient()
	if err != nil {
		slog.Warn("MinIO not available, will use direct storage", "error", err)
		minioClient = nil
	}

	// Initialize workflow client for task consumption
	workflowClient, err := NewWorkflowClient()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to workflow service: %w", err)
	}

	return &IngestionWorker{
		id:             id,
		parserRegistry: registry,
		embeddingSvc:   embeddingSvc,
		weaviateClient: weaviateClient,
		minioClient:    minioClient,
		workflowClient: workflowClient,
	}, nil
}

// Start starts the worker
func (w *IngestionWorker) Start(ctx context.Context) error {
	slog.Info("Starting ingestion worker", "worker_id", w.id)

	// Start consuming tasks
	taskChan, err := w.workflowClient.ConsumeTasks(ctx, "document-ingestion")
	if err != nil {
		return fmt.Errorf("failed to start task consumer: %w", err)
	}

	// Process tasks
	for {
		select {
		case <-ctx.Done():
			slog.Info("Worker shutting down", "worker_id", w.id)
			return nil
		case task := <-taskChan:
			if err := w.processTask(ctx, task); err != nil {
				slog.Error("Failed to process task", "error", err, "task_id", task.ID)
			}
		}
	}
}

// processTask processes a single document task
func (w *IngestionWorker) processTask(ctx context.Context, task *Task) error {
	startTime := time.Now()
	slog.Info("Processing document", "task_id", task.ID, "document_id", task.Payload.DocumentID)

	// Validate user_id
	if task.Payload.UserID == "" {
		slog.Error("Task missing user_id, rejecting", "task_id", task.ID)
		w.reportResult(ctx, task, ProcessingResult{
			DocumentID: task.Payload.DocumentID,
			Status:     "failed",
			Error:      "task missing user_id",
		})
		return fmt.Errorf("task %s missing user_id", task.ID)
	}

	slog.Info("Task user_id validated", "task_id", task.ID, "user_id", task.Payload.UserID)

	// 1. Download document from storage with user isolation
	content, err := w.downloadDocument(ctx, task.Payload.UserID, task.Payload.StorageKey)
	if err != nil {
		w.reportResult(ctx, task, ProcessingResult{
			DocumentID: task.Payload.DocumentID,
			Status:     "failed",
			Error:      fmt.Sprintf("download failed: %v", err),
		})
		return err
	}

	// 2. Parse document
	parser, err := w.parserRegistry.GetParser(task.Payload.Filename)
	if err != nil {
		w.reportResult(ctx, task, ProcessingResult{
			DocumentID: task.Payload.DocumentID,
			Status:     "failed",
			Error:      fmt.Sprintf("no parser found: %v", err),
		})
		return err
	}

	parsedDoc, err := parser.Parse(ctx, content, task.Payload.Filename)
	if err != nil {
		w.reportResult(ctx, task, ProcessingResult{
			DocumentID: task.Payload.DocumentID,
			Status:     "failed",
			Error:      fmt.Sprintf("parse failed: %v", err),
		})
		return err
	}

	// 3. Generate embeddings for chunks
	chunks := make([]*knowledgeservice.ChunkVector, 0, len(parsedDoc.Chunks))
	for _, chunk := range parsedDoc.Chunks {
		// Generate embedding
		embedding, err := w.embeddingSvc.GenerateEmbedding(ctx, chunk.Content)
		if err != nil {
			slog.Warn("Failed to generate embedding", "error", err, "chunk_id", chunk.ID)
			continue
		}

		chunks = append(chunks, &knowledgeservice.ChunkVector{
			ChunkID:         chunk.ID,
			DocumentID:      task.Payload.DocumentID,
			KnowledgeBaseID: task.Payload.KnowledgeBaseID,
			UserID:          task.Payload.UserID,
			Content:         chunk.Content,
			Vector:          embedding,
			Metadata: map[string]interface{}{
				"position": chunk.Position,
				"title":    parsedDoc.Title,
			},
		})
	}

	// 4. Store vectors in Weaviate
	if len(chunks) > 0 {
		if err := w.weaviateClient.StoreChunks(ctx, chunks); err != nil {
			w.reportResult(ctx, task, ProcessingResult{
				DocumentID: task.Payload.DocumentID,
				Status:     "failed",
				Error:      fmt.Sprintf("vector storage failed: %v", err),
			})
			return err
		}
	}

	// 5. Report success
	duration := time.Since(startTime)
	slog.Info("Document processed successfully",
		"task_id", task.ID,
		"document_id", task.Payload.DocumentID,
		"chunks", len(chunks),
		"duration_ms", duration.Milliseconds(),
	)

	return w.reportResult(ctx, task, ProcessingResult{
		DocumentID: task.Payload.DocumentID,
		Status:     "success",
		Chunks:     len(chunks),
	})
}

// downloadDocument downloads document from storage with user isolation
func (w *IngestionWorker) downloadDocument(ctx context.Context, userID, storageKey string) ([]byte, error) {
	if userID == "" {
		return nil, fmt.Errorf("user_id is required for document access")
	}

	// Validate that the storage key belongs to the user
	if !strings.HasPrefix(storageKey, fmt.Sprintf("users/%s/", userID)) {
		slog.Error("Unauthorized access attempt",
			"user_id", userID,
			"storage_key", storageKey,
		)
		return nil, fmt.Errorf("unauthorized: cannot access document from another user")
	}

	if w.minioClient != nil {
		return w.minioClient.Download(ctx, storageKey)
	}
	// Fallback: return empty content (for testing)
	return nil, fmt.Errorf("storage not configured")
}

// reportResult reports processing result back to workflow service
func (w *IngestionWorker) reportResult(ctx context.Context, task *Task, result ProcessingResult) error {
	return w.workflowClient.CompleteTask(ctx, task.ID, result)
}

// Task represents a workflow task
type Task struct {
	ID      string      `json:"id"`
	Type    string      `json:"type"`
	Payload TaskPayload `json:"payload"`
}

// MinioClient wraps MinIO operations with user isolation
type MinioClient struct {
	client *minio.Client
	bucket string
}

// NewMinioClient creates a new MinIO client
func NewMinioClient() (*MinioClient, error) {
	endpoint := getEnv("MINIO_ENDPOINT", "minio.tenant-ns.svc.cluster.local:80")
	accessKey := getEnv("MINIO_ACCESS_KEY", "")
	secretKey := getEnv("MINIO_SECRET_KEY", "")
	bucket := getEnv("MINIO_BUCKET", "worker")
	useSSL := getEnv("MINIO_USE_SSL", "false") == "true"

	if accessKey == "" || secretKey == "" {
		return nil, fmt.Errorf("MINIO_ACCESS_KEY and MINIO_SECRET_KEY must be set")
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	// Check if bucket exists, create if not
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		slog.Info("Creating MinIO bucket", "bucket", bucket)
		err = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	slog.Info("MinIO client initialized", "endpoint", endpoint, "bucket", bucket)
	return &MinioClient{
		client: client,
		bucket: bucket,
	}, nil
}

// GenerateStorageKey generates a user-isolated storage key
// Format: users/{userID}/documents/{docID}/{sanitizedFilename}
func GenerateStorageKey(userID, docID, filename string) string {
	// Sanitize filename to prevent path traversal
	safeFilename := filepath.Base(filename)
	// Remove any potentially dangerous characters
	safeFilename = strings.ReplaceAll(safeFilename, "..", "_")
	safeFilename = strings.ReplaceAll(safeFilename, "/", "_")

	return fmt.Sprintf("users/%s/documents/%s/%s", userID, docID, safeFilename)
}

// ValidateStorageKey checks if a storage key belongs to the given user
func ValidateStorageKey(storageKey, userID string) bool {
	expectedPrefix := fmt.Sprintf("users/%s/", userID)
	return strings.HasPrefix(storageKey, expectedPrefix)
}

// Download downloads a file from MinIO
func (c *MinioClient) Download(ctx context.Context, key string) ([]byte, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("MinIO client not initialized")
	}

	obj, err := c.client.GetObject(ctx, c.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get object: %w", err)
	}
	defer obj.Close()

	stat, err := obj.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to stat object: %w", err)
	}

	data := make([]byte, stat.Size)
	_, err = obj.Read(data)
	if err != nil {
		return nil, fmt.Errorf("failed to read object: %w", err)
	}

	return data, nil
}

// UploadDocument uploads a document with user isolation
// Returns the storage key used for the upload
func (c *MinioClient) UploadDocument(ctx context.Context, userID, docID string, filename string, data []byte, contentType string) (string, error) {
	if c == nil || c.client == nil {
		return "", fmt.Errorf("MinIO client not initialized")
	}

	if userID == "" || docID == "" {
		return "", fmt.Errorf("userID and docID are required")
	}

	// Generate user-isolated storage key
	storageKey := GenerateStorageKey(userID, docID, filename)

	// Ensure the parent directory path exists (MinIO doesn't need explicit directory creation,
	// but we log it for clarity)
	slog.Info("Uploading document",
		"user_id", userID,
		"doc_id", docID,
		"storage_key", storageKey,
		"size", len(data),
	)

	_, err := c.client.PutObject(ctx, c.bucket, storageKey, bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return "", fmt.Errorf("failed to upload document: %w", err)
	}

	return storageKey, nil
}

// DeleteDocument deletes a document with user validation
func (c *MinioClient) DeleteDocument(ctx context.Context, userID, storageKey string) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("MinIO client not initialized")
	}

	if userID == "" {
		return fmt.Errorf("userID is required")
	}

	// Validate ownership
	if !ValidateStorageKey(storageKey, userID) {
		return fmt.Errorf("unauthorized: cannot delete document from another user")
	}

	err := c.client.RemoveObject(ctx, c.bucket, storageKey, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	slog.Info("Document deleted", "user_id", userID, "storage_key", storageKey)
	return nil
}

// ListUserDocuments lists all documents for a specific user
func (c *MinioClient) ListUserDocuments(ctx context.Context, userID string) ([]string, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("MinIO client not initialized")
	}

	prefix := fmt.Sprintf("users/%s/documents/", userID)
	var keys []string

	objectCh := c.client.ListObjects(ctx, c.bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	for object := range objectCh {
		if object.Err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", object.Err)
		}
		keys = append(keys, object.Key)
	}

	return keys, nil
}

// WorkflowClient wraps workflow service client
type WorkflowClient struct {
	baseURL    string
	httpClient *http.Client
	workerID   string
}

// NewWorkflowClient creates a new workflow client
func NewWorkflowClient() (*WorkflowClient, error) {
	baseURL := getEnv("WORKFLOW_SVC_URL", "http://gaas-workflow-svc.gaas-platform.svc.cluster.local:8080")
	workerID := getEnv("WORKER_ID", "ingestion-worker-1")
	return &WorkflowClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		workerID: workerID,
	}, nil
}

// ConsumeTask starts consuming tasks from the workflow service
func (c *WorkflowClient) ConsumeTasks(ctx context.Context, taskType string) (<-chan *Task, error) {
	taskChan := make(chan *Task, 10)

	// Start a goroutine to poll for tasks
	go func() {
		defer close(taskChan)
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				task, err := c.pollTask(ctx, taskType)
				if err != nil {
					slog.Debug("Failed to poll task", "error", err)
					continue
				}
				if task != nil {
					select {
					case taskChan <- task:
						slog.Info("Received task", "task_id", task.ID, "type", task.Type)
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()

	return taskChan, nil
}

// pollTask polls for a new task from the workflow service
// 修复：实现真正的HTTP调用
func (c *WorkflowClient) pollTask(ctx context.Context, taskType string) (*Task, error) {
	url := fmt.Sprintf("%s/api/v1/workers/%s/tasks/poll", c.baseURL, c.workerID)

	reqBody := map[string]string{
		"task_type": taskType,
		"worker_id": c.workerID,
	}
	body, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 如果返回204，表示没有可用任务
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var task Task
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &task, nil
}

// CompleteTask reports task completion to the workflow service
// 修复：实现真正的HTTP调用
func (c *WorkflowClient) CompleteTask(ctx context.Context, taskID string, result ProcessingResult) error {
	url := fmt.Sprintf("%s/api/v1/tasks/%s/complete", c.baseURL, taskID)

	reqBody := map[string]interface{}{
		"task_id": taskID,
		"result":  result,
		"worker_id": c.workerID,
	}
	body, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	slog.Info("Task completed reported", "task_id", taskID, "status", result.Status)
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// Initialize structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Create worker
	workerID := getEnv("WORKER_ID", "ingestion-worker-1")
	worker, err := NewIngestionWorker(workerID)
	if err != nil {
		log.Fatalf("Failed to create worker: %v", err)
	}

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		slog.Info("Received shutdown signal")
		cancel()
	}()

	// Start worker
	if err := worker.Start(ctx); err != nil {
		log.Fatalf("Worker error: %v", err)
	}
}
