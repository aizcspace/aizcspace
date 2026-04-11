package content

import (
	"context"
	"encoding/json"
	"fmt"

	"gaas-platform/backend/internal/marketing/types"
	"gaas-platform/backend/internal/marketing/repository"

	"github.com/google/uuid"
)

// Service 内容服务
type Service struct {
	repo      repository.Repository
	generator *Generator
}

// NewService 创建新的内容服务
func NewService(repo repository.Repository, generator *Generator) *Service {
	return &Service{
		repo:      repo,
		generator: generator,
	}
}

// CreateContent 创建营销内容
func (s *Service) CreateContent(ctx context.Context, content *types.MarketingContent) error {
	content.Status = types.ContentStatusDraft
	return s.repo.CreateContent(ctx, content)
}

// GetContent 获取营销内容
func (s *Service) GetContent(ctx context.Context, id uuid.UUID) (*types.MarketingContent, error) {
	return s.repo.GetContent(ctx, id)
}

// UpdateContent 更新营销内容
func (s *Service) UpdateContent(ctx context.Context, content *types.MarketingContent) error {
	return s.repo.UpdateContent(ctx, content)
}

// DeleteContent 删除营销内容
func (s *Service) DeleteContent(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteContent(ctx, id)
}

// ListContents 列出营销内容
func (s *Service) ListContents(ctx context.Context, projectID uuid.UUID, contentType types.ContentType, limit, offset int) ([]types.MarketingContent, int64, error) {
	return s.repo.ListContents(ctx, projectID, contentType, limit, offset)
}

// GenerateAndSaveCopy 生成并保存文案
func (s *Service) GenerateAndSaveCopy(ctx context.Context, projectID, createdBy uuid.UUID, req *types.GenerateCopyRequest) (*types.MarketingContent, error) {
	// 生成文案
	resp, err := s.generator.GenerateCopy(ctx, req)
	if err != nil {
		return nil, err
	}

	// 解析元数据
	metadata := types.ContentMetadata{
		WordCount:   len(resp.Content),
		Tone:        req.Tone,
		Target:      req.TargetAudience,
		Keywords:    req.Keywords,
		GeneratedBy: "gpt-4",
	}

	// 创建内容
	content := &types.MarketingContent{
		ProjectID: projectID,
		Type:      types.ContentTypeCopy,
		Title:     fmt.Sprintf("%s - %s", req.ProductName, req.Goal),
		Content:   resp.Content,
		Status:    types.ContentStatusDraft,
		Metadata:  metadata,
		CreatedBy: createdBy,
	}

	if req.TemplateID != nil {
		content.TemplateID = req.TemplateID
	}

	if err := s.repo.CreateContent(ctx, content); err != nil {
		return nil, err
	}

	return content, nil
}

// GenerateAndSavePoster 生成并保存海报
func (s *Service) GenerateAndSavePoster(ctx context.Context, projectID, createdBy uuid.UUID, req *types.GeneratePosterRequest) (*types.MarketingContent, error) {
	// 生成海报
	resp, err := s.generator.GeneratePoster(ctx, req)
	if err != nil {
		return nil, err
	}

	// 创建内容
	content := &types.MarketingContent{
		ProjectID: projectID,
		Type:      types.ContentTypePoster,
		Title:     fmt.Sprintf("%s - Marketing Poster", req.ProductName),
		Content:   resp.Copy,
		MediaURL:  resp.PosterURL,
		Status:    types.ContentStatusDraft,
		Metadata: types.ContentMetadata{
			GeneratedBy: "ai",
		},
		CreatedBy: createdBy,
	}

	if req.TemplateID != nil {
		content.TemplateID = req.TemplateID
	}

	if err := s.repo.CreateContent(ctx, content); err != nil {
		return nil, err
	}

	return content, nil
}

// EnhanceContent 优化现有内容
func (s *Service) EnhanceContent(ctx context.Context, contentID uuid.UUID, enhancementType string) (*types.MarketingContent, error) {
	// 获取原内容
	content, err := s.repo.GetContent(ctx, contentID)
	if err != nil {
		return nil, err
	}

	// 优化文案
	resp, err := s.generator.EnhanceCopy(ctx, content.Content, enhancementType)
	if err != nil {
		return nil, err
	}

	// 更新内容
	content.Content = resp.Content
	content.Metadata.GeneratedBy = "ai-enhanced"

	if err := s.repo.UpdateContent(ctx, content); err != nil {
		return nil, err
	}

	return content, nil
}

// CreateTemplate 创建内容模板
func (s *Service) CreateTemplate(ctx context.Context, template *types.ContentTemplate) error {
	return s.repo.CreateTemplate(ctx, template)
}

// GetTemplate 获取内容模板
func (s *Service) GetTemplate(ctx context.Context, id uuid.UUID) (*types.ContentTemplate, error) {
	return s.repo.GetTemplate(ctx, id)
}

// ListTemplates 列出内容模板
func (s *Service) ListTemplates(ctx context.Context, contentType types.ContentType, isPublic bool, limit, offset int) ([]types.ContentTemplate, int64, error) {
	return s.repo.ListTemplates(ctx, contentType, isPublic, limit, offset)
}

// ApplyTemplate 应用模板生成内容
func (s *Service) ApplyTemplate(ctx context.Context, templateID uuid.UUID, variables map[string]string) (string, error) {
	template, err := s.repo.GetTemplate(ctx, templateID)
	if err != nil {
		return "", err
	}

	// 解析模板结构
	var structure map[string]interface{}
	if err := json.Unmarshal([]byte(template.Structure), &structure); err != nil {
		return "", fmt.Errorf("failed to parse template structure: %w", err)
	}

	// 应用变量替换
	result := template.Example
	for key, value := range variables {
		placeholder := fmt.Sprintf("{{%s}}", key)
		result = replaceAll(result, placeholder, value)
	}

	return result, nil
}

func replaceAll(s, old, new string) string {
	return replaceAllHelper(s, old, new)
}

func replaceAllHelper(s, old, new string) string {
	result := ""
	i := 0
	for i < len(s) {
		if i+len(old) <= len(s) && s[i:i+len(old)] == old {
			result += new
			i += len(old)
		} else {
			result += string(s[i])
			i++
		}
	}
	return result
}

// PublishContent 发布内容
func (s *Service) PublishContent(ctx context.Context, contentID uuid.UUID) error {
	content, err := s.repo.GetContent(ctx, contentID)
	if err != nil {
		return err
	}

	content.Status = types.ContentStatusPublished
	return s.repo.UpdateContent(ctx, content)
}

// ArchiveContent 归档内容
func (s *Service) ArchiveContent(ctx context.Context, contentID uuid.UUID) error {
	content, err := s.repo.GetContent(ctx, contentID)
	if err != nil {
		return err
	}

	content.Status = types.ContentStatusArchived
	return s.repo.UpdateContent(ctx, content)
}
