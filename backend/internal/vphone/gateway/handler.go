// Package gateway provides HTTP handlers for vphone gateway
package gateway

import (
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/vphone/gateway/service"
	"gaas-platform/backend/internal/vphone/gateway/types"
	"github.com/gin-gonic/gin"
)

// RentInstances handles rent instances request
func (h *Handler) RentInstances(c *gin.Context) {
	var req types.RentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	instances, err := h.gatewaySvc.RentInstances(c.Request.Context(), &req)
	if err != nil {
		if err == service.ErrInsufficientBalance {
			c.JSON(http.StatusPaymentRequired, gin.H{"error": "insufficient balance"})
			return
		}
		if err == service.ErrQuotaExceeded {
			c.JSON(http.StatusForbidden, gin.H{"error": "quota exceeded"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"instances": instances,
		"count":     len(instances),
	})
}

// ReleaseInstances handles release instances request
func (h *Handler) ReleaseInstances(c *gin.Context) {
	var req types.ReleaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if err := h.gatewaySvc.ReleaseInstances(c.Request.Context(), userID, req.InstanceIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "instances released"})
}

// GetInstances handles get instances request
func (h *Handler) GetInstances(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		userID = c.GetString("user_id")
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	instances, total, err := h.gatewaySvc.GetInstances(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"instances": instances,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetInstance handles get instance request
func (h *Handler) GetInstance(c *gin.Context) {
	userID := c.GetString("user_id")
	instanceID := c.Param("id")

	instance, err := h.gatewaySvc.GetInstance(c.Request.Context(), userID, instanceID)
	if err != nil {
		if err == service.ErrInstanceNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "instance not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, instance)
}

// RenewInstance handles renew instance request
func (h *Handler) RenewInstance(c *gin.Context) {
	userID := c.GetString("user_id")
	instanceID := c.Param("id")

	var req struct {
		Hours int `json:"hours" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.gatewaySvc.RenewInstance(c.Request.Context(), userID, instanceID, req.Hours); err != nil {
		if err == service.ErrInsufficientBalance {
			c.JSON(http.StatusPaymentRequired, gin.H{"error": "insufficient balance"})
			return
		}
		if err == service.ErrInstanceNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "instance not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "instance renewed"})
}

// CreateTask handles create task request
func (h *Handler) CreateTask(c *gin.Context) {
	var req types.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskSvc.CreateTask(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// CreateBatchTasks handles create batch tasks request
func (h *Handler) CreateBatchTasks(c *gin.Context) {
	var req types.BatchTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tasks, err := h.taskSvc.CreateBatchTasks(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"tasks": tasks,
		"count": len(tasks),
	})
}

// ListTasks handles list tasks request
func (h *Handler) ListTasks(c *gin.Context) {
	userID := c.GetString("user_id")
	status := types.TaskStatus(c.Query("status"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	tasks, total, err := h.taskSvc.ListTasks(c.Request.Context(), userID, status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tasks":     tasks,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetTask handles get task request
func (h *Handler) GetTask(c *gin.Context) {
	userID := c.GetString("user_id")
	taskID := c.Param("id")

	task, err := h.taskSvc.GetTask(c.Request.Context(), userID, taskID)
	if err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// CancelTask handles cancel task request
func (h *Handler) CancelTask(c *gin.Context) {
	userID := c.GetString("user_id")
	taskID := c.Param("id")

	if err := h.taskSvc.CancelTask(c.Request.Context(), userID, taskID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "task cancelled"})
}

// AIAction handles AI action request
func (h *Handler) AIAction(c *gin.Context) {
	var req types.AIActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.aiSvc.ExecuteTask(c.Request.Context(), req.InstanceID, req.Instruction, 10); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "AI action executed"})
}

// AIVision handles AI vision request
func (h *Handler) AIVision(c *gin.Context) {
	var req types.AIVisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.aiSvc.ExecuteVisionTask(c.Request.Context(), req.InstanceID, req.Task, req.Target); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "AI vision task executed"})
}

// GetBillingPlans handles get billing plans request
func (h *Handler) GetBillingPlans(c *gin.Context) {
	plans := h.billingSvc.GetBillingPlans()
	apps := h.billingSvc.GetAppPricing()
	ai := h.billingSvc.GetAIPricing()

	c.JSON(http.StatusOK, gin.H{
		"plans": plans,
		"apps":  apps,
		"ai":    ai,
	})
}

// GetBillingRecords handles get billing records request
func (h *Handler) GetBillingRecords(c *gin.Context) {
	userID := c.GetString("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	records, total, err := h.billingSvc.GetBillingRecords(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"records":   records,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetTotalCost handles get total cost request
func (h *Handler) GetTotalCost(c *gin.Context) {
	userID := c.GetString("user_id")

	total, err := h.billingSvc.GetTotalCost(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"total_cost": total})
}

// GenerateInvoice handles generate invoice request
func (h *Handler) GenerateInvoice(c *gin.Context) {
	userID := c.GetString("user_id")

	var req struct {
		StartDate string `json:"start_date" binding:"required"`
		EndDate   string `json:"end_date" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format"})
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date format"})
		return
	}

	invoice, err := h.billingSvc.GenerateInvoice(c.Request.Context(), userID, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, invoice)
}
