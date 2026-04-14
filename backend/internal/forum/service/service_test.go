// Package service provides forum service tests
package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"gaas-platform/backend/internal/forum/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockForumRepository is a mock implementation of ForumRepository
type MockForumRepository struct {
	mock.Mock
}

func (m *MockForumRepository) CreatePost(ctx context.Context, post *types.Post) error {
	args := m.Called(ctx, post)
	return args.Error(0)
}

func (m *MockForumRepository) GetPostByID(ctx context.Context, id string) (*types.Post, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Post), args.Error(1)
}

func (m *MockForumRepository) UpdatePost(ctx context.Context, post *types.Post) error {
	args := m.Called(ctx, post)
	return args.Error(0)
}

func (m *MockForumRepository) DeletePost(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockForumRepository) ListPosts(ctx context.Context, req *types.ListPostsRequest) ([]types.Post, int64, error) {
	args := m.Called(ctx, req)
	return args.Get(0).([]types.Post), args.Get(1).(int64), args.Error(2)
}

func (m *MockForumRepository) IncrementViewCount(ctx context.Context, postID string) error {
	args := m.Called(ctx, postID)
	return args.Error(0)
}

func (m *MockForumRepository) IncrementCommentCount(ctx context.Context, postID string, delta int) error {
	args := m.Called(ctx, postID, delta)
	return args.Error(0)
}

func (m *MockForumRepository) CreateCategory(ctx context.Context, category *types.Category) error {
	args := m.Called(ctx, category)
	return args.Error(0)
}

func (m *MockForumRepository) GetCategoryByID(ctx context.Context, id string) (*types.Category, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Category), args.Error(1)
}

func (m *MockForumRepository) ListCategories(ctx context.Context) ([]types.Category, error) {
	args := m.Called(ctx)
	return args.Get(0).([]types.Category), args.Error(1)
}

func (m *MockForumRepository) UpdateCategory(ctx context.Context, category *types.Category) error {
	args := m.Called(ctx, category)
	return args.Error(0)
}

func (m *MockForumRepository) DeleteCategory(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockForumRepository) GetOrCreateTags(ctx context.Context, names []string) ([]types.Tag, error) {
	args := m.Called(ctx, names)
	return args.Get(0).([]types.Tag), args.Error(1)
}

func (m *MockForumRepository) ListTags(ctx context.Context, limit int) ([]types.Tag, error) {
	args := m.Called(ctx, limit)
	return args.Get(0).([]types.Tag), args.Error(1)
}

func (m *MockForumRepository) CreateComment(ctx context.Context, comment *types.Comment) error {
	args := m.Called(ctx, comment)
	return args.Error(0)
}

func (m *MockForumRepository) GetCommentByID(ctx context.Context, id string) (*types.Comment, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Comment), args.Error(1)
}

func (m *MockForumRepository) UpdateComment(ctx context.Context, comment *types.Comment) error {
	args := m.Called(ctx, comment)
	return args.Error(0)
}

func (m *MockForumRepository) DeleteComment(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockForumRepository) ListComments(ctx context.Context, req *types.ListCommentsRequest) ([]types.Comment, int64, error) {
	args := m.Called(ctx, req)
	return args.Get(0).([]types.Comment), args.Get(1).(int64), args.Error(2)
}

func (m *MockForumRepository) ListReplies(ctx context.Context, parentID string) ([]types.Comment, error) {
	args := m.Called(ctx, parentID)
	return args.Get(0).([]types.Comment), args.Error(1)
}

func (m *MockForumRepository) CreateInteraction(ctx context.Context, interaction *types.UserInteraction) error {
	args := m.Called(ctx, interaction)
	return args.Error(0)
}

func (m *MockForumRepository) DeleteInteraction(ctx context.Context, userID, targetID, action string) error {
	args := m.Called(ctx, userID, targetID, action)
	return args.Error(0)
}

func (m *MockForumRepository) HasInteracted(ctx context.Context, userID, targetID, action string) (bool, error) {
	args := m.Called(ctx, userID, targetID, action)
	return args.Bool(0), args.Error(1)
}

func (m *MockForumRepository) CountInteractions(ctx context.Context, targetID, action string) (int64, error) {
	args := m.Called(ctx, targetID, action)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockForumRepository) CreateFollow(ctx context.Context, follow *types.Follow) error {
	args := m.Called(ctx, follow)
	return args.Error(0)
}

func (m *MockForumRepository) DeleteFollow(ctx context.Context, followerID, followingID string) error {
	args := m.Called(ctx, followerID, followingID)
	return args.Error(0)
}

func (m *MockForumRepository) IsFollowing(ctx context.Context, followerID, followingID string) (bool, error) {
	args := m.Called(ctx, followerID, followingID)
	return args.Bool(0), args.Error(1)
}

func (m *MockForumRepository) ListFollowers(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	return args.Get(0).([]string), args.Get(1).(int64), args.Error(2)
}

func (m *MockForumRepository) ListFollowing(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	return args.Get(0).([]string), args.Get(1).(int64), args.Error(2)
}

func (m *MockForumRepository) CountFollowers(ctx context.Context, userID string) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockForumRepository) CountFollowing(ctx context.Context, userID string) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockForumRepository) CreateMessage(ctx context.Context, message *types.PrivateMessage) error {
	args := m.Called(ctx, message)
	return args.Error(0)
}

func (m *MockForumRepository) GetMessageByID(ctx context.Context, id string) (*types.PrivateMessage, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.PrivateMessage), args.Error(1)
}

func (m *MockForumRepository) ListMessages(ctx context.Context, userID1, userID2 string, page, pageSize int) ([]types.PrivateMessage, int64, error) {
	args := m.Called(ctx, userID1, userID2, page, pageSize)
	return args.Get(0).([]types.PrivateMessage), args.Get(1).(int64), args.Error(2)
}

func (m *MockForumRepository) ListConversations(ctx context.Context, userID string) ([]string, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockForumRepository) MarkMessageAsRead(ctx context.Context, messageID string) error {
	args := m.Called(ctx, messageID)
	return args.Error(0)
}

func (m *MockForumRepository) CountUnreadMessages(ctx context.Context, userID string) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockForumRepository) CreateReport(ctx context.Context, report *types.Report) error {
	args := m.Called(ctx, report)
	return args.Error(0)
}

func (m *MockForumRepository) GetReportByID(ctx context.Context, id string) (*types.Report, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Report), args.Error(1)
}

func (m *MockForumRepository) ListReports(ctx context.Context, status string, page, pageSize int) ([]types.Report, int64, error) {
	args := m.Called(ctx, status, page, pageSize)
	return args.Get(0).([]types.Report), args.Get(1).(int64), args.Error(2)
}

func (m *MockForumRepository) UpdateReport(ctx context.Context, report *types.Report) error {
	args := m.Called(ctx, report)
	return args.Error(0)
}

func (m *MockForumRepository) CreateSensitiveWord(ctx context.Context, word *types.SensitiveWord) error {
	args := m.Called(ctx, word)
	return args.Error(0)
}

func (m *MockForumRepository) ListSensitiveWords(ctx context.Context) ([]types.SensitiveWord, error) {
	args := m.Called(ctx)
	return args.Get(0).([]types.SensitiveWord), args.Error(1)
}

func (m *MockForumRepository) DeleteSensitiveWord(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockForumRepository) CreateUserBan(ctx context.Context, ban *types.UserBan) error {
	args := m.Called(ctx, ban)
	return args.Error(0)
}

func (m *MockForumRepository) GetActiveBan(ctx context.Context, userID string) (*types.UserBan, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.UserBan), args.Error(1)
}

func (m *MockForumRepository) UnbanUser(ctx context.Context, banID, unbannedBy string) error {
	args := m.Called(ctx, banID, unbannedBy)
	return args.Error(0)
}

func (m *MockForumRepository) CreateNotification(ctx context.Context, notification *types.Notification) error {
	args := m.Called(ctx, notification)
	return args.Error(0)
}

func (m *MockForumRepository) ListNotifications(ctx context.Context, userID string, page, pageSize int) ([]types.Notification, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	return args.Get(0).([]types.Notification), args.Get(1).(int64), args.Error(2)
}

func (m *MockForumRepository) GetNotificationByID(ctx context.Context, notificationID string) (*types.Notification, error) {
	args := m.Called(ctx, notificationID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Notification), args.Error(1)
}

func (m *MockForumRepository) MarkNotificationAsRead(ctx context.Context, notificationID string) error {
	args := m.Called(ctx, notificationID)
	return args.Error(0)
}

func (m *MockForumRepository) MarkAllNotificationsAsRead(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockForumRepository) CountUnreadNotifications(ctx context.Context, userID string) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockForumRepository) CreateMention(ctx context.Context, mention *types.Mention) error {
	args := m.Called(ctx, mention)
	return args.Error(0)
}

func (m *MockForumRepository) GetUserIDByName(ctx context.Context, name string) (string, error) {
	args := m.Called(ctx, name)
	return args.String(0), args.Error(1)
}

func (m *MockForumRepository) SearchPosts(ctx context.Context, keyword string, page, pageSize int) ([]types.Post, int64, error) {
	args := m.Called(ctx, keyword, page, pageSize)
	return args.Get(0).([]types.Post), args.Get(1).(int64), args.Error(2)
}

func (m *MockForumRepository) SearchComments(ctx context.Context, keyword string, page, pageSize int) ([]types.Comment, int64, error) {
	args := m.Called(ctx, keyword, page, pageSize)
	return args.Get(0).([]types.Comment), args.Get(1).(int64), args.Error(2)
}

func (m *MockForumRepository) GetUserStats(ctx context.Context, userID string) (*types.UserStatsResponse, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.UserStatsResponse), args.Error(1)
}

func (m *MockForumRepository) CheckSensitiveContent(ctx context.Context, content string) ([]string, error) {
	args := m.Called(ctx, content)
	return args.Get(0).([]string), args.Error(1)
}

func TestCreatePost(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	req := &types.CreatePostRequest{
		Title:   "Test Post Title",
		Content: "This is a test post content with sufficient length.",
		Tags:    []string{"test", "golang"},
	}

	// Mock expectations
	mockRepo.On("GetActiveBan", ctx, "user123").Return(nil, errors.New("not banned"))
	mockRepo.On("CheckSensitiveContent", ctx, req.Content).Return([]string{}, nil)
	mockRepo.On("GetOrCreateTags", ctx, req.Tags).Return([]types.Tag{
		{ID: "tag1", Name: "test"},
		{ID: "tag2", Name: "golang"},
	}, nil)
	mockRepo.On("CreatePost", ctx, mock.AnythingOfType("*types.Post")).Return(nil)
	mockRepo.On("HasInteracted", ctx, "user123", mock.AnythingOfType("string"), "like").Return(false, nil)
	mockRepo.On("HasInteracted", ctx, "user123", mock.AnythingOfType("string"), "favorite").Return(false, nil)

	// Execute
	post, err := svc.CreatePost(ctx, "user123", "Test User", "", req)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, post)
	assert.Equal(t, req.Title, post.Title)
	assert.Equal(t, req.Content, post.Content)
	assert.Equal(t, "user123", post.AuthorID)
	assert.Equal(t, "Test User", post.AuthorName)

	mockRepo.AssertExpectations(t)
}

func TestCreatePost_BannedUser(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	req := &types.CreatePostRequest{
		Title:   "Test Post",
		Content: "This is a test post content with sufficient length.",
	}

	// Mock expectations - user is banned
	mockRepo.On("GetActiveBan", ctx, "banned_user").Return(&types.UserBan{
		ID:     "ban1",
		UserID: "banned_user",
	}, nil)

	// Execute
	post, err := svc.CreatePost(ctx, "banned_user", "Banned User", "", req)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, ErrUserBanned, err)
	assert.Nil(t, post)

	mockRepo.AssertExpectations(t)
}

func TestGetPost(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	postID := "post123"
	expectedPost := &types.Post{
		ID:         postID,
		Title:      "Test Post",
		Content:    "Test Content",
		AuthorID:   "user123",
		CategoryID: "cat123",
		Status:     types.PostStatusPublished,
	}

	// Mock expectations
	mockRepo.On("GetPostByID", ctx, postID).Return(expectedPost, nil)
	mockRepo.On("IncrementViewCount", ctx, postID).Return(nil)
	mockRepo.On("HasInteracted", ctx, "viewer123", postID, "like").Return(false, nil)
	mockRepo.On("HasInteracted", ctx, "viewer123", postID, "favorite").Return(false, nil)
	mockRepo.On("GetCategoryByID", ctx, "cat123").Return(&types.Category{ID: "cat123", Name: "Test Category"}, nil)

	// Execute
	post, err := svc.GetPost(ctx, postID, "viewer123")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, post)
	assert.Equal(t, expectedPost.Title, post.Title)

	mockRepo.AssertExpectations(t)
}

func TestLikePost(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	userID := "user123"
	postID := "post123"

	// Mock expectations
	mockRepo.On("HasInteracted", ctx, userID, postID, "like").Return(false, nil)
	mockRepo.On("CreateInteraction", ctx, mock.AnythingOfType("*types.UserInteraction")).Return(nil)
	mockRepo.On("GetPostByID", ctx, postID).Return(&types.Post{
		ID:        postID,
		LikeCount: 0,
	}, nil)
	mockRepo.On("UpdatePost", ctx, mock.AnythingOfType("*types.Post")).Return(nil)

	// Execute
	err := svc.LikePost(ctx, userID, postID)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestLikePost_AlreadyLiked(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	userID := "user123"
	postID := "post123"

	// Mock expectations - already liked
	mockRepo.On("HasInteracted", ctx, userID, postID, "like").Return(true, nil)

	// Execute
	err := svc.LikePost(ctx, userID, postID)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, ErrDuplicateLike, err)

	mockRepo.AssertExpectations(t)
}

func TestFollowUser(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	followerID := "user123"
	followingID := "user456"

	req := &types.FollowRequest{UserID: followingID}

	// Mock expectations
	mockRepo.On("IsFollowing", ctx, followerID, followingID).Return(false, nil)
	mockRepo.On("CreateFollow", ctx, mock.AnythingOfType("*types.Follow")).Return(nil)
	mockRepo.On("CreateNotification", ctx, mock.AnythingOfType("*types.Notification")).Return(nil)

	// Execute
	err := svc.FollowUser(ctx, followerID, req)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestFollowUser_SelfFollow(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	userID := "user123"
	req := &types.FollowRequest{UserID: userID}

	// Execute
	err := svc.FollowUser(ctx, userID, req)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, ErrSelfFollow, err)
}

func TestModerateContent(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	content := "This is a clean post without any sensitive words."

	// Mock expectations
	mockRepo.On("CheckSensitiveContent", ctx, content).Return([]string{}, nil)

	// Execute
	result, err := svc.ModerateContent(ctx, content)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.IsSafe)
	assert.Equal(t, 1.0, result.Score)

	mockRepo.AssertExpectations(t)
}

func TestModerateContent_WithViolations(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	content := "This post contains badword1 and badword2."

	// Mock expectations
	mockRepo.On("CheckSensitiveContent", ctx, content).Return([]string{"badword1", "badword2"}, nil)

	// Execute
	result, err := svc.ModerateContent(ctx, content)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.False(t, result.IsSafe)
	assert.Less(t, result.Score, 1.0)
	assert.Len(t, result.Violations, 2)

	mockRepo.AssertExpectations(t)
}

func TestSearch(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	req := &types.SearchRequest{
		Keyword:  "test",
		Type:     "post",
		Page:     1,
		PageSize: 20,
	}

	// Mock expectations
	mockRepo.On("SearchPosts", ctx, "test", 1, 20).Return([]types.Post{
		{ID: "post1", Title: "Test Post 1"},
		{ID: "post2", Title: "Test Post 2"},
	}, int64(2), nil)

	// Execute
	result, err := svc.Search(ctx, req)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result.Posts, 2)
	assert.Equal(t, int64(2), result.Total)

	mockRepo.AssertExpectations(t)
}

func TestBanUser(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	userID := "user123"
	reason := "Violation of community guidelines"
	bannedBy := "admin456"
	duration := 24 * time.Hour

	// Mock expectations
	mockRepo.On("CreateUserBan", ctx, mock.AnythingOfType("*types.UserBan")).Return(nil)

	// Execute
	err := svc.BanUser(ctx, userID, reason, bannedBy, &duration)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestBanUser_Permanent(t *testing.T) {
	mockRepo := new(MockForumRepository)
	svc := NewForumService(mockRepo)
	ctx := context.Background()

	userID := "user123"
	reason := "Severe violation"
	bannedBy := "admin456"

	// Mock expectations
	mockRepo.On("CreateUserBan", ctx, mock.MatchedBy(func(ban *types.UserBan) bool {
		return ban.UserID == userID &&
			ban.Reason == reason &&
			ban.BannedBy == bannedBy &&
			ban.IsPermanent == true
	})).Return(nil)

	// Execute
	err := svc.BanUser(ctx, userID, reason, bannedBy, nil)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
