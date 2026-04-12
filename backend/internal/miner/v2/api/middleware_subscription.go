// Package api provides HTTP handlers for miner v2 module
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SubscriptionCheckMiddleware validates user subscription before accessing miner features
type SubscriptionCheckMiddleware struct {
	db *gorm.DB
}

// NewSubscriptionCheckMiddleware creates a new subscription check middleware
func NewSubscriptionCheckMiddleware(db *gorm.DB) *SubscriptionCheckMiddleware {
	return &SubscriptionCheckMiddleware{db: db}
}

// MinerEntryConfig represents entry configuration for a feature
type MinerEntryConfig struct {
	ID                     string `gorm:"primaryKey" json:"id"`
	FeatureName            string `gorm:"uniqueIndex" json:"feature_name"`
	RequireSubscription    bool   `gorm:"default:true" json:"require_subscription"`
	RequireActivePod       bool   `gorm:"default:false" json:"require_active_pod"`
	RequireTrafficQuota    bool   `gorm:"default:true" json:"require_traffic_quota"`
	NoSubscriptionRedirect string `gorm:"default:'/console/miner/subscription-required'" json:"no_subscription_redirect"`
	NoPodRedirect          string `gorm:"default:'/console/miner/create-pod'" json:"no_pod_redirect"`
	CreatedAt              int64  `json:"created_at"`
	UpdatedAt              int64  `json:"updated_at"`
}

// TableName specifies table name
func (MinerEntryConfig) TableName() string {
	return "miner_entry_configs"
}

// MinerSubscriptionCheck represents subscription check result
type MinerSubscriptionCheck struct {
	ID                  string  `gorm:"primaryKey" json:"id"`
	MinerID             string  `gorm:"uniqueIndex" json:"miner_id"`
	UserID              string  `gorm:"index" json:"user_id"`
	HasSubscription     bool    `gorm:"default:false" json:"has_subscription"`
	SubscriptionID      string  `json:"subscription_id"`
	TrafficPlanID       string  `json:"traffic_plan_id"`
	PlanName            string  `json:"plan_name"`
	TotalTrafficGB      int64   `json:"total_traffic_gb"`
	UsedTrafficGB       float64 `gorm:"type:decimal(10,2)" json:"used_traffic_gb"`
	RemainingTrafficGB  float64 `gorm:"type:decimal(10,2)" json:"remaining_traffic_gb"`
	LastCheckedAt       int64   `json:"last_checked_at"`
	ExpiresAt           *int64  `json:"expires_at"`
	CreatedAt           int64   `json:"created_at"`
	UpdatedAt           int64   `json:"updated_at"`
}

// TableName specifies table name
func (MinerSubscriptionCheck) TableName() string {
	return "miner_subscription_checks"
}

// CheckResult represents the result of entry check
type CheckResult struct {
	Allowed           bool   `json:"allowed"`
	HasSubscription   bool   `json:"has_subscription"`
	HasActivePod      bool   `json:"has_active_pod"`
	HasTrafficQuota   bool   `json:"has_traffic_quota"`
	RedirectURL       string `json:"redirect_url,omitempty"`
	Message           string `json:"message,omitempty"`
	SubscriptionID    string `json:"subscription_id,omitempty"`
	TrafficPlanID     string `json:"traffic_plan_id,omitempty"`
	RemainingTrafficGB float64 `json:"remaining_traffic_gb,omitempty"`
}

// CheckAccess checks if user has access to miner features
func (m *SubscriptionCheckMiddleware) CheckAccess(userID, minerID, featureName string) (*CheckResult, error) {
	// Get entry config for the feature
	var config MinerEntryConfig
	if err := m.db.Where("feature_name = ?", featureName).First(&config).Error; err != nil {
		// Use default config if not found
		config = MinerEntryConfig{
			FeatureName:            featureName,
			RequireSubscription:    true,
			RequireActivePod:       false,
			RequireTrafficQuota:    true,
			NoSubscriptionRedirect: "/console/miner/subscription-required",
			NoPodRedirect:          "/console/miner/create-pod",
		}
	}

	result := &CheckResult{
		Allowed:         true,
		HasSubscription: false,
		HasActivePod:    false,
		HasTrafficQuota: false,
	}

	// Check subscription
	if config.RequireSubscription {
		var subCheck MinerSubscriptionCheck
		err := m.db.Where("miner_id = ?", minerID).First(&subCheck).Error
		if err != nil || !subCheck.HasSubscription {
			result.Allowed = false
			result.RedirectURL = config.NoSubscriptionRedirect
			result.Message = "请先订阅矿工服务套餐"
			return result, nil
		}
		result.HasSubscription = true
		result.SubscriptionID = subCheck.SubscriptionID
		result.TrafficPlanID = subCheck.TrafficPlanID
		result.RemainingTrafficGB = subCheck.RemainingTrafficGB

		// Check traffic quota
		if config.RequireTrafficQuota && subCheck.RemainingTrafficGB <= 0 {
			result.Allowed = false
			result.RedirectURL = "/console/miner/traffic-exhausted"
			result.Message = "流量额度已用完，请升级套餐"
			return result, nil
		}
		result.HasTrafficQuota = subCheck.RemainingTrafficGB > 0
	}

	// Check active POD
	if config.RequireActivePod {
		var pod struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		}
		err := m.db.Table("miner_pods").
			Where("miner_id = ? AND status = ?", minerID, "running").
			First(&pod).Error
		if err != nil {
			result.Allowed = false
			result.RedirectURL = config.NoPodRedirect
			result.Message = "请先创建并启动矿工POD"
			return result, nil
		}
		result.HasActivePod = true
	}

	return result, nil
}

// RequireSubscription middleware checks subscription for miner access
func (m *SubscriptionCheckMiddleware) RequireSubscription(featureName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			c.Abort()
			return
		}

		minerID := c.Param("miner_id")
		if minerID == "" {
			// Try to get from query or body
			minerID = c.Query("miner_id")
		}

		// If no miner_id specified, check if user has any miner
		if minerID == "" {
			var miner struct {
				ID string `json:"id"`
			}
			if err := m.db.Table("miners").
				Where("user_id = ?", userID).
				First(&miner).Error; err != nil {
				c.JSON(http.StatusOK, gin.H{
					"allowed":      false,
					"redirect_url": "/console/miner/onboarding",
					"message":      "请先注册成为矿工",
				})
				c.Abort()
				return
			}
			minerID = miner.ID
		}

		// Store miner_id in context
		c.Set("miner_id", minerID)

		result, err := m.CheckAccess(userID.(string), minerID, featureName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "检查失败"})
			c.Abort()
			return
		}

		if !result.Allowed {
			c.JSON(http.StatusOK, gin.H{
				"allowed":        result.Allowed,
				"redirect_url":   result.RedirectURL,
				"message":        result.Message,
				"has_subscription": result.HasSubscription,
				"has_active_pod": result.HasActivePod,
			})
			c.Abort()
			return
		}

		// Store check result in context
		c.Set("subscription_check", result)
		c.Next()
	}
}

// RequireActivePod middleware requires active POD
func (m *SubscriptionCheckMiddleware) RequireActivePod() gin.HandlerFunc {
	return m.RequireSubscription("miner_pods")
}
