package minerrouter

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler handles miner router HTTP requests
type Handler struct {
	router         *Router
	preferenceStore *UserPreferenceStore
}

// NewHandler creates a new handler
func NewHandler(router *Router, prefStore *UserPreferenceStore) *Handler {
	return &Handler{
		router:         router,
		preferenceStore: prefStore,
	}
}

// RegisterRoutes registers the handler routes
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	// Miner discovery
	r.GET("/miners", h.ListMiners)
	r.GET("/miners/:minerID", h.GetMiner)
	r.GET("/miners/:minerID/status", h.GetMinerStatus)

	// User miner preferences
	r.POST("/miners/select", h.SelectMiner)
	r.GET("/miners/preference/:provider", h.GetPreference)
	r.DELETE("/miners/preference/:provider", h.ClearPreference)

	// Health check
	r.GET("/miners/health", h.ListMinersHealth)
}

// ListMinersRequest represents the request to list miners
type ListMinersRequest struct {
	Provider string `form:"provider"` // Filter by provider (openai, anthropic, etc.)
	Model    string `form:"model"`    // Filter by model support
	Status   string `form:"status"`   // Filter by status (online, degraded)
}

// MinerInfo represents miner information for the API
type MinerInfo struct {
	MinerID      string    `json:"miner_id"`
	UserID       string    `json:"user_id"`
	Endpoint     string    `json:"endpoint,omitempty"`
	Status       string    `json:"status"`
	Latency      int       `json:"latency_ms"`
	Load         float64   `json:"load"`
	SupportedProviders []string `json:"supported_providers"`
	SupportedModels    []string `json:"supported_models"`
	Reputation   float64   `json:"reputation"`
	PriceMultiplier float64 `json:"price_multiplier"`
	LastHealth   time.Time `json:"last_health_at"`
}

// ListMiners lists all available miners
func (h *Handler) ListMiners(c *gin.Context) {
	var req ListMinersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get all active miners from router
	miners, err := h.router.ListActiveMiners()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list miners"})
		return
	}

	// Convert to API response
	var result []MinerInfo
	for _, m := range miners {
		// Filter by status if specified
		if req.Status != "" && m.Status != req.Status {
			continue
		}

		info := MinerInfo{
			MinerID:    m.MinerID,
			UserID:     m.UserID,
			Status:     m.Status,
			Latency:    m.Latency,
			Load:       m.Load,
			LastHealth: m.LastHealth,
		}
		result = append(result, info)
	}

	c.JSON(http.StatusOK, gin.H{
		"miners": result,
		"total":  len(result),
	})
}

// GetMiner gets a specific miner's details
func (h *Handler) GetMiner(c *gin.Context) {
	minerID := c.Param("minerID")

	pod, err := h.router.GetMinerPod(minerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "miner not found"})
		return
	}

	info := MinerInfo{
		MinerID:    pod.MinerID,
		UserID:     pod.UserID,
		Endpoint:   pod.Endpoint,
		Status:     pod.Status,
		Latency:    pod.Latency,
		Load:       pod.Load,
		LastHealth: pod.LastHealth,
	}

	c.JSON(http.StatusOK, info)
}

// GetMinerStatus gets a miner's health status
func (h *Handler) GetMinerStatus(c *gin.Context) {
	minerID := c.Param("minerID")

	status, err := h.router.GetMinerStatus(minerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "miner not found"})
		return
	}

	c.JSON(http.StatusOK, status)
}

// SelectMinerRequest represents a miner selection request
type SelectMinerRequest struct {
	Provider string `json:"provider" binding:"required"` // openai, anthropic, etc.
	MinerID  string `json:"miner_id" binding:"required"`
	ModelID  string `json:"model_id,omitempty"`
}

// SelectMiner allows a user to select a specific miner
func (h *Handler) SelectMiner(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	var req SelectMinerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify miner exists and is online
	pod, err := h.router.GetMinerPod(req.MinerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "miner not found"})
		return
	}

	if pod.Status != "online" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner is not online"})
		return
	}

	// Store preference
	pref := &UserMinerPreference{
		UserID:    userID.(string),
		Provider:  req.Provider,
		MinerID:   req.MinerID,
		ModelID:   req.ModelID,
		ExpiresAt: time.Now().Add(24 * time.Hour), // 24 hour default
	}

	if err := h.preferenceStore.SetPreference(c.Request.Context(), pref); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save preference"})
		return
	}

	c.JSON(http.StatusOK, MinerSelectionResponse{
		Success:    true,
		Message:    "Miner selected successfully",
		MinerID:    req.MinerID,
		Provider:   req.Provider,
		ValidUntil: pref.ExpiresAt,
	})
}

// GetPreference gets user's miner preference for a provider
func (h *Handler) GetPreference(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	provider := c.Param("provider")

	pref, err := h.preferenceStore.GetPreference(c.Request.Context(), userID.(string), provider)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get preference"})
		return
	}

	if pref == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no preference set"})
		return
	}

	c.JSON(http.StatusOK, pref)
}

// ClearPreference clears user's miner preference
func (h *Handler) ClearPreference(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	provider := c.Param("provider")

	if err := h.preferenceStore.DeletePreference(c.Request.Context(), userID.(string), provider); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clear preference"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Preference cleared"})
}

// ListMinersHealth lists health status of all miners
func (h *Handler) ListMinersHealth(c *gin.Context) {
	// Get all miners
	miners, err := h.router.ListActiveMiners()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list miners"})
		return
	}

	// Get health status for each
	type MinerHealth struct {
		MinerID   string       `json:"miner_id"`
		Status    string       `json:"status"`
		Health    *HealthStatus `json:"health,omitempty"`
	}

	var result []MinerHealth
	for _, m := range miners {
		mh := MinerHealth{
			MinerID: m.MinerID,
			Status:  m.Status,
		}
		result = append(result, mh)
	}

	c.JSON(http.StatusOK, gin.H{
		"miners": result,
		"total":  len(result),
	})
}
