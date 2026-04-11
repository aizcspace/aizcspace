// Package service provides business logic for launchpad module
package service

import (
	"context"
	"errors"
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
type ProjectService struct{}

// NewProjectService 创建项目服务
func NewProjectService() *ProjectService {
	return &ProjectService{}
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

	return project, nil
}

// Review 审核项目
func (s *ProjectService) Review(ctx context.Context, projectID string, passed bool) error {
	// 预留审核逻辑
	return nil
}
