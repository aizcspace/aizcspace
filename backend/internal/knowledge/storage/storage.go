// Package storage provides knowledge base document storage
package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"gaas-platform/backend/pkg/storage"
)

// DocumentStorage handles document storage operations
type DocumentStorage struct {
	client *storage.Client
	bucket string
}

// NewDocumentStorage creates a new document storage instance
func NewDocumentStorage(client *storage.Client) *DocumentStorage {
	return &DocumentStorage{
		client: client,
		bucket: storage.BucketDocuments,
	}
}

// DocumentUploadRequest represents a document upload request
type DocumentUploadRequest struct {
	UserID       string
	KnowledgeBaseID string
	DocumentID   string
	Filename     string
	Reader       io.Reader
	Size         int64
	ContentType  string
}

// UploadDocument uploads a document
func (s *DocumentStorage) UploadDocument(ctx context.Context, req *DocumentUploadRequest) (string, error) {
	// Path: {userID}/{kbID}/{docID}/{filename}
	subPath := fmt.Sprintf("%s/%s", req.KnowledgeBaseID, req.DocumentID)
	key := storage.GenerateKey(req.UserID, subPath, req.Filename)

	if err := s.client.Upload(ctx, s.bucket, key, req.Reader, req.Size, req.ContentType); err != nil {
		return "", fmt.Errorf("failed to upload document: %w", err)
	}

	return key, nil
}

// UploadChunk uploads a document chunk (for chunked uploads)
func (s *DocumentStorage) UploadChunk(ctx context.Context, userID, kbID, docID, chunkID string, data []byte) (string, error) {
	filename := fmt.Sprintf("%s.chunk", chunkID)
	subPath := fmt.Sprintf("%s/%s/chunks", kbID, docID)
	key := storage.GenerateKey(userID, subPath, filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, "application/octet-stream"); err != nil {
		return "", fmt.Errorf("failed to upload chunk: %w", err)
	}

	return key, nil
}

// DownloadDocument downloads a document
func (s *DocumentStorage) DownloadDocument(ctx context.Context, userID, key string) (io.ReadCloser, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to document")
	}

	return s.client.Download(ctx, s.bucket, key)
}

// DownloadBytes downloads document as bytes
func (s *DocumentStorage) DownloadBytes(ctx context.Context, userID, key string) ([]byte, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to document")
	}

	return s.client.DownloadBytes(ctx, s.bucket, key)
}

// DeleteDocument deletes a document
func (s *DocumentStorage) DeleteDocument(ctx context.Context, userID, key string) error {
	if !storage.ValidateKey(key, userID) {
		return fmt.Errorf("unauthorized: cannot delete other user's document")
	}

	return s.client.Delete(ctx, s.bucket, key)
}

// DeleteKnowledgeBase deletes all documents in a knowledge base
func (s *DocumentStorage) DeleteKnowledgeBase(ctx context.Context, userID, kbID string) error {
	prefix := fmt.Sprintf("%s/%s/", userID, kbID)
	objects, err := s.client.List(ctx, s.bucket, prefix)
	if err != nil {
		return err
	}

	for _, obj := range objects {
		if err := s.client.Delete(ctx, s.bucket, obj.Key); err != nil {
			return fmt.Errorf("failed to delete %s: %w", obj.Key, err)
		}
	}

	return nil
}

// ListKnowledgeBaseDocuments lists all documents in a knowledge base
func (s *DocumentStorage) ListKnowledgeBaseDocuments(ctx context.Context, userID, kbID string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/%s/", userID, kbID)
	return s.client.List(ctx, s.bucket, prefix)
}

// ListUserDocuments lists all documents for a user
func (s *DocumentStorage) ListUserDocuments(ctx context.Context, userID string) ([]minio.ObjectInfo, error) {
	return s.client.ListUserObjects(ctx, "documents", userID)
}

// GetDocumentURL generates a presigned URL
func (s *DocumentStorage) GetDocumentURL(ctx context.Context, userID, key string, expiry time.Duration) (string, error) {
	if !storage.ValidateKey(key, userID) {
		return "", fmt.Errorf("unauthorized access to document")
	}

	return s.client.GetURL(ctx, s.bucket, key, expiry)
}

// DocumentInfo holds document metadata
type DocumentInfo struct {
	Key          string
	Size         int64
	ContentType  string
	LastModified time.Time
	ETag         string
}

// GetDocumentInfo gets document metadata
func (s *DocumentStorage) GetDocumentInfo(ctx context.Context, userID, key string) (*DocumentInfo, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to document")
	}

	info, err := s.client.Stat(ctx, s.bucket, key)
	if err != nil {
		return nil, err
	}

	return &DocumentInfo{
		Key:          info.Key,
		Size:         info.Size,
		ContentType:  info.ContentType,
		LastModified: info.LastModified,
		ETag:         info.ETag,
	}, nil
}

// CopyDocument copies a document within same user's storage
func (s *DocumentStorage) CopyDocument(ctx context.Context, userID, srcKey, dstKbID, dstDocID, dstFilename string) (string, error) {
	if !storage.ValidateKey(srcKey, userID) {
		return "", fmt.Errorf("unauthorized access to source document")
	}

	subPath := fmt.Sprintf("%s/%s", dstKbID, dstDocID)
	dstKey := storage.GenerateKey(userID, subPath, dstFilename)

	if err := s.client.Copy(ctx, s.bucket, srcKey, s.bucket, dstKey); err != nil {
		return "", fmt.Errorf("failed to copy document: %w", err)
	}

	return dstKey, nil
}
