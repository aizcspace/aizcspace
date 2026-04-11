package interfaces

import "context"

// RAGService RAG 服务接口
// 定义 workspace, aizc 等模块与 rag 模块的交互契约
type RAGService interface {
	// IngestDocument 摄取文档到知识库
	IngestDocument(ctx context.Context, req *IngestRequest) (*IngestResponse, error)

	// Search 搜索知识库
	Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error)

	// DeleteDocument 删除文档
	DeleteDocument(ctx context.Context, documentID string) error

	// GetCollection 获取集合信息
	GetCollection(ctx context.Context, collectionID string) (*CollectionInfo, error)

	// ListCollections 列出用户的所有集合
	ListCollections(ctx context.Context, userID string) ([]*CollectionInfo, error)
}

// IngestRequest 文档摄取请求
type IngestRequest struct {
	UserID       string
	WorkspaceID  string
	CollectionID string
	DocumentName string
	Content      []byte
	ContentType  string // text, pdf, markdown, etc.
	Metadata     map[string]string
}

// IngestResponse 文档摄取响应
type IngestResponse struct {
	DocumentID  string
	Chunks      int
	Status      string // pending, processing, completed, failed
	Message     string
}

// SearchRequest 搜索请求
type SearchRequest struct {
	UserID       string
	CollectionID string
	Query        string
	TopK         int
	Filter       map[string]interface{}
}

// SearchResponse 搜索响应
type SearchResponse struct {
	Results []SearchResult
	Total   int
}

// SearchResult 搜索结果
type SearchResult struct {
	DocumentID   string
	ChunkID      string
	Content      string
	Score        float64
	Metadata     map[string]string
}

// CollectionInfo 集合信息
type CollectionInfo struct {
	ID          string
	Name        string
	Description string
	DocumentCount int
	ChunkCount    int
	CreatedAt   int64
	UpdatedAt   int64
}
