package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// GetUserStaking returns staking information for a user
// GET /admin/users/:user_id/staking
func (h *Handler) GetUserStaking(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "user_id is required"})
		return
	}

	// Query staking info from token stakings table
	type stakingInfo struct {
		TotalAmount      float64 `json:"total_amount"`
		ActiveAmount     float64 `json:"active_amount"`
		MaturedAmount    float64 `json:"matured_amount"`
		RewardAmount     float64 `json:"reward_amount"`
		StakingCount     int     `json:"staking_count"`
		ActiveCount      int     `json:"active_count"`
	}

	var info stakingInfo

	// Calculate total staking amount
	h.db.Raw(`
		SELECT
			COALESCE(SUM(amount), 0) as total_amount,
			COALESCE(SUM(CASE WHEN status = 'active' AND matures_at > ? THEN amount ELSE 0 END), 0) as active_amount,
			COALESCE(SUM(CASE WHEN status = 'matured' OR (status = 'active' AND matures_at <= ?) THEN amount ELSE 0 END), 0) as matured_amount,
			COALESCE(SUM(reward), 0) as reward_amount,
			COUNT(*) as staking_count,
			COUNT(CASE WHEN status = 'active' AND matures_at > ? THEN 1 END) as active_count
		FROM stakings
		WHERE user_id = ?
	`, time.Now(), time.Now(), time.Now(), userID).Scan(&info)

	// Format response for frontend compatibility
	stakingAmountHuman := info.ActiveAmount
	if stakingAmountHuman == 0 {
		stakingAmountHuman = info.TotalAmount
	}

	c.JSON(http.StatusOK, Response{
		Data: gin.H{
			"staking_amount":       info.TotalAmount,
			"staking_amount_human": stakingAmountHuman,
			"active_amount":        info.ActiveAmount,
			"matured_amount":       info.MaturedAmount,
			"reward_amount":        info.RewardAmount,
			"staking_count":        info.StakingCount,
			"active_count":         info.ActiveCount,
			"user_id":              userID,
		},
	})
}

// GetDashboardOverview returns admin dashboard overview data
// GET /admin/dashboard/overview
func (h *Handler) GetDashboardOverview(c *gin.Context) {
	// Get time range from query
	timeRange := c.DefaultQuery("timeRange", "7d")

	// Parse time range
	var since time.Time
	switch timeRange {
	case "24h":
		since = time.Now().Add(-24 * time.Hour)
	case "7d":
		since = time.Now().Add(-7 * 24 * time.Hour)
	case "30d":
		since = time.Now().Add(-30 * 24 * time.Hour)
	default:
		since = time.Now().Add(-7 * 24 * time.Hour)
	}

	// Count statistics
	var stats struct {
		TotalUsers       int64 `json:"total_users"`
		NewUsers         int64 `json:"new_users"`
		TotalProjects    int64 `json:"total_projects"`
		PendingProjects  int64 `json:"pending_projects"`
		ActiveProjects   int64 `json:"active_projects"`
		TotalStaking     float64 `json:"total_staking"`
	}

	// User counts
	h.db.Model(&struct{ ID string }{}).Table("users").Count(&stats.TotalUsers)
	h.db.Model(&struct{ ID string }{}).Table("users").Where("created_at > ?", since).Count(&stats.NewUsers)

	// Project counts
	h.db.Model(&struct{ ID string }{}).Table("projects").Where("deleted_at IS NULL").Count(&stats.TotalProjects)
	h.db.Model(&struct{ ID string }{}).Table("projects").Where("status = ? AND deleted_at IS NULL", "pending").Count(&stats.PendingProjects)
	h.db.Model(&struct{ ID string }{}).Table("projects").Where("status = ? AND deleted_at IS NULL", "active").Count(&stats.ActiveProjects)

	// Total staking
	h.db.Raw("SELECT COALESCE(SUM(amount), 0) FROM stakings WHERE status = 'active'").Scan(&stats.TotalStaking)

	c.JSON(http.StatusOK, Response{
		Data: gin.H{
			"stats":      stats,
			"time_range": timeRange,
			"since":      since,
		},
	})
}

// GetDashboardHealth returns system health status
// GET /admin/dashboard/health
func (h *Handler) GetDashboardHealth(c *gin.Context) {
	// Check database connection
	dbErr := h.db.Exec("SELECT 1").Error
	dbHealthy := dbErr == nil

	// Return health status
	c.JSON(http.StatusOK, Response{
		Data: gin.H{
			"status":    "healthy",
			"database":  dbHealthy,
			"timestamp": time.Now().Unix(),
		},
	})
}

// GetRecentActivity returns recent admin activity
// GET /admin/dashboard/recent-activity
func (h *Handler) GetRecentActivity(c *gin.Context) {
	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	// Get recent audit logs
	type activityItem struct {
		ID        string    `json:"id"`
		Action    string    `json:"action"`
		AdminID   string    `json:"admin_id"`
		Target    string    `json:"target"`
		Detail    string    `json:"detail"`
		CreatedAt time.Time `json:"created_at"`
	}

	var activities []activityItem
	h.db.Raw(`
		SELECT id, action, admin_id, target, detail::text, created_at
		FROM audit_logs
		ORDER BY created_at DESC
		LIMIT ?
	`, limit).Scan(&activities)

	c.JSON(http.StatusOK, Response{
		Data: gin.H{
			"activities": activities,
			"limit":      limit,
		},
	})
}
