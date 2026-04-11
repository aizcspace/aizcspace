package social

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/marketing/types"
	"gaas-platform/backend/internal/marketing/repository"

	"github.com/google/uuid"
)

// PlatformClient 社交媒体平台客户端接口
type PlatformClient interface {
	Publish(ctx context.Context, content string, options map[string]interface{}) (string, error)
	GetMetrics(ctx context.Context, postID string) (*PostMetrics, error)
}

// PostMetrics 帖子指标
type PostMetrics struct {
	Impressions int
	Clicks      int
	Likes       int
	Shares      int
	Comments    int
}

// Scheduler 社交媒体排期服务
type Scheduler struct {
	repo           repository.Repository
	clients        map[types.SocialPlatform]PlatformClient
	logger         *slog.Logger
	cronService    CronService
}

// CronService 定时任务服务接口
type CronService interface {
	ScheduleJob(runAt time.Time, job func()) (string, error)
	CancelJob(jobID string) error
}

// NewScheduler 创建新的排期服务
func NewScheduler(repo repository.Repository, cronService CronService, logger *slog.Logger) *Scheduler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Scheduler{
		repo:        repo,
		clients:     make(map[types.SocialPlatform]PlatformClient),
		logger:      logger,
		cronService: cronService,
	}
}

// RegisterClient 注册平台客户端
func (s *Scheduler) RegisterClient(platform types.SocialPlatform, client PlatformClient) {
	s.clients[platform] = client
}

// SchedulePost 排期发布内容
func (s *Scheduler) SchedulePost(ctx context.Context, post *types.ScheduledPost) error {
	s.logger.Info("scheduling post", "platforms", post.Platforms, "scheduled_at", post.ScheduledAt)

	// 保存到数据库
	post.Status = types.PostStatusPending
	if err := s.repo.CreateScheduledPost(ctx, post); err != nil {
		return fmt.Errorf("failed to create scheduled post: %w", err)
	}

	// 创建定时任务
	jobID, err := s.cronService.ScheduleJob(post.ScheduledAt, func() {
		s.publishPost(context.Background(), post.ID)
	})
	if err != nil {
		s.logger.Error("failed to schedule job", "error", err)
		return fmt.Errorf("failed to schedule job: %w", err)
	}

	post.JobID = jobID
	if err := s.repo.UpdateScheduledPost(ctx, post); err != nil {
		s.logger.Error("failed to update post with job ID", "error", err)
	}

	return nil
}

// publishPost 发布内容到多个平台
func (s *Scheduler) publishPost(ctx context.Context, postID uuid.UUID) {
	s.logger.Info("publishing post", "post_id", postID)

	// 获取帖子
	post, err := s.repo.GetScheduledPost(ctx, postID)
	if err != nil {
		s.logger.Error("failed to get scheduled post", "error", err)
		return
	}

	// 更新状态为发布中
	post.Status = types.PostStatusPublished
	now := time.Now()
	post.PublishedAt = &now

	platformIDs := make(map[string]string)

	// 发布到各个平台
	for _, platform := range post.Platforms {
		client, ok := s.clients[platform]
		if !ok {
			s.logger.Warn("no client registered for platform", "platform", platform)
			continue
		}

		platformID, err := client.Publish(ctx, post.Content, nil)
		if err != nil {
			s.logger.Error("failed to publish to platform",
				"platform", platform,
				"error", err)
			post.Status = types.PostStatusFailed
			post.ErrorMessage = fmt.Sprintf("Failed to publish to %s: %v", platform, err)
			continue
		}

		platformIDs[string(platform)] = platformID
		s.logger.Info("published to platform", "platform", platform, "platform_id", platformID)
	}

	post.PlatformIDs = platformIDs

	// 更新数据库
	if err := s.repo.UpdateScheduledPost(ctx, post); err != nil {
		s.logger.Error("failed to update post status", "error", err)
	}
}

// CancelScheduledPost 取消排期发布
func (s *Scheduler) CancelScheduledPost(ctx context.Context, postID uuid.UUID) error {
	post, err := s.repo.GetScheduledPost(ctx, postID)
	if err != nil {
		return err
	}

	if post.Status != types.PostStatusPending {
		return fmt.Errorf("cannot cancel post with status: %s", post.Status)
	}

	// 取消定时任务
	if post.JobID != "" {
		if err := s.cronService.CancelJob(post.JobID); err != nil {
			s.logger.Error("failed to cancel job", "error", err)
		}
	}

	post.Status = types.PostStatusCancelled
	return s.repo.UpdateScheduledPost(ctx, post)
}

// GetScheduledPost 获取排期发布
func (s *Scheduler) GetScheduledPost(ctx context.Context, postID uuid.UUID) (*types.ScheduledPost, error) {
	return s.repo.GetScheduledPost(ctx, postID)
}

// ListScheduledPosts 列出排期发布
func (s *Scheduler) ListScheduledPosts(ctx context.Context, projectID uuid.UUID, status types.PostStatus, limit, offset int) ([]types.ScheduledPost, int64, error) {
	return s.repo.ListScheduledPosts(ctx, projectID, status, limit, offset)
}

// ProcessPendingPosts 处理待发布的帖子 (由定时任务调用)
func (s *Scheduler) ProcessPendingPosts(ctx context.Context) error {
	posts, err := s.repo.GetPendingPosts(ctx, time.Now())
	if err != nil {
		return err
	}

	for _, post := range posts {
		s.publishPost(ctx, post.ID)
	}

	return nil
}

// Service 社交媒体服务
type Service struct {
	repo      repository.Repository
	scheduler *Scheduler
	logger    *slog.Logger
}

// NewService 创建新的社交媒体服务
func NewService(repo repository.Repository, scheduler *Scheduler, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:      repo,
		scheduler: scheduler,
		logger:    logger,
	}
}

// CreateSocialAccount 创建社交账号
func (s *Service) CreateSocialAccount(ctx context.Context, account *types.SocialAccount) error {
	account.Status = types.AccountStatusActive
	return s.repo.CreateSocialAccount(ctx, account)
}

// GetSocialAccount 获取社交账号
func (s *Service) GetSocialAccount(ctx context.Context, id uuid.UUID) (*types.SocialAccount, error) {
	return s.repo.GetSocialAccount(ctx, id)
}

// ListSocialAccounts 列出社交账号
func (s *Service) ListSocialAccounts(ctx context.Context, projectID uuid.UUID, platform types.SocialPlatform) ([]types.SocialAccount, error) {
	return s.repo.ListSocialAccounts(ctx, projectID, platform)
}

// UpdateSocialAccount 更新社交账号
func (s *Service) UpdateSocialAccount(ctx context.Context, account *types.SocialAccount) error {
	return s.repo.UpdateSocialAccount(ctx, account)
}

// DeleteSocialAccount 删除社交账号
func (s *Service) DeleteSocialAccount(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteSocialAccount(ctx, id)
}

// GetPostMetrics 获取帖子指标
func (s *Service) GetPostMetrics(ctx context.Context, postID uuid.UUID) (map[types.SocialPlatform]*PostMetrics, error) {
	post, err := s.repo.GetScheduledPost(ctx, postID)
	if err != nil {
		return nil, err
	}

	metrics := make(map[types.SocialPlatform]*PostMetrics)

	for _, platform := range post.Platforms {
		client, ok := s.scheduler.clients[platform]
		if !ok {
			continue
		}

		platformID, ok := post.PlatformIDs[string(platform)]
		if !ok {
			continue
		}

		platformMetrics, err := client.GetMetrics(ctx, platformID)
		if err != nil {
			s.logger.Error("failed to get metrics", "platform", platform, "error", err)
			continue
		}

		metrics[platform] = platformMetrics
	}

	return metrics, nil
}

// GetUnifiedInbox 获取统一收件箱 (模拟)
func (s *Service) GetUnifiedInbox(ctx context.Context, projectID uuid.UUID, limit int) ([]InboxMessage, error) {
	// 这里应该集成各个平台的API获取消息
	// 目前返回模拟数据
	return []InboxMessage{
		{
			ID:        uuid.New(),
			Platform:  types.PlatformTwitter,
			Content:   "Great product! When will it be available?",
			Author:    "@user123",
			Timestamp: time.Now().Add(-30 * time.Minute),
			Type:      "mention",
		},
		{
			ID:        uuid.New(),
			Platform:  types.PlatformDiscord,
			Content:   "Can someone help me with the setup?",
			Author:    "discord_user#4567",
			Timestamp: time.Now().Add(-2 * time.Hour),
			Type:      "message",
		},
	}, nil
}

// InboxMessage 收件箱消息
type InboxMessage struct {
	ID        uuid.UUID              `json:"id"`
	Platform  types.SocialPlatform `json:"platform"`
	Content   string                 `json:"content"`
	Author    string                 `json:"author"`
	Timestamp time.Time              `json:"timestamp"`
	Type      string                 `json:"type"` // mention, message, comment
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// ReplyToMessage 回复消息
func (s *Service) ReplyToMessage(ctx context.Context, platform types.SocialPlatform, messageID string, reply string) error {
	// 这里应该调用对应平台的API发送回复
	s.logger.Info("replying to message",
		"platform", platform,
		"message_id", messageID,
		"reply", reply)
	return nil
}

// SchedulePost 排期发布内容
func (s *Service) SchedulePost(ctx context.Context, post *types.ScheduledPost) error {
	if s.scheduler == nil {
		return fmt.Errorf("scheduler not initialized")
	}
	return s.scheduler.SchedulePost(ctx, post)
}

// ListScheduledPosts 列出排期发布
func (s *Service) ListScheduledPosts(ctx context.Context, projectID uuid.UUID, status types.PostStatus, limit, offset int) ([]types.ScheduledPost, int64, error) {
	return s.repo.ListScheduledPosts(ctx, projectID, status, limit, offset)
}

// CancelScheduledPost 取消排期发布
func (s *Service) CancelScheduledPost(ctx context.Context, id uuid.UUID) error {
	post, err := s.repo.GetScheduledPost(ctx, id)
	if err != nil {
		return err
	}

	// 如果有关联的定时任务，取消它
	if post.JobID != "" && s.scheduler != nil {
		if err := s.scheduler.cronService.CancelJob(post.JobID); err != nil {
			s.logger.Error("failed to cancel job", "job_id", post.JobID, "error", err)
		}
	}

	post.Status = types.PostStatusCancelled
	return s.repo.UpdateScheduledPost(ctx, post)
}
