package analytics

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/marketing/repository"
	"gaas-platform/backend/internal/marketing/types"

	"github.com/google/uuid"
)

// Service 数据分析服务
type Service struct {
	repo       repository.Repository
	eventStore EventStore
	logger     *slog.Logger
}

// EventStore 事件存储接口
type EventStore interface {
	SaveEvent(ctx context.Context, event *types.MarketingEvent) error
	QueryEvents(ctx context.Context, projectID uuid.UUID, eventType string, startTime, endTime time.Time) ([]types.MarketingEvent, error)
	GetFunnelData(ctx context.Context, projectID uuid.UUID, steps []string, startTime, endTime time.Time) ([]FunnelStepData, error)
}

// FunnelStepData 漏斗步骤数据
type FunnelStepData struct {
	Step  string
	Users int
}

// NewService 创建新的数据分析服务
func NewService(repo repository.Repository, eventStore EventStore, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:       repo,
		eventStore: eventStore,
		logger:     logger,
	}
}

// TrackEvent 追踪营销事件
func (s *Service) TrackEvent(ctx context.Context, event *types.MarketingEvent) error {
	event.Timestamp = time.Now()
	if event.EventID == uuid.Nil {
		event.EventID = uuid.New()
	}
	return s.eventStore.SaveEvent(ctx, event)
}

// GetDashboardStats 获取仪表板统计
func (s *Service) GetDashboardStats(ctx context.Context, projectID uuid.UUID) (*types.DashboardStats, error) {
	return s.repo.GetDashboardStats(ctx, projectID)
}

// AnalyzeFunnel 分析转化漏斗
func (s *Service) AnalyzeFunnel(ctx context.Context, projectID uuid.UUID, steps []string, startTime, endTime time.Time) ([]types.FunnelStep, error) {
	s.logger.Info("analyzing funnel", "project_id", projectID, "steps", steps)

	// 从事件存储获取漏斗数据
	funnelData, err := s.eventStore.GetFunnelData(ctx, projectID, steps, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get funnel data: %w", err)
	}

	// 构建漏斗步骤
	var funnelSteps []types.FunnelStep
	var prevUsers int

	for i, data := range funnelData {
		step := types.FunnelStep{
			Step:  data.Step,
			Users: data.Users,
		}

		if i > 0 && prevUsers > 0 {
			step.ConversionRate = float64(data.Users) / float64(prevUsers) * 100
			step.DropOffRate = 100 - step.ConversionRate
		} else if i == 0 {
			step.ConversionRate = 100
		}

		funnelSteps = append(funnelSteps, step)
		prevUsers = data.Users
	}

	return funnelSteps, nil
}

// AnalyzeCohort 分析群组留存
func (s *Service) AnalyzeCohort(ctx context.Context, projectID uuid.UUID, startDate, endDate time.Time, cohortSize int) (*CohortAnalysis, error) {
	s.logger.Info("analyzing cohort", "project_id", projectID)

	// 获取用户注册事件
	registrationEvents, err := s.eventStore.QueryEvents(ctx, projectID, "signup", startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration events: %w", err)
	}

	// 按日期分组用户
	cohorts := make(map[string][]uuid.UUID)
	for _, event := range registrationEvents {
		dateKey := event.Timestamp.Format("2006-01-02")
		cohorts[dateKey] = append(cohorts[dateKey], event.UserID)
	}

	// 计算留存率
	analysis := &CohortAnalysis{
		Cohorts:     make(map[string]CohortData),
		PeriodStart: startDate,
		PeriodEnd:   endDate,
	}

	for dateKey, users := range cohorts {
		cohortData := CohortData{
			Size:        len(users),
			Retention:   make(map[string]float64),
			Activity:    make(map[string]int),
		}

		// 计算每日留存
		for day := 1; day <= 30; day++ {
			date := startDate.AddDate(0, 0, day)
			if date.After(endDate) {
				break
			}

			// 查询活跃用户
			dailyEvents, err := s.eventStore.QueryEvents(ctx, projectID, "active", date, date.AddDate(0, 0, 1))
			if err != nil {
				continue
			}

			// 统计活跃用户中属于该群组的用户
			activeUsers := make(map[uuid.UUID]bool)
			for _, event := range dailyEvents {
				activeUsers[event.UserID] = true
			}

			retainedCount := 0
			for _, userID := range users {
				if activeUsers[userID] {
					retainedCount++
				}
			}

			retentionRate := float64(retainedCount) / float64(len(users)) * 100
			cohortData.Retention[fmt.Sprintf("day_%d", day)] = retentionRate
			cohortData.Activity[fmt.Sprintf("day_%d", day)] = retainedCount
		}

		analysis.Cohorts[dateKey] = cohortData
	}

	return analysis, nil
}

// GetUserProfile 获取用户画像
func (s *Service) GetUserProfile(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) (*UserProfile, error) {
	s.logger.Info("getting user profile", "project_id", projectID, "user_id", userID)

	// 获取用户行为事件
	startTime := time.Now().AddDate(0, -3, 0) // 最近3个月
	endTime := time.Now()

	events, err := s.eventStore.QueryEvents(ctx, projectID, "", startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get user events: %w", err)
	}

	// 分析用户行为
	profile := &UserProfile{
		UserID:           userID,
		ProjectID:        projectID,
		EventCount:       len(events),
		EventTypes:       make(map[string]int),
		PlatformActivity: make(map[string]int),
	}

	for _, event := range events {
		profile.EventTypes[event.EventType]++
		profile.PlatformActivity[event.Platform]++
	}

	return profile, nil
}

// GetAttribution 获取归因分析
func (s *Service) GetAttribution(ctx context.Context, projectID uuid.UUID, startTime, endTime time.Time, model string) (*AttributionAnalysis, error) {
	s.logger.Info("getting attribution analysis", "project_id", projectID, "model", model)

	// 获取转化事件
	conversionEvents, err := s.eventStore.QueryEvents(ctx, projectID, "conversion", startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversion events: %w", err)
	}

	// 获取点击事件
	clickEvents, err := s.eventStore.QueryEvents(ctx, projectID, "click", startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get click events: %w", err)
	}

	analysis := &AttributionAnalysis{
		Model:        model,
		Conversions:  len(conversionEvents),
		Touchpoints:  make(map[string]*TouchpointStats),
		PeriodStart:  startTime,
		PeriodEnd:    endTime,
	}

	// 简单的最后点击归因模型
	for _, conv := range conversionEvents {
		// 找到转化前的最后一次点击
		var lastClick *types.MarketingEvent
		for _, click := range clickEvents {
			if click.UserID == conv.UserID && click.Timestamp.Before(conv.Timestamp) {
				if lastClick == nil || click.Timestamp.After(lastClick.Timestamp) {
					lastClick = &click
				}
			}
		}

		if lastClick != nil {
			platform := lastClick.Platform
			if analysis.Touchpoints[platform] == nil {
				analysis.Touchpoints[platform] = &TouchpointStats{
					Platform: platform,
				}
			}
			analysis.Touchpoints[platform].Conversions++
		}
	}

	// 计算转化率
	for _, tp := range analysis.Touchpoints {
		if analysis.Conversions > 0 {
			tp.ConversionRate = float64(tp.Conversions) / float64(analysis.Conversions) * 100
		}
	}

	return analysis, nil
}

// CohortAnalysis 群组分析
type CohortAnalysis struct {
	Cohorts     map[string]CohortData `json:"cohorts"`
	PeriodStart time.Time             `json:"period_start"`
	PeriodEnd   time.Time             `json:"period_end"`
}

// CohortData 群组数据
type CohortData struct {
	Size      int                `json:"size"`
	Retention map[string]float64 `json:"retention"`
	Activity  map[string]int     `json:"activity"`
}

// UserProfile 用户画像
type UserProfile struct {
	UserID           uuid.UUID         `json:"user_id"`
	ProjectID        uuid.UUID         `json:"project_id"`
	EventCount       int               `json:"event_count"`
	EventTypes       map[string]int    `json:"event_types"`
	PlatformActivity map[string]int    `json:"platform_activity"`
}

// AttributionAnalysis 归因分析
type AttributionAnalysis struct {
	Model        string                    `json:"model"`
	Conversions  int                       `json:"conversions"`
	Touchpoints  map[string]*TouchpointStats `json:"touchpoints"`
	PeriodStart  time.Time                 `json:"period_start"`
	PeriodEnd    time.Time                 `json:"period_end"`
}

// TouchpointStats 触点统计
type TouchpointStats struct {
	Platform       string  `json:"platform"`
	Conversions    int     `json:"conversions"`
	ConversionRate float64 `json:"conversion_rate"`
}
