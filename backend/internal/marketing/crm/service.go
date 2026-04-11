package crm

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/marketing/types"
	"gaas-platform/backend/internal/marketing/repository"

	"github.com/google/uuid"
)

// Service CRM服务
type Service struct {
	repo   repository.Repository
	logger *slog.Logger
}

// NewService 创建新的CRM服务
func NewService(repo repository.Repository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:   repo,
		logger: logger,
	}
}

// CreateContact 创建联系人
func (s *Service) CreateContact(ctx context.Context, contact *types.CRMContact) error {
	s.logger.Info("creating contact", "email", contact.Email)

	contact.Status = types.ContactStatusLead
	contact.Score = s.calculateInitialScore(contact)

	return s.repo.CreateContact(ctx, contact)
}

// calculateInitialScore 计算初始线索评分
func (s *Service) calculateInitialScore(contact *types.CRMContact) int {
	score := 0

	// 基于信息完整度评分
	if contact.Email != "" {
		score += 20
	}
	if contact.Phone != "" {
		score += 15
	}
	if contact.FirstName != "" && contact.LastName != "" {
		score += 10
	}
	if contact.Company != "" {
		score += 15
	}
	if contact.Title != "" {
		score += 10
	}

	return score
}

// GetContact 获取联系人
func (s *Service) GetContact(ctx context.Context, id uuid.UUID) (*types.CRMContact, error) {
	return s.repo.GetContact(ctx, id)
}

// UpdateContact 更新联系人
func (s *Service) UpdateContact(ctx context.Context, contact *types.CRMContact) error {
	s.logger.Info("updating contact", "id", contact.ID)

	// 重新计算评分
	contact.Score = s.calculateInitialScore(contact)

	return s.repo.UpdateContact(ctx, contact)
}

// DeleteContact 删除联系人
func (s *Service) DeleteContact(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteContact(ctx, id)
}

// ListContacts 列出联系人
func (s *Service) ListContacts(ctx context.Context, projectID uuid.UUID, status types.ContactStatus, limit, offset int) ([]types.CRMContact, int64, error) {
	return s.repo.ListContacts(ctx, projectID, status, limit, offset)
}

// UpdateContactStatus 更新联系人状态
func (s *Service) UpdateContactStatus(ctx context.Context, contactID uuid.UUID, status types.ContactStatus) error {
	contact, err := s.repo.GetContact(ctx, contactID)
	if err != nil {
		return err
	}

	contact.Status = status
	return s.repo.UpdateContact(ctx, contact)
}

// UpdateContactScore 更新联系人评分
func (s *Service) UpdateContactScore(ctx context.Context, contactID uuid.UUID, scoreDelta int) error {
	contact, err := s.repo.GetContact(ctx, contactID)
	if err != nil {
		return err
	}

	contact.Score += scoreDelta
	if contact.Score < 0 {
		contact.Score = 0
	}
	if contact.Score > 100 {
		contact.Score = 100
	}

	// 根据评分自动更新状态
	if contact.Score >= 80 && contact.Status == types.ContactStatusLead {
		contact.Status = types.ContactStatusQualified
	}

	return s.repo.UpdateContact(ctx, contact)
}

// AddContactTag 添加联系人标签
func (s *Service) AddContactTag(ctx context.Context, contactID uuid.UUID, tag string) error {
	contact, err := s.repo.GetContact(ctx, contactID)
	if err != nil {
		return err
	}

	// 检查标签是否已存在
	for _, existingTag := range contact.Tags {
		if existingTag == tag {
			return nil
		}
	}

	contact.Tags = append(contact.Tags, tag)
	return s.repo.UpdateContact(ctx, contact)
}

// RemoveContactTag 移除联系人标签
func (s *Service) RemoveContactTag(ctx context.Context, contactID uuid.UUID, tag string) error {
	contact, err := s.repo.GetContact(ctx, contactID)
	if err != nil {
		return err
	}

	var newTags []string
	for _, existingTag := range contact.Tags {
		if existingTag != tag {
			newTags = append(newTags, existingTag)
		}
	}

	contact.Tags = newTags
	return s.repo.UpdateContact(ctx, contact)
}

// RecordContact 记录联系时间
func (s *Service) RecordContact(ctx context.Context, contactID uuid.UUID) error {
	contact, err := s.repo.GetContact(ctx, contactID)
	if err != nil {
		return err
	}

	now := time.Now()
	contact.LastContactAt = &now

	return s.repo.UpdateContact(ctx, contact)
}

// SearchContacts 搜索联系人
func (s *Service) SearchContacts(ctx context.Context, projectID uuid.UUID, query string, limit int) ([]types.CRMContact, error) {
	// 简化实现，实际应该使用全文搜索
	contacts, _, err := s.repo.ListContacts(ctx, projectID, "", limit, 0)
	if err != nil {
		return nil, err
	}

	// 过滤匹配的结果
	var results []types.CRMContact
	for _, contact := range contacts {
		if contains(contact.Email, query) ||
			contains(contact.FirstName, query) ||
			contains(contact.LastName, query) ||
			contains(contact.Company, query) {
			results = append(results, contact)
		}
	}

	return results, nil
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Segment 客户分群
type Segment struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Conditions  []Condition `json:"conditions"`
	ContactCount int      `json:"contact_count"`
	CreatedAt   time.Time `json:"created_at"`
}

// Condition 分群条件
type Condition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"` // eq, ne, gt, lt, contains
	Value    interface{} `json:"value"`
}

// CreateSegment 创建客户分群
func (s *Service) CreateSegment(ctx context.Context, segment *Segment) error {
	s.logger.Info("creating segment", "name", segment.Name)

	segment.ID = uuid.New()
	segment.CreatedAt = time.Now()

	// 计算分群人数
	count, err := s.countSegmentContacts(ctx, segment)
	if err != nil {
		return err
	}
	segment.ContactCount = count

	return nil // 实际应该保存到数据库
}

// countSegmentContacts 计算分群人数
func (s *Service) countSegmentContacts(ctx context.Context, segment *Segment) (int, error) {
	contacts, _, err := s.repo.ListContacts(ctx, segment.ProjectID, "", 10000, 0)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, contact := range contacts {
		if s.matchesConditions(contact, segment.Conditions) {
			count++
		}
	}

	return count, nil
}

// matchesConditions 检查联系人是否匹配条件
func (s *Service) matchesConditions(contact types.CRMContact, conditions []Condition) bool {
	for _, condition := range conditions {
		if !s.matchesCondition(contact, condition) {
			return false
		}
	}
	return true
}

// matchesCondition 检查单个条件
func (s *Service) matchesCondition(contact types.CRMContact, condition Condition) bool {
	switch condition.Field {
	case "status":
		return string(contact.Status) == condition.Value.(string)
	case "score":
		score, ok := condition.Value.(float64)
		if !ok {
			return false
		}
		switch condition.Operator {
		case "gt":
			return contact.Score > int(score)
		case "lt":
			return contact.Score < int(score)
		case "eq":
			return contact.Score == int(score)
		}
	case "tags":
		tag, ok := condition.Value.(string)
		if !ok {
			return false
		}
		for _, t := range contact.Tags {
			if t == tag {
				return true
			}
		}
		return false
	case "source":
		return contact.Source == condition.Value.(string)
	}

	return true
}

// LifecycleStage 生命周期阶段
type LifecycleStage string

const (
	StageAwareness    LifecycleStage = "awareness"
	StageInterest     LifecycleStage = "interest"
	StageConsideration LifecycleStage = "consideration"
	StagePurchase     LifecycleStage = "purchase"
	StageRetention    LifecycleStage = "retention"
	StageAdvocacy     LifecycleStage = "advocacy"
)

// GetContactLifecycleStage 获取联系人生命周期阶段
func (s *Service) GetContactLifecycleStage(ctx context.Context, contactID uuid.UUID) (LifecycleStage, error) {
	contact, err := s.repo.GetContact(ctx, contactID)
	if err != nil {
		return "", err
	}

	switch contact.Status {
	case types.ContactStatusLead:
		if contact.Score < 30 {
			return StageAwareness, nil
		}
		return StageInterest, nil
	case types.ContactStatusQualified:
		return StageConsideration, nil
	case types.ContactStatusCustomer:
		if contact.LastContactAt != nil && time.Since(*contact.LastContactAt) < 30*24*time.Hour {
			return StageAdvocacy, nil
		}
		return StageRetention, nil
	default:
		return StageAwareness, nil
	}
}

// AutomationWorkflow 自动化工作流
type AutomationWorkflow struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Trigger     Trigger   `json:"trigger"`
	Actions     []Action  `json:"actions"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// Trigger 触发器
type Trigger struct {
	Type      string                 `json:"type"` // contact_created, tag_added, score_changed
	Conditions map[string]interface{} `json:"conditions"`
}

// Action 动作
type Action struct {
	Type   string                 `json:"type"` // send_email, add_tag, update_score
	Params map[string]interface{} `json:"params"`
}

// CreateAutomationWorkflow 创建自动化工作流
func (s *Service) CreateAutomationWorkflow(ctx context.Context, workflow *AutomationWorkflow) error {
	workflow.ID = uuid.New()
	workflow.Status = "active"
	workflow.CreatedAt = time.Now()

	s.logger.Info("created automation workflow", "name", workflow.Name)
	return nil
}

// ExecuteWorkflow 执行工作流
func (s *Service) ExecuteWorkflow(ctx context.Context, workflowID uuid.UUID, contactID uuid.UUID) error {
	s.logger.Info("executing workflow", "workflow_id", workflowID, "contact_id", contactID)

	// 获取联系人
	contact, err := s.repo.GetContact(ctx, contactID)
	if err != nil {
		return err
	}

	// 执行工作流动作 (简化实现)
	fmt.Printf("Executing workflow for contact: %s %s\n", contact.FirstName, contact.LastName)

	return nil
}

// Pipeline 销售漏斗
type Pipeline struct {
	ID       uuid.UUID    `json:"id"`
	Name     string       `json:"name"`
	Stages   []PipelineStage `json:"stages"`
}

// PipelineStage 漏斗阶段
type PipelineStage struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Order       int       `json:"order"`
	Probability float64   `json:"probability"`
}

// Deal 交易
type Deal struct {
	ID          uuid.UUID `json:"id"`
	ContactID   uuid.UUID `json:"contact_id"`
	PipelineID  uuid.UUID `json:"pipeline_id"`
	StageID     uuid.UUID `json:"stage_id"`
	Title       string    `json:"title"`
	Value       float64   `json:"value"`
	Status      string    `json:"status"`
	ExpectedCloseDate *time.Time `json:"expected_close_date"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateDeal 创建交易
func (s *Service) CreateDeal(ctx context.Context, deal *Deal) error {
	deal.ID = uuid.New()
	deal.Status = "open"
	deal.CreatedAt = time.Now()

	s.logger.Info("created deal", "title", deal.Title, "value", deal.Value)
	return nil
}

// MoveDealStage 移动交易阶段
func (s *Service) MoveDealStage(ctx context.Context, dealID, stageID uuid.UUID) error {
	s.logger.Info("moving deal", "deal_id", dealID, "stage_id", stageID)
	return nil
}

// GetPipelineStats 获取漏斗统计
func (s *Service) GetPipelineStats(ctx context.Context, pipelineID uuid.UUID) (*PipelineStats, error) {
	// 简化实现
	return &PipelineStats{
		TotalDeals:   10,
		TotalValue:   50000,
		AvgDealValue: 5000,
		WinRate:      0.3,
	}, nil
}

// PipelineStats 漏斗统计
type PipelineStats struct {
	TotalDeals   int     `json:"total_deals"`
	TotalValue   float64 `json:"total_value"`
	AvgDealValue float64 `json:"avg_deal_value"`
	WinRate      float64 `json:"win_rate"`
}
