// Package storage provides agent evolution data storage operations
package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"gaas-platform/backend/pkg/storage"
)

// AgentDataStorage handles agent evolution data storage
// Used for: GEP genes, mutations, memory graphs, capsules, training datasets
type AgentDataStorage struct {
	client *storage.Client
	bucket string
}

// NewAgentDataStorage creates a new agent data storage instance
func NewAgentDataStorage(client *storage.Client) *AgentDataStorage {
	return &AgentDataStorage{
		client: client,
		bucket: storage.BucketAgentData,
	}
}

// ==================== Gene Storage ====================

// UploadGene uploads a gene definition file
func (s *AgentDataStorage) UploadGene(
	ctx context.Context,
	userID, geneID string,
	data []byte,
	isPublic bool,
) (string, error) {
	var subPath string
	if isPublic {
		subPath = "public/genes"
	} else {
		subPath = fmt.Sprintf("users/%s/genes", userID)
	}
	filename := fmt.Sprintf("%s.json", geneID)
	key := storage.GenerateKey("agent-data", subPath, filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, "application/json"); err != nil {
		return "", fmt.Errorf("failed to upload gene: %w", err)
	}

	return key, nil
}

// DownloadGene downloads a gene definition
func (s *AgentDataStorage) DownloadGene(ctx context.Context, key string) ([]byte, error) {
	return s.client.DownloadBytes(ctx, s.bucket, key)
}

// ListGenes lists all genes for a user
func (s *AgentDataStorage) ListGenes(ctx context.Context, userID string, includePublic bool) ([]minio.ObjectInfo, error) {
	var results []minio.ObjectInfo

	// User genes
	userPrefix := fmt.Sprintf("agent-data/users/%s/genes/", userID)
	userGenes, err := s.client.List(ctx, s.bucket, userPrefix)
	if err == nil {
		results = append(results, userGenes...)
	}

	// Public genes
	if includePublic {
		publicGenes, err := s.client.List(ctx, s.bucket, "agent-data/public/genes/")
		if err == nil {
			results = append(results, publicGenes...)
		}
	}

	return results, nil
}

// ==================== Mutation Storage ====================

// MutationData represents mutation data
type MutationData struct {
	ID              string                 `json:"id"`
	AgentID         string                 `json:"agent_id"`
	UserID          string                 `json:"user_id"`
	Category        string                 `json:"category"` // repair, optimize, innovate
	GeneID          string                 `json:"gene_id,omitempty"`
	Prompt          string                 `json:"prompt"`
	Status          string                 `json:"status"`
	TriggerSignals  []string               `json:"trigger_signals"`
	Result          map[string]interface{} `json:"result,omitempty"`
	Error           string                 `json:"error,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
	ExecutedAt      *time.Time             `json:"executed_at,omitempty"`
	CompletedAt     *time.Time             `json:"completed_at,omitempty"`
}

// UploadMutation uploads mutation data
func (s *AgentDataStorage) UploadMutation(
	ctx context.Context,
	userID, agentID string,
	data *MutationData,
) (string, error) {
	date := time.Now().Format("2006-01")
	subPath := fmt.Sprintf("users/%s/agents/%s/mutations/%s", userID, agentID, date)
	filename := fmt.Sprintf("%s.json", data.ID)
	key := storage.GenerateKey("agent-data", subPath, filename)

	jsonData, _ := json.MarshalIndent(data, "", "  ")
	if err := s.client.UploadBytes(ctx, s.bucket, key, jsonData, "application/json"); err != nil {
		return "", fmt.Errorf("failed to upload mutation: %w", err)
	}

	return key, nil
}

// DownloadMutation downloads mutation data
func (s *AgentDataStorage) DownloadMutation(ctx context.Context, key string) (*MutationData, error) {
	data, err := s.client.DownloadBytes(ctx, s.bucket, key)
	if err != nil {
		return nil, err
	}

	var mutation MutationData
	if err := json.Unmarshal(data, &mutation); err != nil {
		return nil, err
	}

	return &mutation, nil
}

// ==================== Capsule Storage ====================

// CapsuleData represents a solidified capsule
type CapsuleData struct {
	ID                  string                 `json:"id"`
	Name                string                 `json:"name"`
	Description         string                 `json:"description"`
	Category            string                 `json:"category"`
	UserID              string                 `json:"user_id"`
	AgentID             string                 `json:"agent_id,omitempty"`
	SourceGeneID        string                 `json:"source_gene_id"`
	GeneSnapshot        map[string]interface{} `json:"gene_snapshot"`
	ValidationEvidence  map[string]interface{} `json:"validation_evidence"`
	SuccessRate         float64                `json:"success_rate"`
	IsPublic            bool                   `json:"is_public"`
	Downloads           int                    `json:"downloads"`
	ApplyCount          int                    `json:"apply_count"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

// UploadCapsule uploads a capsule
func (s *AgentDataStorage) UploadCapsule(
	ctx context.Context,
	userID string,
	data *CapsuleData,
) (string, error) {
	var subPath string
	if data.IsPublic {
		subPath = "public/capsules"
	} else {
		subPath = fmt.Sprintf("users/%s/capsules", userID)
	}
	filename := fmt.Sprintf("%s.json", data.ID)
	key := storage.GenerateKey("agent-data", subPath, filename)

	jsonData, _ := json.MarshalIndent(data, "", "  ")
	if err := s.client.UploadBytes(ctx, s.bucket, key, jsonData, "application/json"); err != nil {
		return "", fmt.Errorf("failed to upload capsule: %w", err)
	}

	return key, nil
}

// DownloadCapsule downloads a capsule
func (s *AgentDataStorage) DownloadCapsule(ctx context.Context, key string) (*CapsuleData, error) {
	data, err := s.client.DownloadBytes(ctx, s.bucket, key)
	if err != nil {
		return nil, err
	}

	var capsule CapsuleData
	if err := json.Unmarshal(data, &capsule); err != nil {
		return nil, err
	}

	return &capsule, nil
}

// ListCapsules lists capsules
func (s *AgentDataStorage) ListCapsules(ctx context.Context, userID string, includePublic bool) ([]minio.ObjectInfo, error) {
	var results []minio.ObjectInfo

	userPrefix := fmt.Sprintf("agent-data/users/%s/capsules/", userID)
	userCapsules, err := s.client.List(ctx, s.bucket, userPrefix)
	if err == nil {
		results = append(results, userCapsules...)
	}

	if includePublic {
		publicCapsules, err := s.client.List(ctx, s.bucket, "agent-data/public/capsules/")
		if err == nil {
			results = append(results, publicCapsules...)
		}
	}

	return results, nil
}

// ==================== Memory Graph Storage ====================

// MemoryNodeData represents a memory graph node
type MemoryNodeData struct {
	ID              string                 `json:"id"`
	AgentID         string                 `json:"agent_id"`
	UserID          string                 `json:"user_id"`
	SignalSummary   string                 `json:"signal_summary"`
	GeneID          string                 `json:"gene_id,omitempty"`
	Category        string                 `json:"category"`
	Outcome         string                 `json:"outcome"` // success, failure, partial
	ScoreDelta      float64                `json:"score_delta"`
	Details         map[string]interface{} `json:"details"`
	EnvFingerprint  string                 `json:"env_fingerprint"`
	Embedding       []float32              `json:"embedding,omitempty"`
	Weight          float64                `json:"weight"`
	CreatedAt       time.Time              `json:"created_at"`
}

// UploadMemoryNode uploads a memory node
func (s *AgentDataStorage) UploadMemoryNode(
	ctx context.Context,
	userID, agentID string,
	data *MemoryNodeData,
) (string, error) {
	date := time.Now().Format("2006-01")
	subPath := fmt.Sprintf("users/%s/agents/%s/memory/%s", userID, agentID, date)
	filename := fmt.Sprintf("%s.json", data.ID)
	key := storage.GenerateKey("agent-data", subPath, filename)

	jsonData, _ := json.MarshalIndent(data, "", "  ")
	if err := s.client.UploadBytes(ctx, s.bucket, key, jsonData, "application/json"); err != nil {
		return "", fmt.Errorf("failed to upload memory node: %w", err)
	}

	return key, nil
}

// ListMemoryNodes lists memory nodes for an agent
func (s *AgentDataStorage) ListMemoryNodes(ctx context.Context, userID, agentID string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("agent-data/users/%s/agents/%s/memory/", userID, agentID)
	return s.client.List(ctx, s.bucket, prefix)
}

// ==================== Training Dataset Storage ====================

// UploadTrainingDataset uploads a training dataset for RL
func (s *AgentDataStorage) UploadTrainingDataset(
	ctx context.Context,
	userID, agentID, datasetID string,
	data []byte,
	format string, // json, parquet, csv
) (string, error) {
	subPath := fmt.Sprintf("users/%s/agents/%s/training-data", userID, agentID)
	filename := fmt.Sprintf("%s.%s", datasetID, format)
	key := storage.GenerateKey("agent-data", subPath, filename)

	contentType := "application/octet-stream"
	switch format {
	case "json":
		contentType = "application/json"
	case "csv":
		contentType = "text/csv"
	case "parquet":
		contentType = "application/octet-stream"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload training dataset: %w", err)
	}

	return key, nil
}

// DownloadTrainingDataset downloads a training dataset
func (s *AgentDataStorage) DownloadTrainingDataset(ctx context.Context, key string) ([]byte, error) {
	return s.client.DownloadBytes(ctx, s.bucket, key)
}

// ==================== Reflection Report Storage ====================

// ReflectionReportData represents a reflection report
type ReflectionReportData struct {
	ID                  string    `json:"id"`
	AgentID             string    `json:"agent_id"`
	UserID              string    `json:"user_id"`
	PeriodStart         time.Time `json:"period_start"`
	PeriodEnd           time.Time `json:"period_end"`
	TotalMutations      int       `json:"total_mutations"`
	SuccessCount        int       `json:"success_count"`
	FailureCount        int       `json:"failure_count"`
	SuccessRate         float64   `json:"success_rate"`
	AvgScoreDelta       float64   `json:"avg_score_delta"`
	TopSignalTypes      []string  `json:"top_signal_types"`
	TopGeneIDs          []string  `json:"top_gene_ids"`
	Suggestions         []string  `json:"suggestions"`
	RecommendedStrategy string    `json:"recommended_strategy"`
	CreatedAt           time.Time `json:"created_at"`
}

// UploadReflectionReport uploads a reflection report
func (s *AgentDataStorage) UploadReflectionReport(
	ctx context.Context,
	userID, agentID string,
	data *ReflectionReportData,
) (string, error) {
	date := time.Now().Format("2006-01")
	subPath := fmt.Sprintf("users/%s/agents/%s/reflections/%s", userID, agentID, date)
	filename := fmt.Sprintf("%s.json", data.ID)
	key := storage.GenerateKey("agent-data", subPath, filename)

	jsonData, _ := json.MarshalIndent(data, "", "  ")
	if err := s.client.UploadBytes(ctx, s.bucket, key, jsonData, "application/json"); err != nil {
		return "", fmt.Errorf("failed to upload reflection report: %w", err)
	}

	return key, nil
}

// ==================== General Operations ====================

// GetDataURL generates a presigned URL
func (s *AgentDataStorage) GetDataURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	return s.client.GetURL(ctx, s.bucket, key, expiry)
}

// DeleteData deletes data by key
func (s *AgentDataStorage) DeleteData(ctx context.Context, key string) error {
	return s.client.Delete(ctx, s.bucket, key)
}

// Stat gets object info
func (s *AgentDataStorage) Stat(ctx context.Context, key string) (minio.ObjectInfo, error) {
	return s.client.Stat(ctx, s.bucket, key)
}

// Copy copies data between keys
func (s *AgentDataStorage) Copy(ctx context.Context, srcKey, dstKey string) error {
	return s.client.Copy(ctx, s.bucket, srcKey, s.bucket, dstKey)
}

// ExportAgentData exports all data for an agent
func (s *AgentDataStorage) ExportAgentData(ctx context.Context, userID, agentID string) (map[string][]string, error) {
	basePath := fmt.Sprintf("agent-data/users/%s/agents/%s/", userID, agentID)

	result := map[string][]string{
		"mutations":  {},
		"memory":     {},
		"training":   {},
		"reflections": {},
	}

	objects, err := s.client.List(ctx, s.bucket, basePath)
	if err != nil {
		return nil, err
	}

	for _, obj := range objects {
		relPath := obj.Key[len(basePath):]
		if len(relPath) == 0 {
			continue
		}

		parts := splitPath(relPath)
		if len(parts) > 0 {
			category := parts[0]
			if _, ok := result[category]; ok {
				result[category] = append(result[category], obj.Key)
			}
		}
	}

	return result, nil
}

func splitPath(path string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			if i > start {
				parts = append(parts, path[start:i])
			}
			start = i + 1
		}
	}
	if start < len(path) {
		parts = append(parts, path[start:])
	}
	return parts
}
