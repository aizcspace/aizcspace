// Package workflow provides client for workflow service integration
package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

// Client wraps workflow service API
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new workflow client
func NewClient() *Client {
	baseURL := getEnv("WORKFLOW_SVC_URL", "http://gaas-workflow-svc.gaas-platform.svc.cluster.local:8080")
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SubmitIngestionTask submits a document ingestion task to workflow service
func (c *Client) SubmitIngestionTask(ctx context.Context, task *IngestionTask) error {
	url := fmt.Sprintf("%s/api/v1/workflows/ingestion/tasks", c.baseURL)

	payload := map[string]interface{}{
		"type": "document-ingestion",
		"payload": map[string]interface{}{
			"document_id":       task.DocumentID,
			"knowledge_base_id": task.KnowledgeBaseID,
			"storage_key":       task.StorageKey,
			"filename":          task.Filename,
			"content_type":      task.ContentType,
			"user_id":           task.UserID,
		},
		"priority": "normal",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to submit task: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("workflow service returned status %d", resp.StatusCode)
	}

	slog.Info("Ingestion task submitted", "document_id", task.DocumentID)
	return nil
}

// IngestionTask represents a document ingestion task
type IngestionTask struct {
	DocumentID      string
	KnowledgeBaseID string
	StorageKey      string
	Filename        string
	ContentType     string
	UserID          string
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
