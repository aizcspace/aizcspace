package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"gaas-platform/backend/internal/workspace/repository"
	"gaas-platform/backend/internal/workspace/types"
)

// WorkspaceService 工作空间服务接口
type WorkspaceService interface {
	CreateHome(ctx context.Context, userID string, req *types.CreateWorkspaceHomeRequest) (*types.WorkspaceHome, error)
	GetHome(ctx context.Context, id string) (*types.WorkspaceHome, error)
	ListHomes(ctx context.Context, userID string, page, pageSize int) (*types.WorkspaceHomeListResponse, error)
	GetDefaultHome(ctx context.Context, userID string) (*types.WorkspaceHome, error)
	UpdateHome(ctx context.Context, id string, userID string, req *types.UpdateWorkspaceHomeRequest) (*types.WorkspaceHome, error)
	DeleteHome(ctx context.Context, id string, userID string) error

	GetRecentItems(ctx context.Context, userID string, limit int) (*types.RecentItemsResponse, error)
	RecordAccess(ctx context.Context, userID string, req *types.RecordAccessRequest) error

	GetQuickAccess(ctx context.Context, userID string) (*types.QuickAccessListResponse, error)
	AddQuickAccess(ctx context.Context, userID string, req *types.AddQuickAccessRequest) (*types.QuickAccess, error)
	UpdateQuickAccess(ctx context.Context, id string, userID string, req *types.AddQuickAccessRequest) (*types.QuickAccess, error)
	DeleteQuickAccess(ctx context.Context, id string, userID string) error
	ReorderQuickAccess(ctx context.Context, userID string, ids []string) error
}

// workspaceService 工作空间服务实现
type workspaceService struct {
	repo repository.WorkspaceRepository
}

// NewWorkspaceService 创建工作空间服务
func NewWorkspaceService(repo repository.WorkspaceRepository) WorkspaceService {
	return &workspaceService{repo: repo}
}

// CreateHome 创建工作空间首页
func (s *workspaceService) CreateHome(ctx context.Context, userID string, req *types.CreateWorkspaceHomeRequest) (*types.WorkspaceHome, error) {
	home := &types.WorkspaceHome{
		ID:          uuid.New().String(),
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
		Color:       req.Color,
		Layout:      req.Layout,
		Widgets:     req.Widgets,
		Config:      req.Config,
		IsDefault:   req.IsDefault,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if home.Layout == "" {
		home.Layout = "grid"
	}

	if err := s.repo.CreateHome(ctx, home); err != nil {
		return nil, err
	}

	return home, nil
}

// GetHome 获取工作空间首页
func (s *workspaceService) GetHome(ctx context.Context, id string) (*types.WorkspaceHome, error) {
	return s.repo.GetHomeByID(ctx, id)
}

// ListHomes 列出工作空间首页
func (s *workspaceService) ListHomes(ctx context.Context, userID string, page, pageSize int) (*types.WorkspaceHomeListResponse, error) {
	homes, total, err := s.repo.GetHomesByUser(ctx, userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	return &types.WorkspaceHomeListResponse{
		Items:    homes,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetDefaultHome 获取默认工作空间首页
func (s *workspaceService) GetDefaultHome(ctx context.Context, userID string) (*types.WorkspaceHome, error) {
	home, err := s.repo.GetDefaultHome(ctx, userID)
	if err != nil {
		return nil, err
	}
	if home == nil {
		// 返回一个默认的
		return &types.WorkspaceHome{
			ID:        "default",
			UserID:    userID,
			Name:      "默认工作台",
			Layout:    "grid",
			IsDefault: true,
		}, nil
	}
	return home, nil
}

// UpdateHome 更新工作空间首页
func (s *workspaceService) UpdateHome(ctx context.Context, id string, userID string, req *types.UpdateWorkspaceHomeRequest) (*types.WorkspaceHome, error) {
	home, err := s.repo.GetHomeByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if home.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	if req.Name != nil {
		home.Name = *req.Name
	}
	if req.Description != nil {
		home.Description = *req.Description
	}
	if req.Icon != nil {
		home.Icon = *req.Icon
	}
	if req.Color != nil {
		home.Color = *req.Color
	}
	if req.Layout != nil {
		home.Layout = *req.Layout
	}
	if req.Widgets != nil {
		home.Widgets = req.Widgets
	}
	if req.Config != nil {
		home.Config = req.Config
	}
	if req.IsDefault != nil {
		home.IsDefault = *req.IsDefault
	}

	home.UpdatedAt = time.Now()
	if err := s.repo.UpdateHome(ctx, home); err != nil {
		return nil, err
	}

	return home, nil
}

// DeleteHome 删除工作空间首页
func (s *workspaceService) DeleteHome(ctx context.Context, id string, userID string) error {
	home, err := s.repo.GetHomeByID(ctx, id)
	if err != nil {
		return err
	}

	if home.UserID != userID {
		return fmt.Errorf("permission denied")
	}

	return s.repo.DeleteHome(ctx, id)
}

// GetRecentItems 获取最近访问项
func (s *workspaceService) GetRecentItems(ctx context.Context, userID string, limit int) (*types.RecentItemsResponse, error) {
	items, err := s.repo.GetRecentItems(ctx, userID, limit)
	if err != nil {
		return nil, err
	}

	return &types.RecentItemsResponse{
		Items: items,
		Total: int64(len(items)),
	}, nil
}

// RecordAccess 记录访问
func (s *workspaceService) RecordAccess(ctx context.Context, userID string, req *types.RecordAccessRequest) error {
	item := &types.RecentItem{
		ID:         uuid.New().String(),
		UserID:     userID,
		ItemType:   req.ItemType,
		ItemID:     req.ItemID,
		ItemName:   req.ItemName,
		ItemIcon:   req.ItemIcon,
		AccessedAt: time.Now(),
	}

	if req.ProjectID != "" {
		item.ProjectID = &req.ProjectID
	}

	return s.repo.RecordAccess(ctx, item)
}

// GetQuickAccess 获取快捷访问
func (s *workspaceService) GetQuickAccess(ctx context.Context, userID string) (*types.QuickAccessListResponse, error) {
	items, err := s.repo.GetQuickAccess(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &types.QuickAccessListResponse{
		Items: items,
		Total: int64(len(items)),
	}, nil
}

// AddQuickAccess 添加快捷访问
func (s *workspaceService) AddQuickAccess(ctx context.Context, userID string, req *types.AddQuickAccessRequest) (*types.QuickAccess, error) {
	qa := &types.QuickAccess{
		ID:        uuid.New().String(),
		UserID:    userID,
		Name:      req.Name,
		Icon:      req.Icon,
		URL:       req.URL,
		ItemType:  req.ItemType,
		ItemID:    req.ItemID,
		Order:     req.Order,
		Config:    req.Config,
		CreatedAt: time.Now(),
	}

	if err := s.repo.AddQuickAccess(ctx, qa); err != nil {
		return nil, err
	}

	return qa, nil
}

// UpdateQuickAccess 更新快捷访问
func (s *workspaceService) UpdateQuickAccess(ctx context.Context, id string, userID string, req *types.AddQuickAccessRequest) (*types.QuickAccess, error) {
	items, err := s.repo.GetQuickAccess(ctx, userID)
	if err != nil {
		return nil, err
	}

	var qa *types.QuickAccess
	for _, item := range items {
		if item.ID == id {
			qa = item
			break
		}
	}

	if qa == nil {
		return nil, fmt.Errorf("quick access not found")
	}

	qa.Name = req.Name
	qa.Icon = req.Icon
	qa.URL = req.URL
	qa.ItemType = req.ItemType
	qa.ItemID = req.ItemID
	qa.Order = req.Order
	qa.Config = req.Config

	if err := s.repo.UpdateQuickAccess(ctx, qa); err != nil {
		return nil, err
	}

	return qa, nil
}

// DeleteQuickAccess 删除快捷访问
func (s *workspaceService) DeleteQuickAccess(ctx context.Context, id string, userID string) error {
	return s.repo.DeleteQuickAccess(ctx, id)
}

// ReorderQuickAccess 重新排序快捷访问
func (s *workspaceService) ReorderQuickAccess(ctx context.Context, userID string, ids []string) error {
	return s.repo.ReorderQuickAccess(ctx, userID, ids)
}
