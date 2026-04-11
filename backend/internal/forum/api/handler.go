// Package api provides HTTP handlers for forum API
package api

import (
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/forum/service"
	"gaas-platform/backend/internal/forum/types"

	"github.com/gin-gonic/gin"
)

// Handler handles forum API requests
type Handler struct {
	service service.ForumService
}

// NewHandler creates a new forum handler
func NewHandler(service service.ForumService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers forum routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Post routes
	posts := router.Group("/posts")
	{
		posts.GET("", h.ListPosts)
		posts.POST("", h.CreatePost)
		posts.GET("/:id", h.GetPost)
		posts.PUT("/:id", h.UpdatePost)
		posts.DELETE("/:id", h.DeletePost)
		posts.POST("/:id/like", h.LikePost)
		posts.DELETE("/:id/like", h.UnlikePost)
		posts.POST("/:id/favorite", h.FavoritePost)
		posts.DELETE("/:id/favorite", h.UnfavoritePost)
	}

	// Category routes
	categories := router.Group("/categories")
	{
		categories.GET("", h.ListCategories)
		categories.POST("", h.CreateCategory)
		categories.GET("/:id", h.GetCategory)
		categories.PUT("/:id", h.UpdateCategory)
		categories.DELETE("/:id", h.DeleteCategory)
	}

	// Tag routes
	tags := router.Group("/tags")
	{
		tags.GET("", h.ListTags)
	}

	// Comment routes
	comments := router.Group("/comments")
	{
		comments.GET("", h.ListComments)
		comments.POST("", h.CreateComment)
		comments.GET("/:id", h.GetComment)
		comments.PUT("/:id", h.UpdateComment)
		comments.DELETE("/:id", h.DeleteComment)
		comments.POST("/:id/like", h.LikeComment)
		comments.DELETE("/:id/like", h.UnlikeComment)
		comments.POST("/:id/dislike", h.DislikeComment)
		comments.DELETE("/:id/dislike", h.UndislikeComment)
	}

	// User interaction routes
	users := router.Group("/users")
	{
		users.POST("/:id/follow", h.FollowUser)
		users.DELETE("/:id/follow", h.UnfollowUser)
		users.GET("/:id/followers", h.ListFollowers)
		users.GET("/:id/following", h.ListFollowing)
		users.GET("/:id/stats", h.GetUserStats)
	}

	// Private message routes
	messages := router.Group("/messages")
	{
		messages.GET("", h.ListMessages)
		messages.POST("", h.SendMessage)
		messages.GET("/conversations", h.ListConversations)
		messages.POST("/:id/read", h.MarkMessageAsRead)
		messages.GET("/unread/count", h.CountUnreadMessages)
	}

	// Report routes
	reports := router.Group("/reports")
	{
		reports.GET("", h.ListReports)
		reports.POST("", h.CreateReport)
		reports.GET("/:id", h.GetReport)
		reports.POST("/:id/handle", h.HandleReport)
	}

	// Notification routes
	notifications := router.Group("/notifications")
	{
		notifications.GET("", h.ListNotifications)
		notifications.POST("/:id/read", h.MarkNotificationAsRead)
		notifications.POST("/read-all", h.MarkAllNotificationsAsRead)
		notifications.GET("/unread/count", h.CountUnreadNotifications)
	}

	// Search route
	router.GET("/search", h.Search)

	// Moderation routes (admin only)
	moderation := router.Group("/moderation")
	{
		moderation.POST("/content", h.ModerateContent)
		moderation.POST("/posts/:id/pin", h.PinPost)
		moderation.POST("/posts/:id/essence", h.SetEssence)
		moderation.POST("/posts/:id/lock", h.LockPost)
		moderation.POST("/users/:id/ban", h.BanUser)
		moderation.POST("/users/:id/unban", h.UnbanUser)
	}
}

// CreatePost creates a new post
func (h *Handler) CreatePost(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	userName := c.GetString("userName")
	userAvatar := c.GetString("userAvatar")

	var req types.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	post, err := h.service.CreatePost(c.Request.Context(), userID, userName, userAvatar, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": post})
}

// GetPost gets a post by ID
func (h *Handler) GetPost(c *gin.Context) {
	postID := c.Param("id")
	userID := getUserID(c)

	post, err := h.service.GetPost(c.Request.Context(), postID, userID)
	if err != nil {
		if err == service.ErrPostNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "post not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": post})
}

// UpdatePost updates a post
func (h *Handler) UpdatePost(c *gin.Context) {
	postID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req types.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	post, err := h.service.UpdatePost(c.Request.Context(), postID, userID, &req)
	if err != nil {
		if err == service.ErrPostNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "post not found"})
			return
		}
		if err == service.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "unauthorized"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": post})
}

// DeletePost deletes a post
func (h *Handler) DeletePost(c *gin.Context) {
	postID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	isAdmin := c.GetBool("isAdmin")

	if err := h.service.DeletePost(c.Request.Context(), postID, userID, isAdmin); err != nil {
		if err == service.ErrPostNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "post not found"})
			return
		}
		if err == service.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "unauthorized"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "post deleted"})
}

// ListPosts lists posts with filters
func (h *Handler) ListPosts(c *gin.Context) {
	var req types.ListPostsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	userID := getUserID(c)

	posts, err := h.service.ListPosts(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": posts})
}

// CreateCategory creates a new category
func (h *Handler) CreateCategory(c *gin.Context) {
	var req types.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	category, err := h.service.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": category})
}

// GetCategory gets a category by ID
func (h *Handler) GetCategory(c *gin.Context) {
	categoryID := c.Param("id")

	category, err := h.service.GetCategory(c.Request.Context(), categoryID)
	if err != nil {
		if err == service.ErrCategoryNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "category not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": category})
}

// ListCategories lists all categories
func (h *Handler) ListCategories(c *gin.Context) {
	categories, err := h.service.ListCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": categories})
}

// UpdateCategory updates a category
func (h *Handler) UpdateCategory(c *gin.Context) {
	categoryID := c.Param("id")

	var req types.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	category, err := h.service.UpdateCategory(c.Request.Context(), categoryID, &req)
	if err != nil {
		if err == service.ErrCategoryNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "category not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": category})
}

// DeleteCategory deletes a category
func (h *Handler) DeleteCategory(c *gin.Context) {
	categoryID := c.Param("id")

	if err := h.service.DeleteCategory(c.Request.Context(), categoryID); err != nil {
		if err == service.ErrCategoryNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "category not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "category deleted"})
}

// ListTags lists popular tags
func (h *Handler) ListTags(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	tags, err := h.service.ListTags(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tags})
}

// CreateComment creates a new comment
func (h *Handler) CreateComment(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	userName := c.GetString("userName")
	userAvatar := c.GetString("userAvatar")

	var req types.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	comment, err := h.service.CreateComment(c.Request.Context(), userID, userName, userAvatar, &req)
	if err != nil {
		if err == service.ErrPostNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "post not found"})
			return
		}
		if err == service.ErrPostLocked {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "post is locked"})
			return
		}
		if err == service.ErrUserBanned {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "user is banned"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": comment})
}

// GetComment gets a comment by ID
func (h *Handler) GetComment(c *gin.Context) {
	commentID := c.Param("id")

	comment, err := h.service.GetComment(c.Request.Context(), commentID)
	if err != nil {
		if err == service.ErrCommentNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "comment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": comment})
}

// UpdateComment updates a comment
func (h *Handler) UpdateComment(c *gin.Context) {
	commentID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req types.UpdateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	comment, err := h.service.UpdateComment(c.Request.Context(), commentID, userID, &req)
	if err != nil {
		if err == service.ErrCommentNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "comment not found"})
			return
		}
		if err == service.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "unauthorized"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": comment})
}

// DeleteComment deletes a comment
func (h *Handler) DeleteComment(c *gin.Context) {
	commentID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	isAdmin := c.GetBool("isAdmin")

	if err := h.service.DeleteComment(c.Request.Context(), commentID, userID, isAdmin); err != nil {
		if err == service.ErrCommentNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "comment not found"})
			return
		}
		if err == service.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "unauthorized"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "comment deleted"})
}

// ListComments lists comments for a post
func (h *Handler) ListComments(c *gin.Context) {
	var req types.ListCommentsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if req.PostID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "post_id is required"})
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	userID := getUserID(c)

	comments, err := h.service.ListComments(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": comments})
}

// LikePost likes a post
func (h *Handler) LikePost(c *gin.Context) {
	postID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.LikePost(c.Request.Context(), userID, postID); err != nil {
		if err == service.ErrDuplicateLike {
			c.JSON(http.StatusConflict, gin.H{"code": 409, "message": "already liked"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "liked"})
}

// UnlikePost unlikes a post
func (h *Handler) UnlikePost(c *gin.Context) {
	postID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.UnlikePost(c.Request.Context(), userID, postID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "unliked"})
}

// FavoritePost favorites a post
func (h *Handler) FavoritePost(c *gin.Context) {
	postID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.FavoritePost(c.Request.Context(), userID, postID); err != nil {
		if err == service.ErrDuplicateFavorite {
			c.JSON(http.StatusConflict, gin.H{"code": 409, "message": "already favorited"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "favorited"})
}

// UnfavoritePost unfavorites a post
func (h *Handler) UnfavoritePost(c *gin.Context) {
	postID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.UnfavoritePost(c.Request.Context(), userID, postID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "unfavorited"})
}

// LikeComment likes a comment
func (h *Handler) LikeComment(c *gin.Context) {
	commentID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.LikeComment(c.Request.Context(), userID, commentID); err != nil {
		if err == service.ErrDuplicateLike {
			c.JSON(http.StatusConflict, gin.H{"code": 409, "message": "already liked"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "liked"})
}

// UnlikeComment unlikes a comment
func (h *Handler) UnlikeComment(c *gin.Context) {
	commentID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.UnlikeComment(c.Request.Context(), userID, commentID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "unliked"})
}

// DislikeComment dislikes a comment
func (h *Handler) DislikeComment(c *gin.Context) {
	commentID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.DislikeComment(c.Request.Context(), userID, commentID); err != nil {
		if err == service.ErrDuplicateLike {
			c.JSON(http.StatusConflict, gin.H{"code": 409, "message": "already disliked"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "disliked"})
}

// UndislikeComment undislikes a comment
func (h *Handler) UndislikeComment(c *gin.Context) {
	commentID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.UndislikeComment(c.Request.Context(), userID, commentID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "undisliked"})
}

// FollowUser follows a user
func (h *Handler) FollowUser(c *gin.Context) {
	targetUserID := c.Param("id")
	followerID := getUserID(c)
	if followerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	req := &types.FollowRequest{UserID: targetUserID}
	if err := h.service.FollowUser(c.Request.Context(), followerID, req); err != nil {
		if err == service.ErrSelfFollow {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "cannot follow yourself"})
			return
		}
		if err == service.ErrDuplicateFollow {
			c.JSON(http.StatusConflict, gin.H{"code": 409, "message": "already following"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "followed"})
}

// UnfollowUser unfollows a user
func (h *Handler) UnfollowUser(c *gin.Context) {
	targetUserID := c.Param("id")
	followerID := getUserID(c)
	if followerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.UnfollowUser(c.Request.Context(), followerID, targetUserID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "unfollowed"})
}

// ListFollowers lists followers
func (h *Handler) ListFollowers(c *gin.Context) {
	userID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	followers, total, err := h.service.ListFollowers(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": followers,
		"meta": gin.H{
			"total": total,
			"page":  page,
		},
	})
}

// ListFollowing lists following
func (h *Handler) ListFollowing(c *gin.Context) {
	userID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	following, total, err := h.service.ListFollowing(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": following,
		"meta": gin.H{
			"total": total,
			"page":  page,
		},
	})
}

// GetUserStats gets user statistics
func (h *Handler) GetUserStats(c *gin.Context) {
	userID := c.Param("id")

	stats, err := h.service.GetUserStats(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": stats})
}

// SendMessage sends a private message
func (h *Handler) SendMessage(c *gin.Context) {
	senderID := getUserID(c)
	if senderID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	senderName := c.GetString("userName")

	var req types.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	message, err := h.service.SendMessage(c.Request.Context(), senderID, senderName, &req)
	if err != nil {
		if err == service.ErrSelfMessage {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "cannot message yourself"})
			return
		}
		if err == service.ErrUserBanned {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "user is banned"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": message})
}

// ListMessages lists messages between two users
func (h *Handler) ListMessages(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	otherUserID := c.Query("user_id")
	if otherUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "user_id is required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	messages, err := h.service.ListMessages(c.Request.Context(), userID, otherUserID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": messages})
}

// ListConversations lists conversation partners
func (h *Handler) ListConversations(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	conversations, err := h.service.ListConversations(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": conversations})
}

// MarkMessageAsRead marks a message as read
func (h *Handler) MarkMessageAsRead(c *gin.Context) {
	messageID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.MarkMessageAsRead(c.Request.Context(), messageID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "marked as read"})
}

// CountUnreadMessages counts unread messages
func (h *Handler) CountUnreadMessages(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	count, err := h.service.CountUnreadMessages(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"count": count}})
}

// CreateReport creates a report
func (h *Handler) CreateReport(c *gin.Context) {
	reporterID := getUserID(c)
	if reporterID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req types.ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	report, err := h.service.CreateReport(c.Request.Context(), reporterID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": report})
}

// GetReport gets a report
func (h *Handler) GetReport(c *gin.Context) {
	reportID := c.Param("id")

	report, err := h.service.GetReport(c.Request.Context(), reportID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": report})
}

// ListReports lists reports
func (h *Handler) ListReports(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	reports, total, err := h.service.ListReports(c.Request.Context(), status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": reports,
		"meta": gin.H{
			"total": total,
			"page":  page,
		},
	})
}

// HandleReport handles a report
func (h *Handler) HandleReport(c *gin.Context) {
	reportID := c.Param("id")
	handlerID := getUserID(c)
	if handlerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req struct {
		Note   string `json:"note"`
		Action string `json:"action"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.HandleReport(c.Request.Context(), reportID, handlerID, req.Note, req.Action); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "report handled"})
}

// ModerateContent moderates content
func (h *Handler) ModerateContent(c *gin.Context) {
	var req types.ModerateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	result, err := h.service.ModerateContent(c.Request.Context(), req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

// PinPost pins or unpins a post
func (h *Handler) PinPost(c *gin.Context) {
	postID := c.Param("id")

	var req types.PinPostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.PinPost(c.Request.Context(), postID, req.IsPinned); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "post pin status updated"})
}

// SetEssence sets or unsets essence status
func (h *Handler) SetEssence(c *gin.Context) {
	postID := c.Param("id")

	var req types.EssencePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.SetEssence(c.Request.Context(), postID, req.IsEssence); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "post essence status updated"})
}

// LockPost locks or unlocks a post
func (h *Handler) LockPost(c *gin.Context) {
	postID := c.Param("id")

	var req types.LockPostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.LockPost(c.Request.Context(), postID, req.IsLocked); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "post lock status updated"})
}

// BanUser bans a user
func (h *Handler) BanUser(c *gin.Context) {
	userID := c.Param("id")
	bannedBy := getUserID(c)
	if bannedBy == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req struct {
		Reason   string `json:"reason"`
		Duration *int   `json:"duration_minutes"` // nil for permanent
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	var duration *time.Duration
	if req.Duration != nil {
		d := time.Duration(*req.Duration) * time.Minute
		duration = &d
	}

	if err := h.service.BanUser(c.Request.Context(), userID, req.Reason, bannedBy, duration); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "user banned"})
}

// UnbanUser unbans a user
func (h *Handler) UnbanUser(c *gin.Context) {
	banID := c.Param("id")
	unbannedBy := getUserID(c)
	if unbannedBy == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.UnbanUser(c.Request.Context(), banID, unbannedBy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "user unbanned"})
}

// ListNotifications lists notifications
func (h *Handler) ListNotifications(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	notifications, total, err := h.service.ListNotifications(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": notifications,
		"meta": gin.H{
			"total": total,
			"page":  page,
		},
	})
}

// MarkNotificationAsRead marks a notification as read
func (h *Handler) MarkNotificationAsRead(c *gin.Context) {
	notificationID := c.Param("id")
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.MarkNotificationAsRead(c.Request.Context(), notificationID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "marked as read"})
}

// MarkAllNotificationsAsRead marks all notifications as read
func (h *Handler) MarkAllNotificationsAsRead(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	if err := h.service.MarkAllNotificationsAsRead(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "all marked as read"})
}

// CountUnreadNotifications counts unread notifications
func (h *Handler) CountUnreadNotifications(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	count, err := h.service.CountUnreadNotifications(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"count": count}})
}

// Search searches posts and comments
func (h *Handler) Search(c *gin.Context) {
	var req types.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if req.Type == "" {
		req.Type = "all"
	}

	result, err := h.service.Search(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

// Helper functions
func getUserID(c *gin.Context) string {
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		return userID
	}
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}
