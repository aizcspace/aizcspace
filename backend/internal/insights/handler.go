package insights

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler exposes insights HTTP API
type Handler struct {
	engine *Engine
}

// NewHandler creates a new insights handler
func NewHandler(db *gorm.DB) *Handler {
	eng := NewEngine(db)
	_ = eng.AutoMigrate()
	return &Handler{engine: eng}
}

// RegisterRoutes registers insights routes under the given group
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	insights := router.Group("/insights")
	{
		insights.GET("/report", h.GetReport)
		insights.POST("/sessions", h.RecordSession)
		insights.PUT("/sessions/:id/end", h.EndSession)
		insights.POST("/turns", h.RecordTurn)
	}
}

// GetReport returns the usage insights report for the authenticated user
func (h *Handler) GetReport(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	daysStr := c.DefaultQuery("days", "30")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days <= 0 {
		days = 30
	}

	report, err := h.engine.GenerateReport(c.Request.Context(), userID, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    report,
	})
}

// RecordSession accepts a session start payload
func (h *Handler) RecordSession(c *gin.Context) {
	var sess Session
	if err := c.ShouldBindJSON(&sess); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := h.engine.RecordSession(c.Request.Context(), &sess); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "session recorded"})
}

// EndSession marks a session as ended
func (h *Handler) EndSession(c *gin.Context) {
	sessionID := c.Param("id")
	if err := h.engine.EndSession(c.Request.Context(), sessionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "session ended"})
}

// RecordTurn accepts a turn payload and persists it
func (h *Handler) RecordTurn(c *gin.Context) {
	var turn Turn
	if err := c.ShouldBindJSON(&turn); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := h.engine.RecordTurn(c.Request.Context(), &turn); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "turn recorded"})
}
