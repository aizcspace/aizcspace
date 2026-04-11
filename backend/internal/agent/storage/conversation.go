// Package storage provides agent conversation storage operations
package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"gaas-platform/backend/pkg/storage"
)

// ConversationStorage handles agent conversation storage
// Used for: AI training data, conversation history, feedback collection
type ConversationStorage struct {
	client *storage.Client
	bucket string
}

// NewConversationStorage creates a new conversation storage instance
func NewConversationStorage(client *storage.Client) *ConversationStorage {
	return &ConversationStorage{
		client: client,
		bucket: storage.BucketAgentConv,
	}
}

// ConversationUploadRequest represents a conversation upload request
type ConversationUploadRequest struct {
	UserID        string
	AgentID       string
	ConversationID string
	Data          []byte
	ContentType   string
}

// ConversationMetadata represents conversation metadata
type ConversationMetadata struct {
	ConversationID string            `json:"conversation_id"`
	UserID         string            `json:"user_id"`
	AgentID        string            `json:"agent_id"`
	StartTime      time.Time         `json:"start_time"`
	EndTime        time.Time         `json:"end_time"`
	MessageCount   int               `json:"message_count"`
	TokensUsed     int64             `json:"tokens_used"`
	Model          string            `json:"model"`
	Tags           []string          `json:"tags,omitempty"`
	Rating         int               `json:"rating,omitempty"` // User rating 1-5
	Feedback       string            `json:"feedback,omitempty"`
	Outcome        string            `json:"outcome"` // success, failure, partial
	ScoreDelta     float64           `json:"score_delta,omitempty"`
	Extra          map[string]interface{} `json:"extra,omitempty"`
}

// UploadConversation uploads a complete conversation
func (s *ConversationStorage) UploadConversation(ctx context.Context, req *ConversationUploadRequest) (string, error) {
	// Path: {userID}/agents/{agentID}/conversations/{date}/{conversationID}.json
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("agents/%s/conversations/%s", req.AgentID, date)
	filename := fmt.Sprintf("%s.json", req.ConversationID)
	key := storage.GenerateKey(req.UserID, subPath, filename)

	contentType := req.ContentType
	if contentType == "" {
		contentType = "application/json"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, req.Data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload conversation: %w", err)
	}

	return key, nil
}

// UploadConversationWithMetadata uploads conversation with separate metadata
func (s *ConversationStorage) UploadConversationWithMetadata(
	ctx context.Context,
	userID, agentID, conversationID string,
	messages []byte,
	metadata *ConversationMetadata,
) (string, string, error) {
	date := time.Now().Format("2006-01-02")
	basePath := fmt.Sprintf("agents/%s/conversations/%s", agentID, date)

	// Upload conversation data
	convKey := storage.GenerateKey(userID, basePath, conversationID+".json")
	if err := s.client.UploadBytes(ctx, s.bucket, convKey, messages, "application/json"); err != nil {
		return "", "", fmt.Errorf("failed to upload conversation: %w", err)
	}

	// Upload metadata
	metaKey := storage.GenerateKey(userID, basePath, conversationID+".meta.json")
	metaData, _ := json.Marshal(metadata)
	if err := s.client.UploadBytes(ctx, s.bucket, metaKey, metaData, "application/json"); err != nil {
		return convKey, "", fmt.Errorf("failed to upload metadata: %w", err)
	}

	return convKey, metaKey, nil
}

// UploadFeedback uploads user feedback for a conversation
func (s *ConversationStorage) UploadFeedback(
	ctx context.Context,
	userID, agentID, conversationID string,
	rating int,
	feedback string,
	extra map[string]interface{},
) error {
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("agents/%s/feedback/%s", agentID, date)
	filename := fmt.Sprintf("%s.json", conversationID)
	key := storage.GenerateKey(userID, subPath, filename)

	data := map[string]interface{}{
		"conversation_id": conversationID,
		"user_id":         userID,
		"agent_id":        agentID,
		"rating":          rating,
		"feedback":        feedback,
		"timestamp":       time.Now().UTC(),
		"extra":           extra,
	}

	jsonData, _ := json.Marshal(data)
	return s.client.UploadBytes(ctx, s.bucket, key, jsonData, "application/json")
}

// DownloadConversation downloads a conversation
func (s *ConversationStorage) DownloadConversation(ctx context.Context, userID, key string) (io.ReadCloser, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to conversation")
	}

	return s.client.Download(ctx, s.bucket, key)
}

// DownloadConversationBytes downloads conversation as bytes
func (s *ConversationStorage) DownloadConversationBytes(ctx context.Context, userID, key string) ([]byte, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to conversation")
	}

	return s.client.DownloadBytes(ctx, s.bucket, key)
}

// GetConversationMetadata retrieves conversation metadata
func (s *ConversationStorage) GetConversationMetadata(ctx context.Context, userID, key string) (*ConversationMetadata, error) {
	// Convert conversation key to metadata key
	metaKey := strings.Replace(key, ".json", ".meta.json", 1)

	data, err := s.client.DownloadBytes(ctx, s.bucket, metaKey)
	if err != nil {
		return nil, fmt.Errorf("failed to download metadata: %w", err)
	}

	var metadata ConversationMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	return &metadata, nil
}

// DeleteConversation deletes a conversation and its metadata
func (s *ConversationStorage) DeleteConversation(ctx context.Context, userID, key string) error {
	if !storage.ValidateKey(key, userID) {
		return fmt.Errorf("unauthorized: cannot delete other user's conversation")
	}

	// Delete conversation
	if err := s.client.Delete(ctx, s.bucket, key); err != nil {
		return err
	}

	// Delete metadata if exists
	metaKey := strings.Replace(key, ".json", ".meta.json", 1)
	s.client.Delete(ctx, s.bucket, metaKey) // Ignore error

	return nil
}

// ListUserConversations lists all conversations for a user
func (s *ConversationStorage) ListUserConversations(ctx context.Context, userID string) ([]minio.ObjectInfo, error) {
	return s.client.ListUserObjects(ctx, "agent-conv", userID)
}

// ListAgentConversations lists all conversations for an agent
func (s *ConversationStorage) ListAgentConversations(ctx context.Context, userID, agentID string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/agents/%s/", userID, agentID)
	return s.client.List(ctx, s.bucket, prefix)
}

// ListConversationsByDate lists conversations for a specific date
func (s *ConversationStorage) ListConversationsByDate(ctx context.Context, userID, agentID, date string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/agents/%s/conversations/%s/", userID, agentID, date)
	return s.client.List(ctx, s.bucket, prefix)
}

// GetConversationURL generates a presigned URL for conversation access
func (s *ConversationStorage) GetConversationURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	return s.client.GetURL(ctx, s.bucket, key, expiry)
}

// ExportForTraining exports conversations for RL training
func (s *ConversationStorage) ExportForTraining(
	ctx context.Context,
	userID, agentID string,
	startDate, endDate time.Time,
	minRating int,
) ([]TrainingSample, error) {
	// List all conversations in date range
	var samples []TrainingSample

	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		objects, err := s.ListConversationsByDate(ctx, userID, agentID, dateStr)
		if err != nil {
			continue
		}

		for _, obj := range objects {
			// Skip metadata files
			if strings.Contains(obj.Key, ".meta.json") {
				continue
			}

			// Get metadata
			meta, err := s.GetConversationMetadata(ctx, userID, obj.Key)
			if err != nil {
				continue
			}

			// Filter by rating
			if minRating > 0 && meta.Rating < minRating {
				continue
			}

			samples = append(samples, TrainingSample{
				Key:      obj.Key,
				Metadata: meta,
			})
		}
	}

	return samples, nil
}

// TrainingSample represents a training data sample
type TrainingSample struct {
	Key      string                `json:"key"`
	Metadata *ConversationMetadata `json:"metadata"`
}

// ArchiveOldConversations archives conversations older than the specified date
func (s *ConversationStorage) ArchiveOldConversations(ctx context.Context, userID string, beforeDate time.Time) error {
	prefix := fmt.Sprintf("%s/", userID)
	objects, err := s.client.List(ctx, s.bucket, prefix)
	if err != nil {
		return err
	}

	for _, obj := range objects {
		if obj.LastModified.Before(beforeDate) {
			archiveKey := fmt.Sprintf("%s/archive/%s", userID, obj.Key[len(userID)+1:])
			if err := s.client.Copy(ctx, s.bucket, obj.Key, s.bucket, archiveKey); err != nil {
				continue
			}
			s.client.Delete(ctx, s.bucket, obj.Key)
		}
	}

	return nil
}

// GetConversationStats returns conversation statistics
func (s *ConversationStorage) GetConversationStats(ctx context.Context, userID, agentID string) (*ConvStats, error) {
	objects, err := s.ListAgentConversations(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}

	stats := &ConvStats{
		TotalConversations: 0,
		TotalTokens:        0,
		Ratings:            make(map[int]int),
	}

	for _, obj := range objects {
		if strings.Contains(obj.Key, ".meta.json") {
			continue
		}

		stats.TotalConversations++

		meta, err := s.GetConversationMetadata(ctx, userID, obj.Key)
		if err != nil {
			continue
		}

		stats.TotalTokens += meta.TokensUsed
		if meta.Rating > 0 {
			stats.Ratings[meta.Rating]++
		}

		switch meta.Outcome {
		case "success":
			stats.SuccessCount++
		case "failure":
			stats.FailureCount++
		case "partial":
			stats.PartialCount++
		}
	}

	return stats, nil
}

// ConvStats represents conversation statistics
type ConvStats struct {
	TotalConversations int            `json:"total_conversations"`
	TotalTokens        int64          `json:"total_tokens"`
	SuccessCount       int            `json:"success_count"`
	FailureCount       int            `json:"failure_count"`
	PartialCount       int            `json:"partial_count"`
	Ratings            map[int]int    `json:"ratings"`
}
