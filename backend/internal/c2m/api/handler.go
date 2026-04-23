package api

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"gaas-platform/backend/internal/c2m/repository"
	"gaas-platform/backend/internal/c2m/service"
)

// Handler provides HTTP handlers for C2M endpoints.
type Handler struct {
	svc service.C2MService
}

// NewHandler creates a new C2M HTTP handler.
func NewHandler(svc service.C2MService) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers C2M routes on the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	c2m := rg.Group("/c2m")
	{
		// Demands
		c2m.POST("/demands", h.publishDemand)
		c2m.GET("/demands", h.listDemands)
		c2m.GET("/demands/:id", h.getDemand)

		// Capacities
		c2m.POST("/capacities", h.publishCapacity)
		c2m.GET("/capacities", h.listCapacities)
		c2m.GET("/capacities/:id", h.getCapacity)

		// Matches
		c2m.POST("/matches", h.proposeMatch)
		c2m.GET("/demands/:id/matches", h.findMatches)
		c2m.POST("/demands/:id/auto-match", h.autoMatch)
		c2m.PUT("/matches/:id/negotiate", h.negotiateMatch)
		c2m.POST("/matches/:id/negotiate/auto", h.autoNegotiate)
		c2m.POST("/matches/:id/negotiate/consumer", h.consumerNegotiate)
		c2m.POST("/matches/:id/negotiate/factory", h.factoryNegotiate)
		c2m.POST("/matches/:id/confirm", h.confirmMatch)

		// Orders
		c2m.GET("/orders/:id", h.getOrder)
		c2m.POST("/orders/:id/fund", h.fundOrder)
		c2m.POST("/orders/:orderId/milestones/:milestoneId/complete", h.completeMilestone)
		c2m.POST("/orders/:orderId/milestones/:milestoneIndex/release", h.confirmMilestoneRelease)
		c2m.POST("/orders/:id/complete", h.completeOrder)
	}
}

// publishDemand godoc
// POST /api/v1/c2m/demands
func (h *Handler) publishDemand(c *gin.Context) {
	var req service.PublishDemandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	demand, err := h.svc.PublishDemand(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, demand)
}

// listDemands godoc
// GET /api/v1/c2m/demands?category=&consumer_agent_id=&status=&limit=&offset=
func (h *Handler) listDemands(c *gin.Context) {
	var filter repository.DemandFilter
	filter.Category = c.Query("category")
	if id := c.Query("consumer_agent_id"); id != "" {
		if parsed, err := strconv.ParseUint(id, 10, 64); err == nil {
			filter.ConsumerAgentID = parsed
		}
	}
	if status := c.Query("status"); status != "" {
		if parsed, err := strconv.ParseUint(status, 10, 8); err == nil {
			statusUint8 := uint8(parsed)
			filter.Status = &statusUint8
		}
	}
	if limit := c.Query("limit"); limit != "" {
		if parsed, err := strconv.Atoi(limit); err == nil {
			filter.Limit = parsed
		}
	}
	if offset := c.Query("offset"); offset != "" {
		if parsed, err := strconv.Atoi(offset); err == nil {
			filter.Offset = parsed
		}
	}
	demands, err := h.svc.ListDemands(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": demands})
}

// getDemand godoc
// GET /api/v1/c2m/demands/:id
func (h *Handler) getDemand(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	demand, err := h.svc.GetDemand(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "demand not found"})
		return
	}
	c.JSON(http.StatusOK, demand)
}

// publishCapacity godoc
// POST /api/v1/c2m/capacities
func (h *Handler) publishCapacity(c *gin.Context) {
	var req service.PublishCapacityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	capacity, err := h.svc.PublishCapacity(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, capacity)
}

// listCapacities godoc
// GET /api/v1/c2m/capacities?category=&factory_agent_id=&is_active=&limit=&offset=
func (h *Handler) listCapacities(c *gin.Context) {
	var filter repository.CapacityFilter
	filter.Category = c.Query("category")
	if id := c.Query("factory_agent_id"); id != "" {
		if parsed, err := strconv.ParseUint(id, 10, 64); err == nil {
			filter.FactoryAgentID = parsed
		}
	}
	if active := c.Query("is_active"); active != "" {
		filter.IsActive = new(bool)
		*filter.IsActive = active == "true"
	}
	if limit := c.Query("limit"); limit != "" {
		if parsed, err := strconv.Atoi(limit); err == nil {
			filter.Limit = parsed
		}
	}
	if offset := c.Query("offset"); offset != "" {
		if parsed, err := strconv.Atoi(offset); err == nil {
			filter.Offset = parsed
		}
	}
	capacities, err := h.svc.ListCapacities(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": capacities})
}

// getCapacity godoc
// GET /api/v1/c2m/capacities/:id
func (h *Handler) getCapacity(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	capacity, err := h.svc.GetCapacity(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "capacity not found"})
		return
	}
	c.JSON(http.StatusOK, capacity)
}

// proposeMatch godoc
// POST /api/v1/c2m/matches
func (h *Handler) proposeMatch(c *gin.Context) {
	var req service.ProposeMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	match, err := h.svc.ProposeMatch(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, match)
}

type negotiateMatchRequest struct {
	NewPrice        uint64 `json:"new_price"`
	NewDeliveryDate string `json:"new_delivery_date"`
}

// negotiateMatch godoc
// PUT /api/v1/c2m/matches/:id/negotiate
func (h *Handler) negotiateMatch(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req negotiateMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	parsedTime, err := time.Parse(time.RFC3339, req.NewDeliveryDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid delivery date format"})
		return
	}
	if err := h.svc.NegotiateMatch(c.Request.Context(), id, req.NewPrice, parsedTime); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "negotiated"})
}

type confirmMatchRequest struct {
	Milestones []service.MilestoneDef `json:"milestones"`
}

// confirmMatch godoc
// POST /api/v1/c2m/matches/:id/confirm
func (h *Handler) confirmMatch(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req confirmMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	order, err := h.svc.ConfirmMatch(c.Request.Context(), id, req.Milestones)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, order)
}

// getOrder godoc
// GET /api/v1/c2m/orders/:id
func (h *Handler) getOrder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	order, err := h.svc.GetOrder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	c.JSON(http.StatusOK, order)
}

type fundOrderRequest struct {
	EscrowID uint64 `json:"escrow_id"`
}

// fundOrder godoc
// POST /api/v1/c2m/orders/:id/fund
func (h *Handler) fundOrder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req fundOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.FundOrder(c.Request.Context(), id, req.EscrowID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "order funded"})
}

type completeMilestoneRequest struct {
	ProofHash string `json:"proof_hash"`
}

// completeMilestone godoc
// POST /api/v1/c2m/orders/:orderId/milestones/:milestoneId/complete
func (h *Handler) completeMilestone(c *gin.Context) {
	milestoneID, err := uuid.Parse(c.Param("milestoneId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid milestone id"})
		return
	}
	var req completeMilestoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.CompleteMilestone(c.Request.Context(), milestoneID, []byte(req.ProofHash)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "milestone completed"})
}

// confirmMilestoneRelease godoc
// POST /api/v1/c2m/orders/:orderId/milestones/:milestoneIndex/release
func (h *Handler) confirmMilestoneRelease(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("orderId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}
	var milestoneIndex int
	if _, err := fmt.Sscanf(c.Param("milestoneIndex"), "%d", &milestoneIndex); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid milestone index"})
		return
	}
	if err := h.svc.ConfirmMilestoneRelease(c.Request.Context(), orderID, milestoneIndex); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "milestone payment released"})
}

type completeOrderRequest struct {
	Rating uint8  `json:"rating"`
	Review string `json:"review"`
}

// completeOrder godoc
// POST /api/v1/c2m/orders/:id/complete
func (h *Handler) completeOrder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req completeOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.CompleteOrder(c.Request.Context(), id, req.Rating, req.Review); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "order completed"})
}

// findMatches godoc
// GET /api/v1/c2m/demands/:id/matches?top_n=5
func (h *Handler) findMatches(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	topN := 5
	if n := c.Query("top_n"); n != "" {
		if parsed, err := strconv.Atoi(n); err == nil && parsed > 0 {
			topN = parsed
		}
	}

	resp, err := h.svc.FindMatches(c.Request.Context(), id, topN)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// autoMatch godoc
// POST /api/v1/c2m/demands/:id/auto-match
func (h *Handler) autoMatch(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	resp, err := h.svc.AutoMatch(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// consumerNegotiate godoc
// POST /api/v1/c2m/matches/:id/negotiate/consumer
func (h *Handler) consumerNegotiate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var config service.NegotiationConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		// Use default config if not provided
		config = service.DefaultNegotiationConfig()
	}

	result, err := h.svc.ConsumerNegotiate(c.Request.Context(), id, config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// factoryNegotiate godoc
// POST /api/v1/c2m/matches/:id/negotiate/factory
func (h *Handler) factoryNegotiate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var config service.NegotiationConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		config = service.DefaultNegotiationConfig()
	}

	result, err := h.svc.FactoryNegotiate(c.Request.Context(), id, config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// autoNegotiate godoc
// POST /api/v1/c2m/matches/:id/negotiate/auto
func (h *Handler) autoNegotiate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	type autoNegotiateRequest struct {
		ConsumerConfig service.NegotiationConfig `json:"consumer_config"`
		FactoryConfig  service.NegotiationConfig `json:"factory_config"`
	}

	var req autoNegotiateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Use default configs
		req.ConsumerConfig = service.DefaultNegotiationConfig()
		req.FactoryConfig = service.DefaultNegotiationConfig()
	}

	results, err := h.svc.AutoNegotiate(c.Request.Context(), id, req.ConsumerConfig, req.FactoryConfig)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": results})
}
