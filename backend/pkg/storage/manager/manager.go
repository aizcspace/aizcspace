// Package manager provides unified storage management
package manager

import (
	"context"
	"fmt"
	"os"

	"gaas-platform/backend/pkg/storage"

	adstorage "gaas-platform/backend/internal/ad/storage"
	agentstorage "gaas-platform/backend/internal/agent/storage"
	communitystorage "gaas-platform/backend/internal/community/storage"
	ecommercestorage "gaas-platform/backend/internal/ecommerce/storage"
	knowledgestorage "gaas-platform/backend/internal/knowledge/storage"
	userstorage "gaas-platform/backend/internal/user/storage"
	videostorage "gaas-platform/backend/internal/video/storage"
	workflowstorage "gaas-platform/backend/internal/workflow/storage"
)

// Manager holds all storage instances
type Manager struct {
	Client            *storage.Client
	Documents         *knowledgestorage.DocumentStorage
	Videos            *videostorage.VideoStorage
	Community         *communitystorage.CommunityStorage
	Ads               *adstorage.AdStorage
	Users             *userstorage.UserStorage
	AgentConversations *agentstorage.ConversationStorage
	AgentData         *agentstorage.AgentDataStorage
	ChatLogs          *communitystorage.ChatLogStorage
	Ecommerce         *ecommercestorage.EcommerceStorage
	Workflows         *workflowstorage.WorkflowStorage
}

// Config holds storage configuration
type Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

// NewManager creates a new storage manager with all module storages
func NewManager(cfg *Config) (*Manager, error) {
	// Create base MinIO client
	clientCfg := &storage.Config{
		Endpoint:  cfg.Endpoint,
		AccessKey: cfg.AccessKey,
		SecretKey: cfg.SecretKey,
		UseSSL:    cfg.UseSSL,
	}

	client, err := storage.NewClient(clientCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage client: %w", err)
	}

	return &Manager{
		Client:             client,
		Documents:          knowledgestorage.NewDocumentStorage(client),
		Videos:             videostorage.NewVideoStorage(client),
		Community:          communitystorage.NewCommunityStorage(client),
		Ads:                adstorage.NewAdStorage(client),
		Users:              userstorage.NewUserStorage(client),
		AgentConversations: agentstorage.NewConversationStorage(client),
		AgentData:          agentstorage.NewAgentDataStorage(client),
		ChatLogs:           communitystorage.NewChatLogStorage(client),
		Ecommerce:          ecommercestorage.NewEcommerceStorage(client),
		Workflows:          workflowstorage.NewWorkflowStorage(client),
	}, nil
}

// NewManagerFromEnv creates manager from environment variables
func NewManagerFromEnv() (*Manager, error) {
	cfg := &Config{
		Endpoint:  getEnv("MINIO_ENDPOINT", "minio.tenant-ns.svc.cluster.local:80"),
		AccessKey: getEnv("MINIO_ACCESS_KEY", ""),
		SecretKey: getEnv("MINIO_SECRET_KEY", ""),
		UseSSL:    getEnv("MINIO_USE_SSL", "false") == "true",
	}

	if cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, fmt.Errorf("MINIO_ACCESS_KEY and MINIO_SECRET_KEY must be set")
	}

	return NewManager(cfg)
}

// HealthCheck checks storage connectivity
func (m *Manager) HealthCheck(ctx context.Context) error {
	// Try to list a bucket to verify connection
	_, err := m.Client.List(ctx, storage.BucketSystem, "")
	return err
}

// Close closes storage connections
func (m *Manager) Close() {
	// MinIO client doesn't have a Close method
	// but we can add cleanup here if needed
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
