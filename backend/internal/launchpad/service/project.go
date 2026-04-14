// Package service provides business logic for launchpad module
package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrProjectNotFound  = errors.New("project not found")
	ErrKYCNotPassed     = errors.New("kyc not passed")
	ErrInvalidTimeRange = errors.New("invalid time range")
	ErrSaleNotActive    = errors.New("sale not active")
	ErrExceedMaxRaise   = errors.New("exceed max raise amount")
)

// ProjectStatus 项目状态
type ProjectStatus string

const (
	ProjectStatusPending  ProjectStatus = "pending"
	ProjectStatusPassed   ProjectStatus = "passed"
	ProjectStatusRejected ProjectStatus = "rejected"
	ProjectStatusCrowding ProjectStatus = "crowding"
	ProjectStatusTraded   ProjectStatus = "traded"
)

// Project 项目
type Project struct {
	ID           string        `json:"id"`
	OwnerID      string        `json:"owner_id"`
	Name         string        `json:"name"`
	TokenAddress string        `json:"token_address"`
	Status       ProjectStatus `json:"status"`
	KYCStatus    KYCStatus     `json:"kyc_status"`
	MinRaise     int64         `json:"min_raise"`
	MaxRaise     int64         `json:"max_raise"`
	StartTime    time.Time     `json:"start_time"`
	EndTime      time.Time     `json:"end_time"`
	VestingRatio float64       `json:"vesting_ratio"`
	ReviewReason string        `json:"review_reason,omitempty"`
}

// CreateProjectRequest 创建项目请求
type CreateProjectRequest struct {
	Name         string  `json:"name"`
	TokenAddress string  `json:"token_address"`
	MinRaise     int64   `json:"min_raise"`
	MaxRaise     int64   `json:"max_raise"`
	StartTime    string  `json:"start_time"`
	EndTime      string  `json:"end_time"`
	VestingRatio float64 `json:"vesting_ratio"`
}

// ProjectService 项目服务
type ProjectService struct {
	mu       sync.RWMutex
	projects map[string]*Project
}

// NewProjectService 创建项目服务
func NewProjectService() *ProjectService {
	return &ProjectService{
		projects: make(map[string]*Project),
	}
}

// Create 创建项目
func (s *ProjectService) Create(ctx context.Context, req *CreateProjectRequest) (*Project, error) {
	// 1. 验证时间
	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		return nil, ErrInvalidTimeRange
	}
	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		return nil, ErrInvalidTimeRange
	}
	if endTime.Before(startTime) {
		return nil, ErrInvalidTimeRange
	}

	// 2. 创建项目
	project := &Project{
		ID:           uuid.New().String(),
		OwnerID:      "current_user_id",
		Name:         req.Name,
		TokenAddress: req.TokenAddress,
		Status:       ProjectStatusPending,
		KYCStatus:    KYCStatusPending,
		MinRaise:     req.MinRaise,
		MaxRaise:     req.MaxRaise,
		StartTime:    startTime,
		EndTime:      endTime,
		VestingRatio: req.VestingRatio,
	}

	s.mu.Lock()
	s.projects[project.ID] = project
	s.mu.Unlock()

	return project, nil
}

// GetProject 获取项目
func (s *ProjectService) GetProject(ctx context.Context, projectID string) (*Project, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	project, ok := s.projects[projectID]
	if !ok {
		return nil, ErrProjectNotFound
	}
	return project, nil
}

// Review 审核项目
func (s *ProjectService) Review(ctx context.Context, projectID string, passed bool, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	project, ok := s.projects[projectID]
	if !ok {
		return ErrProjectNotFound
	}

	if passed {
		project.Status = ProjectStatusPassed
		project.ReviewReason = ""
	} else {
		project.Status = ProjectStatusRejected
		project.ReviewReason = reason
	}

	return nil
}

// UpdateKYCStatus 更新项目KYC状态
func (s *ProjectService) UpdateKYCStatus(ctx context.Context, projectID string, status KYCStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	project, ok := s.projects[projectID]
	if !ok {
		return ErrProjectNotFound
	}

	project.KYCStatus = status
	return nil
}

// ListProjectsByStatus 按状态列出项目
func (s *ProjectService) ListProjectsByStatus(ctx context.Context, status ProjectStatus) ([]*Project, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*Project
	for _, project := range s.projects {
		if project.Status == status {
			result = append(result, project)
		}
	}
	return result, nil
}

// ListProjects 列出所有项目
func (s *ProjectService) ListProjects(ctx context.Context) ([]*Project, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Project, 0, len(s.projects))
	for _, project := range s.projects {
		result = append(result, project)
	}
	return result, nil
}
