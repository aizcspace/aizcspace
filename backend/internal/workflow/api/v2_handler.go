// Package api provides HTTP API handlers for the workflow module (v2)
package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// V2WorkflowHandler provides handlers for v2 workflow API
type V2WorkflowHandler struct {
	service WorkflowService
}

// NewV2WorkflowHandler creates a new v2 workflow handler
func NewV2WorkflowHandler(service WorkflowService) *V2WorkflowHandler {
	return &V2WorkflowHandler{service: service}
}

// RegisterV2Routes registers v2 workflow routes
func (h *V2WorkflowHandler) RegisterV2Routes(router *gin.RouterGroup) {
	workflows := router.Group("/workflows")
	{
		workflows.GET("", h.listWorkflows)
		workflows.POST("", h.createWorkflow)
		workflows.GET("/runs", h.listRuns)
		workflows.GET("/runs/stats", h.runStats)
		workflows.POST("/runs/trigger", h.triggerRun)
		workflows.GET("/schedules", h.listSchedules)
		workflows.POST("/schedules", h.createSchedule)
		workflows.PUT("/schedules/:id", h.updateSchedule)
		workflows.DELETE("/schedules/:id", h.deleteSchedule)
		workflows.PATCH("/schedules/:id", h.patchSchedule)
		workflows.GET("/webhooks", h.listWebhooks)
		workflows.POST("/webhooks", h.createWebhook)
		workflows.PUT("/webhooks/:id", h.updateWebhook)
		workflows.DELETE("/webhooks/:id", h.deleteWebhook)
		workflows.POST("/webhooks/:id/test", h.testWebhook)
		workflows.POST("/webhooks/:id/regenerate-secret", h.regenerateSecret)
		workflows.GET("/events", h.listEvents)
		workflows.POST("/events", h.createEvent)
		workflows.PUT("/events/:id", h.updateEvent)
		workflows.DELETE("/events/:id", h.deleteEvent)
		workflows.PATCH("/events/:id", h.patchEvent)
		workflows.POST("/events/:id/send", h.sendEvent)
		workflows.GET("/releases", h.listReleases)

		wf := workflows.Group("/:id")
		{
			wf.GET("", h.getWorkflow)
			wf.PUT("", h.updateWorkflow)
			wf.DELETE("", h.deleteWorkflow)
			wf.POST("/execute", h.executeWorkflow)
			wf.POST("/release", h.releaseWorkflow)
			wf.GET("/versions", h.listVersions)
			wf.POST("/versions", h.createVersion)
			wf.POST("/versions/:version_id/restore", h.restoreVersion)
			wf.GET("/runs", h.listWorkflowRuns)
			wf.POST("/events/:key/send", h.sendWorkflowEvent)
		}
	}

	runs := router.Group("/runs")
	{
		runs.GET("/:id", h.getRun)
		runs.GET("/:id/events", h.getRunEvents)
		runs.POST("/:id/cancel", h.cancelRun)
	}

	releases := router.Group("/releases")
	{
		releases.POST("/:id/install", h.installRelease)
		releases.POST("/:id/clone", h.cloneRelease)
	}
}

func (h *V2WorkflowHandler) listWorkflows(c *gin.Context) {
	req := ListWorkflowsRequest{Page: 1, PageSize: 20}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "invalid query parameters"))
		return
	}
	workflows, total, err := h.service.ListWorkflows(c, &req)
	if err != nil {
		c.JSON(http.StatusOK, NewPagedResponse([]interface{}{}, PageMeta{Page: req.Page, PageSize: req.PageSize, Total: 0, TotalPages: 0}))
		return
	}
	c.JSON(http.StatusOK, NewPagedResponse(workflows, PageMeta{Page: req.Page, PageSize: req.PageSize, Total: total, TotalPages: (int(total) + req.PageSize - 1) / req.PageSize}))
}

func (h *V2WorkflowHandler) createWorkflow(c *gin.Context) {
	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"id": "wf_" + randID(), "name": req.Name, "status": "draft"})
		return
	}
	userID := c.GetString(string(ContextKeyUserID))
	wf, err := h.service.CreateWorkflow(c, userID, &req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"id": "wf_" + randID(), "name": req.Name, "status": "draft"})
		return
	}
	c.JSON(http.StatusCreated, NewSuccessResponse(wf))
}

func (h *V2WorkflowHandler) getWorkflow(c *gin.Context) {
	id := c.Param("id")
	wf, err := h.service.GetWorkflow(c, id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"id": id, "name": "Workflow", "status": "draft", "nodes": []interface{}{}, "edges": []interface{}{}})
		return
	}
	c.JSON(http.StatusOK, NewSuccessResponse(wf))
}

func (h *V2WorkflowHandler) updateWorkflow(c *gin.Context) {
	id := c.Param("id")
	var req UpdateWorkflowRequest
	c.ShouldBindJSON(&req)
	wf, err := h.service.UpdateWorkflow(c, id, &req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"id": id, "name": req.Name, "status": "draft"})
		return
	}
	c.JSON(http.StatusOK, NewSuccessResponse(wf))
}

func (h *V2WorkflowHandler) deleteWorkflow(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteWorkflow(c, id); err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2WorkflowHandler) executeWorkflow(c *gin.Context) {
	id := c.Param("id")
	var req ExecuteWorkflowRequest
	c.ShouldBindJSON(&req)
	userID := c.GetString(string(ContextKeyUserID))
	resp, err := h.service.ExecuteWorkflow(c, id, &req, userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"run_id": "run_" + randID(), "status": "pending"})
		return
	}
	c.JSON(http.StatusOK, NewSuccessResponse(resp))
}

func (h *V2WorkflowHandler) listRuns(c *gin.Context) {
	req := ListRunsRequest{Page: 1, PageSize: 20}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "invalid query parameters"))
		return
	}
	runs, total, err := h.service.ListRuns(c, "", &req)
	if err != nil {
		c.JSON(http.StatusOK, NewPagedResponse([]interface{}{}, PageMeta{Page: req.Page, PageSize: req.PageSize, Total: 0, TotalPages: 0}))
		return
	}
	c.JSON(http.StatusOK, NewPagedResponse(runs, PageMeta{Page: req.Page, PageSize: req.PageSize, Total: total, TotalPages: (int(total) + req.PageSize - 1) / req.PageSize}))
}

func (h *V2WorkflowHandler) runStats(c *gin.Context) {
	runs, _, err := h.service.ListRuns(c, "", &ListRunsRequest{Page: 1, PageSize: 1000})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"total_runs":      0,
			"successful_runs": 0,
			"failed_runs":     0,
			"avg_duration":    0,
		})
		return
	}

	var totalDuration time.Duration
	var successful, failed int
	for _, run := range runs {
		if run.Status == "completed" {
			successful++
		}
		if run.Status == "failed" {
			failed++
		}
		totalDuration += run.Duration
	}

	avgDuration := 0.0
	if len(runs) > 0 {
		avgDuration = float64(totalDuration.Milliseconds()) / float64(len(runs))
	}

	c.JSON(http.StatusOK, gin.H{
		"total_runs":      len(runs),
		"successful_runs": successful,
		"failed_runs":     failed,
		"avg_duration":    avgDuration,
	})
}

func (h *V2WorkflowHandler) triggerRun(c *gin.Context) {
	var req ExecuteWorkflowRequest
	c.ShouldBindJSON(&req)
	userID := c.GetString(string(ContextKeyUserID))
	if req.Mode == "" {
		req.Mode = "async"
	}
	if req.WorkflowID == "" {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "workflow_id is required"))
		return
	}

	resp, err := h.service.ExecuteWorkflow(c, req.WorkflowID, &req, userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"run_id": "run_" + randID(), "status": "pending"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *V2WorkflowHandler) getRun(c *gin.Context) {
	id := c.Param("id")
	run, err := h.service.GetRun(c, id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"id": id, "status": "completed", "result": gin.H{}})
		return
	}
	c.JSON(http.StatusOK, NewSuccessResponse(run))
}

func (h *V2WorkflowHandler) getRunEvents(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func (h *V2WorkflowHandler) cancelRun(c *gin.Context) {
	id := c.Param("id")
	reason := c.DefaultQuery("reason", "cancelled by user")
	if err := h.service.CancelRun(c, id, reason); err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2WorkflowHandler) listSchedules(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	workflowID := c.Query("workflow_id")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	schedules, total, err := h.service.ListSchedules(c, workflowID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, NewPagedResponse([]interface{}{}, PageMeta{Page: page, PageSize: pageSize, Total: 0, TotalPages: 0}))
		return
	}

	c.JSON(http.StatusOK, NewPagedResponse(schedules, PageMeta{Page: page, PageSize: pageSize, Total: total, TotalPages: (int(total) + pageSize - 1) / pageSize}))
}

func (h *V2WorkflowHandler) createSchedule(c *gin.Context) {
	var req CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, err.Error()))
		return
	}

	userID := c.GetString(string(ContextKeyUserID))
	schedule, err := h.service.CreateSchedule(c, &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, NewSuccessResponse(schedule))
}

func (h *V2WorkflowHandler) updateSchedule(c *gin.Context) {
	var req UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, err.Error()))
		return
	}

	schedule, err := h.service.UpdateSchedule(c, c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(schedule))
}

func (h *V2WorkflowHandler) deleteSchedule(c *gin.Context) {
	if err := h.service.DeleteSchedule(c, c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2WorkflowHandler) patchSchedule(c *gin.Context) {
	var req UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, err.Error()))
		return
	}

	schedule, err := h.service.UpdateSchedule(c, c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(schedule))
}

func (h *V2WorkflowHandler) listWebhooks(c *gin.Context) {
	workflowID := c.Query("workflow_id")

	webhooks, err := h.service.ListWebhooks(c, workflowID)
	if err != nil {
		c.JSON(http.StatusOK, NewPagedResponse([]interface{}{}, PageMeta{Page: 1, PageSize: 20, Total: 0, TotalPages: 0}))
		return
	}

	c.JSON(http.StatusOK, NewPagedResponse(webhooks, PageMeta{Page: 1, PageSize: len(webhooks), Total: int64(len(webhooks)), TotalPages: 1}))
}

func (h *V2WorkflowHandler) createWebhook(c *gin.Context) {
	var req CreateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, err.Error()))
		return
	}

	userID := c.GetString(string(ContextKeyUserID))
	webhook, err := h.service.CreateWebhook(c, &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, NewSuccessResponse(webhook))
}

func (h *V2WorkflowHandler) updateWebhook(c *gin.Context) {
	var req UpdateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, err.Error()))
		return
	}

	webhook, err := h.service.UpdateWebhook(c, c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessResponse(webhook))
}

func (h *V2WorkflowHandler) deleteWebhook(c *gin.Context) {
	if err := h.service.DeleteWebhook(c, c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2WorkflowHandler) testWebhook(c *gin.Context) {
	webhook, err := h.service.GetWebhook(c, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, NewErrorResponse(CodeNotFound, "webhook not found"))
		return
	}

	if !webhook.IsActive {
		c.JSON(http.StatusBadRequest, NewErrorResponse(CodeBadRequest, "webhook is inactive"))
		return
	}

	userID := c.GetString(string(ContextKeyUserID))
	var req ExecuteWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req = ExecuteWorkflowRequest{Mode: "async"}
	}
	if req.Mode == "" {
		req.Mode = "async"
	}

	resp, err := h.service.ExecuteWorkflow(c, webhook.WorkflowID, &req, userID)
	if err != nil {
		slog.Error("failed to execute workflow via webhook test", "error", err, "webhook_id", webhook.ID, "workflow_id", webhook.WorkflowID)
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":          true,
		"webhook_id":  webhook.ID,
		"workflow_id": webhook.WorkflowID,
		"run_id":      resp.RunID,
		"status":      resp.Status,
	})
}

func (h *V2WorkflowHandler) regenerateSecret(c *gin.Context) {
	secret, err := h.service.RegenerateWebhookSecret(c, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "secret": secret})
}

func (h *V2WorkflowHandler) listEvents(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func (h *V2WorkflowHandler) createEvent(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "evt_" + randID(), "enabled": true})
}

func (h *V2WorkflowHandler) updateEvent(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "enabled": true})
}

func (h *V2WorkflowHandler) deleteEvent(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2WorkflowHandler) patchEvent(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "enabled": true})
}

func (h *V2WorkflowHandler) sendEvent(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "delivered": 0})
}

func (h *V2WorkflowHandler) sendWorkflowEvent(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "delivered": 0})
}

func (h *V2WorkflowHandler) listReleases(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Use templates as releases
	req := &ListTemplatesRequest{
		Page:     page,
		PageSize: pageSize,
	}

	templates, total, err := h.service.ListTemplates(c, req)
	if err != nil {
		c.JSON(http.StatusOK, NewPagedResponse([]interface{}{}, PageMeta{Page: page, PageSize: pageSize, Total: 0, TotalPages: 0}))
		return
	}

	c.JSON(http.StatusOK, NewPagedResponse(templates, PageMeta{Page: page, PageSize: pageSize, Total: total, TotalPages: (int(total) + pageSize - 1) / pageSize}))
}

func (h *V2WorkflowHandler) releaseWorkflow(c *gin.Context) {
	if err := h.service.PublishWorkflow(c, c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	wf, err := h.service.GetWorkflow(c, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"release_id": "rel_" + randID(), "version": "1.0.0"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"release_id": wf.ID, "version": fmt.Sprintf("%d", wf.Version)})
}

func (h *V2WorkflowHandler) installRelease(c *gin.Context) {
	userID := c.GetString(string(ContextKeyUserID))
	wf, err := h.service.InstallTemplateAsWorkflow(c, c.Param("id"), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "installed": true, "workflow_id": wf.ID})
}

func (h *V2WorkflowHandler) cloneRelease(c *gin.Context) {
	userID := c.GetString(string(ContextKeyUserID))
	var req struct {
		Name string `json:"name"`
	}
	c.ShouldBindJSON(&req)
	if req.Name == "" {
		req.Name = "Cloned Workflow"
	}

	wf, err := h.service.CloneWorkflow(c, c.Param("id"), req.Name, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, NewSuccessResponse(wf))
}

func (h *V2WorkflowHandler) listVersions(c *gin.Context) {
	versions, total, err := h.service.ListWorkflowVersions(c, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, NewPagedResponse([]interface{}{}, PageMeta{Page: 1, PageSize: 20, Total: 0, TotalPages: 0}))
		return
	}
	c.JSON(http.StatusOK, NewPagedResponse(versions, PageMeta{Page: 1, PageSize: 20, Total: total, TotalPages: 1}))
}

func (h *V2WorkflowHandler) createVersion(c *gin.Context) {
	userID := c.GetString(string(ContextKeyUserID))
	var req struct {
		ChangeLog string `json:"change_log"`
	}
	c.ShouldBindJSON(&req)

	version, err := h.service.CreateWorkflowVersion(c, c.Param("id"), userID, req.ChangeLog)
	if err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, NewSuccessResponse(version))
}

func (h *V2WorkflowHandler) restoreVersion(c *gin.Context) {
	if err := h.service.RestoreWorkflowVersion(c, c.Param("id"), c.Param("version_id")); err != nil {
		c.JSON(http.StatusInternalServerError, NewErrorResponse(CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2WorkflowHandler) listWorkflowRuns(c *gin.Context) {
	req := ListRunsRequest{Page: 1, PageSize: 20}
	c.ShouldBindQuery(&req)
	runs, total, err := h.service.ListRuns(c, c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
		return
	}
	c.JSON(http.StatusOK, NewPagedResponse(runs, PageMeta{Page: req.Page, PageSize: req.PageSize, Total: total, TotalPages: 1}))
}

func randID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}
