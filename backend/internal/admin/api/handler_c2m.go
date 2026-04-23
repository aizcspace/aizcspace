package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ==================== Admin C2M Management ====================

// AdminDemandAuditRequest 管理员审核需求请求
type AdminDemandAuditRequest struct {
	Status      int    `json:"status" binding:"required"` // 3=CONFIRMED, 6=CANCELLED
	AdminNote   string `json:"admin_note"`
}

// AdminOrderArbitrateRequest 管理员仲裁订单请求
type AdminOrderArbitrateRequest struct {
	Resolution   string `json:"resolution" binding:"required"` // refund_release, partial_release, full_release
	RefundAmount int64  `json:"refund_amount"`                 // 部分退款金额(可选)
	AdminNote    string `json:"admin_note"`
}

// AdminC2MStatsResponse C2M统计响应
type AdminC2MStatsResponse struct {
	TotalDemands        int64   `json:"total_demands"`
	PendingDemands      int64   `json:"pending_demands"`
	MatchingDemands     int64   `json:"matching_demands"`
	NegotiatingDemands  int64   `json:"negotiating_demands"`
	ConfirmedDemands    int64   `json:"confirmed_demands"`
	ProducingDemands    int64   `json:"producing_demands"`
	CompletedDemands    int64   `json:"completed_demands"`
	CancelledDemands    int64   `json:"cancelled_demands"`
	TotalOrders         int64   `json:"total_orders"`
	PendingOrders       int64   `json:"pending_orders"`
	FundedOrders        int64   `json:"funded_orders"`
	ProducingOrders     int64   `json:"producing_orders"`
	CompletedOrders     int64   `json:"completed_orders"`
	DisputedOrders      int64   `json:"disputed_orders"`
	TotalEscrowAmount   int64   `json:"total_escrow_amount"`
	TotalReleasedAmount int64   `json:"total_released_amount"`
	FulfillmentRate     float64 `json:"fulfillment_rate"`
	TodayNewDemands     int64   `json:"today_new_demands"`
	TodayNewOrders      int64   `json:"today_new_orders"`
}

// AdminListDemands 管理员分页查询所有需求信号
func (h *Handler) AdminListDemands(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	category := c.Query("category")
	statusStr := c.Query("status")
	consumerAgentIDStr := c.Query("consumer_agent_id")

	var demands []map[string]interface{}
	var total int64

	// Build base query
	query := h.db.Table("demand_signals")

	if category != "" {
		query = query.Where("category = ?", category)
	}
	if statusStr != "" {
		if status, err := strconv.Atoi(statusStr); err == nil {
			query = query.Where("status = ?", status)
		}
	}
	if consumerAgentIDStr != "" {
		if id, err := strconv.Atoi(consumerAgentIDStr); err == nil {
			query = query.Where("consumer_agent_id = ?", id)
		}
	}

	// Get total count
	query.Count(&total)

	// Execute paginated query
	offset := (page - 1) * pageSize
	result := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&demands)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query demands"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      demands,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AdminListCapacities 管理员分页查询所有产能供给
func (h *Handler) AdminListCapacities(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	category := c.Query("category")
	factoryAgentIDStr := c.Query("factory_agent_id")

	var capacities []map[string]interface{}
	var total int64

	query := h.db.Table("capacity_offers")

	if category != "" {
		query = query.Where("category = ?", category)
	}
	if factoryAgentIDStr != "" {
		if id, err := strconv.Atoi(factoryAgentIDStr); err == nil {
			query = query.Where("factory_agent_id = ?", id)
		}
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	result := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&capacities)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query capacities"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      capacities,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AdminListMatches 管理员分页查询所有撮合记录
func (h *Handler) AdminListMatches(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	statusStr := c.Query("status")
	demandID := c.Query("demand_id")
	capacityID := c.Query("capacity_id")

	var matches []map[string]interface{}
	var total int64

	query := h.db.Table("supply_demand_matches")

	if statusStr != "" {
		if status, err := strconv.Atoi(statusStr); err == nil {
			query = query.Where("status = ?", status)
		}
	}
	if demandID != "" {
		query = query.Where("demand_id = ?", demandID)
	}
	if capacityID != "" {
		query = query.Where("capacity_id = ?", capacityID)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	result := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&matches)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query matches"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      matches,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AdminListOrders 管理员分页查询所有C2M订单
func (h *Handler) AdminListOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	statusStr := c.Query("status")
	consumerAgentIDStr := c.Query("consumer_agent_id")
	factoryAgentIDStr := c.Query("factory_agent_id")
	isDisputedStr := c.Query("is_disputed")

	var orders []map[string]interface{}
	var total int64

	query := h.db.Table("c2m_orders")

	if statusStr != "" {
		if status, err := strconv.Atoi(statusStr); err == nil {
			query = query.Where("status = ?", status)
		}
	}
	if consumerAgentIDStr != "" {
		if id, err := strconv.Atoi(consumerAgentIDStr); err == nil {
			query = query.Where("consumer_agent_id = ?", id)
		}
	}
	if factoryAgentIDStr != "" {
		if id, err := strconv.Atoi(factoryAgentIDStr); err == nil {
			query = query.Where("factory_agent_id = ?", id)
		}
	}
	if isDisputedStr == "true" {
		query = query.Where("disputed = ?", true)
	} else if isDisputedStr == "false" {
		query = query.Where("disputed = ?", false)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	result := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&orders)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query orders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AdminAuditDemand 管理员审核需求（批准/拒绝）
func (h *Handler) AdminAuditDemand(c *gin.Context) {
	demandID := c.Param("id")
	if demandID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "demand id is required"})
		return
	}

	var req AdminDemandAuditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate status transition
	if req.Status != 3 && req.Status != 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status, must be 3(CONFIRMED) or 6(CANCELLED)"})
		return
	}

	result := h.db.Table("demand_signals").Where("id = ?", demandID).Updates(map[string]interface{}{
		"status":      req.Status,
		"admin_note":  req.AdminNote,
		"updated_at":  time.Now(),
	})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update demand"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "demand not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "demand audited successfully",
		"demand_id":  demandID,
		"status":     req.Status,
		"admin_note": req.AdminNote,
	})
}

// AdminArbitrateOrder 管理员仲裁争议订单
func (h *Handler) AdminArbitrateOrder(c *gin.Context) {
	orderID := c.Param("id")
	if orderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order id is required"})
		return
	}

	var req AdminOrderArbitrateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate resolution
	validResolutions := map[string]bool{
		"refund_release": true,
		"partial_release": true,
		"full_release":   true,
	}
	if !validResolutions[req.Resolution] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid resolution"})
		return
	}

	// Start transaction
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update order status
	updates := map[string]interface{}{
		"disputed":     false,
		"arbitration":  req.Resolution,
		"admin_note":   req.AdminNote,
		"updated_at":   time.Now(),
	}

	if req.Resolution == "refund_release" {
		updates["status"] = 6 // CANCELLED
		updates["refund_amount"] = req.RefundAmount
	} else if req.Resolution == "full_release" {
		updates["status"] = 5 // COMPLETED
	}

	result := tx.Table("c2m_orders").Where("id = ?", orderID).Updates(updates)
	if result.Error != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to arbitrate order"})
		return
	}
	if result.RowsAffected == 0 {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	// Log arbitration
	adminID := getAdminID(c)
	logResult := tx.Table("admin_c2m_logs").Create(map[string]interface{}{
		"admin_id":      adminID,
		"action":        "arbitrate_order",
		"target_type":   "order",
		"target_id":     orderID,
		"resolution":    req.Resolution,
		"refund_amount": req.RefundAmount,
		"admin_note":    req.AdminNote,
		"ip_address":    getAdminIP(c),
		"created_at":    time.Now(),
	})
	if logResult.Error != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log arbitration"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message":       "order arbitrated successfully",
		"order_id":      orderID,
		"resolution":    req.Resolution,
		"refund_amount": req.RefundAmount,
	})
}

// AdminGetC2MStats 获取C2M统计数据
func (h *Handler) AdminGetC2MStats(c *gin.Context) {
	var stats AdminC2MStatsResponse

	// Demand counts by status
	type countResult struct {
		Status int64
		Count  int64
	}
	var demandCounts []countResult
	h.db.Table("demand_signals").Select("status, COUNT(*) as count").Group("status").Scan(&demandCounts)
	for _, r := range demandCounts {
		switch r.Status {
		case 0:
			stats.PendingDemands = r.Count
		case 1:
			stats.MatchingDemands = r.Count
		case 2:
			stats.NegotiatingDemands = r.Count
		case 3:
			stats.ConfirmedDemands = r.Count
		case 4:
			stats.ProducingDemands = r.Count
		case 5:
			stats.CompletedDemands = r.Count
		case 6:
			stats.CancelledDemands = r.Count
		}
		stats.TotalDemands += r.Count
	}

	// Order counts by status
	var orderCounts []countResult
	h.db.Table("c2m_orders").Select("status, COUNT(*) as count").Group("status").Scan(&orderCounts)
	for _, r := range orderCounts {
		switch r.Status {
		case 0:
			stats.PendingOrders = r.Count
		case 1:
			stats.FundedOrders = r.Count
		case 2:
			stats.ProducingOrders = r.Count
		case 3:
			stats.CompletedOrders = r.Count
		}
		stats.TotalOrders += r.Count
	}

	// Disputed orders
	h.db.Table("c2m_orders").Where("disputed = ?", true).Count(&stats.DisputedOrders)

	// Escrow amounts
	h.db.Table("c2m_orders").Select("COALESCE(SUM(total_amount), 0)").Scan(&stats.TotalEscrowAmount)
	h.db.Table("c2m_orders").Select("COALESCE(SUM(released_amount), 0)").Where("status = ?", 3).Scan(&stats.TotalReleasedAmount)

	// Fulfillment rate
	if stats.TotalOrders > 0 {
		stats.FulfillmentRate = float64(stats.CompletedOrders) / float64(stats.TotalOrders) * 100
	}

	// Today's new demands and orders
	today := time.Now().UTC().Truncate(24 * time.Hour)
	h.db.Table("demand_signals").Where("created_at >= ?", today).Count(&stats.TodayNewDemands)
	h.db.Table("c2m_orders").Where("created_at >= ?", today).Count(&stats.TodayNewOrders)

	c.JSON(http.StatusOK, stats)
}

// AdminGetC2MOrderDetail 获取订单详情（含里程碑）
func (h *Handler) AdminGetC2MOrderDetail(c *gin.Context) {
	orderID := c.Param("id")
	if orderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order id is required"})
		return
	}

	var order map[string]interface{}
	result := h.db.Table("c2m_orders").Where("id = ?", orderID).First(&order)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query order"})
		return
	}

	var milestones []map[string]interface{}
	h.db.Table("production_milestones").Where("order_id = ?", orderID).Order("milestone_index ASC").Find(&milestones)

	c.JSON(http.StatusOK, gin.H{
		"order":      order,
		"milestones": milestones,
	})
}
