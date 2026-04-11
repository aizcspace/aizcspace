// Package storage provides chat log storage operations for community and support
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

// ChatLogStorage handles chat log and message storage
// Used for: Community chat history, customer service logs, group conversations
type ChatLogStorage struct {
	client *storage.Client
	bucket string
}

// NewChatLogStorage creates a new chat log storage instance
func NewChatLogStorage(client *storage.Client) *ChatLogStorage {
	return &ChatLogStorage{
		client: client,
		bucket: storage.BucketChatLogs,
	}
}

// ChatMessage represents a single chat message
type ChatMessage struct {
	ID          string                 `json:"id"`
	ChannelID   string                 `json:"channel_id"`
	UserID      string                 `json:"user_id"`
	Username    string                 `json:"username"`
	Type        string                 `json:"type"` // text, image, file, voice
	Content     string                 `json:"content"`
	Attachments []Attachment           `json:"attachments,omitempty"`
	ReplyTo     string                 `json:"reply_to,omitempty"`
	Mentions    []string               `json:"mentions,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
	EditedAt    *time.Time             `json:"edited_at,omitempty"`
}

// Attachment represents a file attachment
type Attachment struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Size     int64  `json:"size"`
	URL      string `json:"url"`
	MimeType string `json:"mime_type"`
}

// ChatSession represents a complete chat session
type ChatSession struct {
	ID           string        `json:"id"`
	Type         string        `json:"type"` // direct, group, channel, support
	Name         string        `json:"name,omitempty"`
	Participants []Participant `json:"participants"`
	CreatedAt    time.Time     `json:"created_at"`
	EndedAt      *time.Time    `json:"ended_at,omitempty"`
}

// Participant represents a chat participant
type Participant struct {
	UserID   string    `json:"user_id"`
	Username string    `json:"username"`
	Role     string    `json:"role"` // owner, admin, member
	JoinedAt time.Time `json:"joined_at"`
}

// UploadChatSession uploads a complete chat session
func (s *ChatLogStorage) UploadChatSession(
	ctx context.Context,
	userID, sessionID string,
	session *ChatSession,
	messages []ChatMessage,
) (string, error) {
	date := time.Now().Format("2006-01-02")

	// Create session package
	data := map[string]interface{}{
		"session":   session,
		"messages":  messages,
		"exported_at": time.Now().UTC(),
	}

	subPath := fmt.Sprintf("sessions/%s", date)
	filename := fmt.Sprintf("%s.json", sessionID)
	key := storage.GenerateKey(userID, subPath, filename)

	jsonData, _ := json.MarshalIndent(data, "", "  ")
	if err := s.client.UploadBytes(ctx, s.bucket, key, jsonData, "application/json"); err != nil {
		return "", fmt.Errorf("failed to upload chat session: %w", err)
	}

	return key, nil
}

// UploadMessageBatch uploads a batch of messages
func (s *ChatLogStorage) UploadMessageBatch(
	ctx context.Context,
	userID, channelID string,
	messages []ChatMessage,
) (string, error) {
	date := time.Now().Format("2006-01-02")
	timestamp := time.Now().Unix()

	subPath := fmt.Sprintf("channels/%s/%s", channelID, date)
	filename := fmt.Sprintf("batch_%d.json", timestamp)
	key := storage.GenerateKey(userID, subPath, filename)

	jsonData, _ := json.MarshalIndent(messages, "", "  ")
	if err := s.client.UploadBytes(ctx, s.bucket, key, jsonData, "application/json"); err != nil {
		return "", fmt.Errorf("failed to upload message batch: %w", err)
	}

	return key, nil
}

// UploadAttachment uploads a chat attachment
func (s *ChatLogStorage) UploadAttachment(
	ctx context.Context,
	userID, channelID string,
	filename string,
	data []byte,
	contentType string,
) (string, error) {
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("channels/%s/attachments/%s", channelID, date)
	key := storage.GenerateKey(userID, subPath, filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload attachment: %w", err)
	}

	return key, nil
}

// UploadVoiceMessage uploads a voice message
func (s *ChatLogStorage) UploadVoiceMessage(
	ctx context.Context,
	userID, channelID, messageID string,
	data []byte,
	format string, // mp3, ogg, wav
) (string, error) {
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("channels/%s/voice/%s", channelID, date)
	filename := fmt.Sprintf("%s.%s", messageID, format)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := fmt.Sprintf("audio/%s", format)
	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload voice message: %w", err)
	}

	return key, nil
}

// DownloadChatSession downloads a chat session
func (s *ChatLogStorage) DownloadChatSession(ctx context.Context, userID, key string) ([]byte, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to chat session")
	}

	return s.client.DownloadBytes(ctx, s.bucket, key)
}

// DownloadAttachment downloads an attachment
func (s *ChatLogStorage) DownloadAttachment(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.client.Download(ctx, s.bucket, key)
}

// DeleteChatSession deletes a chat session
func (s *ChatLogStorage) DeleteChatSession(ctx context.Context, userID, key string) error {
	if !storage.ValidateKey(key, userID) {
		return fmt.Errorf("unauthorized: cannot delete other user's chat session")
	}

	return s.client.Delete(ctx, s.bucket, key)
}

// DeleteChannelData deletes all data for a channel
func (s *ChatLogStorage) DeleteChannelData(ctx context.Context, userID, channelID string) error {
	prefix := fmt.Sprintf("%s/channels/%s/", userID, channelID)
	objects, err := s.client.List(ctx, s.bucket, prefix)
	if err != nil {
		return err
	}

	for _, obj := range objects {
		s.client.Delete(ctx, s.bucket, obj.Key)
	}

	return nil
}

// ListUserChatSessions lists all chat sessions for a user
func (s *ChatLogStorage) ListUserChatSessions(ctx context.Context, userID string) ([]minio.ObjectInfo, error) {
	return s.client.ListUserObjects(ctx, "chat-logs", userID)
}

// ListChannelLogs lists all logs for a channel
func (s *ChatLogStorage) ListChannelLogs(ctx context.Context, userID, channelID string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/channels/%s/", userID, channelID)
	return s.client.List(ctx, s.bucket, prefix)
}

// GetChatLogURL generates a presigned URL
func (s *ChatLogStorage) GetChatLogURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	return s.client.GetURL(ctx, s.bucket, key, expiry)
}

// SearchChatByDate searches chat logs by date range
func (s *ChatLogStorage) SearchChatByDate(
	ctx context.Context,
	userID, channelID string,
	startDate, endDate time.Time,
) ([]minio.ObjectInfo, error) {
	var results []minio.ObjectInfo

	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		prefix := fmt.Sprintf("%s/channels/%s/%s/", userID, channelID, dateStr)
		objects, err := s.client.List(ctx, s.bucket, prefix)
		if err != nil {
			continue
		}
		results = append(results, objects...)
	}

	return results, nil
}

// ExportChannelHistory exports complete channel history
func (s *ChatLogStorage) ExportChannelHistory(
	ctx context.Context,
	userID, channelID string,
	startDate, endDate time.Time,
	format string, // json, ndjson, csv
) (string, []byte, error) {
	objects, err := s.SearchChatByDate(ctx, userID, channelID, startDate, endDate)
	if err != nil {
		return "", nil, err
	}

	var allMessages []ChatMessage
	for _, obj := range objects {
		if strings.Contains(obj.Key, "/attachments/") || strings.Contains(obj.Key, "/voice/") {
			continue
		}

		data, err := s.client.DownloadBytes(ctx, s.bucket, obj.Key)
		if err != nil {
			continue
		}

		var messages []ChatMessage
		if err := json.Unmarshal(data, &messages); err != nil {
			// Try as single session
			var session struct {
				Messages []ChatMessage `json:"messages"`
			}
			if err := json.Unmarshal(data, &session); err == nil {
				allMessages = append(allMessages, session.Messages...)
			}
			continue
		}
		allMessages = append(allMessages, messages...)
	}

	// Sort by timestamp
	// (simplified, in production use sort.Slice)

	// Export in requested format
	var exportData []byte
	var filename string
	timestamp := time.Now().Format("20060102_150405")

	switch format {
	case "json":
		exportData, _ = json.MarshalIndent(allMessages, "", "  ")
		filename = fmt.Sprintf("channel_%s_export_%s.json", channelID, timestamp)
	case "ndjson":
		var lines []string
		for _, msg := range allMessages {
			line, _ := json.Marshal(msg)
			lines = append(lines, string(line))
		}
		exportData = []byte(strings.Join(lines, "\n"))
		filename = fmt.Sprintf("channel_%s_export_%s.ndjson", channelID, timestamp)
	default:
		exportData, _ = json.MarshalIndent(allMessages, "", "  ")
		filename = fmt.Sprintf("channel_%s_export_%s.json", channelID, timestamp)
	}

	// Upload export
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("exports/%s", date)
	key := storage.GenerateKey(userID, subPath, filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, exportData, "application/json"); err != nil {
		return "", nil, err
	}

	return key, exportData, nil
}

// ArchiveOldLogs archives logs older than specified date
func (s *ChatLogStorage) ArchiveOldLogs(ctx context.Context, userID string, beforeDate time.Time) error {
	prefix := fmt.Sprintf("%s/", userID)
	objects, err := s.client.List(ctx, s.bucket, prefix)
	if err != nil {
		return err
	}

	for _, obj := range objects {
		if obj.LastModified.Before(beforeDate) {
			// Check if already archived
			if strings.Contains(obj.Key, "/archive/") {
				continue
			}

			// Move to archive
			parts := strings.SplitN(obj.Key, "/", 2)
			if len(parts) < 2 {
				continue
			}

			archiveKey := fmt.Sprintf("%s/archive/%s", parts[0], parts[1])
			if err := s.client.Copy(ctx, s.bucket, obj.Key, s.bucket, archiveKey); err != nil {
				continue
			}
			s.client.Delete(ctx, s.bucket, obj.Key)
		}
	}

	return nil
}

// GetChatStats returns chat statistics
func (s *ChatLogStorage) GetChatStats(ctx context.Context, userID, channelID string) (*ChatStats, error) {
	prefix := fmt.Sprintf("%s/channels/%s/", userID, channelID)
	objects, err := s.client.List(ctx, s.bucket, prefix)
	if err != nil {
		return nil, err
	}

	stats := &ChatStats{
		MessageBatches: 0,
		Attachments:    0,
		VoiceMessages:  0,
	}

	for _, obj := range objects {
		if strings.Contains(obj.Key, "/attachments/") {
			stats.Attachments++
		} else if strings.Contains(obj.Key, "/voice/") {
			stats.VoiceMessages++
		} else if strings.HasSuffix(obj.Key, ".json") {
			stats.MessageBatches++
			stats.TotalSize += obj.Size
		}
	}

	return stats, nil
}

// ChatStats represents chat statistics
type ChatStats struct {
	MessageBatches int   `json:"message_batches"`
	Attachments    int   `json:"attachments"`
	VoiceMessages  int   `json:"voice_messages"`
	TotalSize      int64 `json:"total_size"`
}
