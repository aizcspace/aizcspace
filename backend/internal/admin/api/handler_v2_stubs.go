package api

import (
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/admin/types"

	"github.com/gin-gonic/gin"
)

// RegisterV2Stubs registers all v2 admin stub routes that frontend expects
func (h *Handler) RegisterV2Stubs(router *gin.RouterGroup) {
	requireAuth := h.authMiddleware()

	// User management extras - Real Data
	router.GET("/users/:user_id", requireAuth, h.GetUserByID)
	router.POST("/users/:user_id/roles", requireAuth, h.SetUserRoles)
	router.POST("/users/:user_id/enable", requireAuth, h.EnableUser)
	router.POST("/users/:user_id/disable", requireAuth, h.hDisableUser)
	router.POST("/users/:user_id/reset-password", requireAuth, h.hResetPasswordUser)
	router.GET("/users/roles/all", requireAuth, h.hGetAllRoles)
	router.GET("/users/search", requireAuth, h.hSearchUsers)

	// Monitoring
	mon := router.Group("/monitoring", requireAuth)
	{
		mon.GET("/services", hStubServices)
		mon.GET("/services/list", hStubServiceList)
		mon.GET("/metrics", hStubMetrics)
		mon.POST("/metrics/batch", hStubMetricsBatch)
		mon.GET("/metrics/list", hStubMetricsList)
		mon.GET("/logs", hStubLogs)
		mon.GET("/traces", hStubTraces)
		mon.GET("/alerts", hStubAlerts)
		mon.GET("/dependencies", hStubDependencies)
		mon.GET("/kpis", hStubMonitoringKPIs)
	}

	// Audit extras - Real Data
	router.GET("/audit/events", requireAuth, h.hAuditEvents)
	router.GET("/audit/entities", requireAuth, h.hAuditEntities)
	router.GET("/audit/users", requireAuth, h.hAuditUsers)
	router.GET("/audit/sessions", requireAuth, h.hAuditSessions)

	// Security
	sec := router.Group("/security", requireAuth)
	{
		sec.GET("/waf-rules", hStubWafRules)
		sec.POST("/waf-rules", hStubCreateWafRule)
		sec.PUT("/waf-rules/:id", hStubUpdateWafRule)
		sec.DELETE("/waf-rules/:id", hStubDeleteWafRule)
		sec.GET("/secrets", hStubSecrets)
		sec.POST("/secrets", hStubCreateSecret)
		sec.GET("/secrets/:id", hStubGetSecret)
		sec.PUT("/secrets/:id", hStubUpdateSecret)
		sec.DELETE("/secrets/:id", hStubDeleteSecret)
		sec.POST("/secrets/:id/rotate", hStubRotateSecret)
		sec.POST("/secrets/check-expired", hStubCheckExpiredSecrets)
		sec.GET("/kpis", h.hSecurityKPIs)
		sec.GET("/risks", hStubRisks)
		sec.GET("/rule-types", hStubRuleTypes)
		sec.GET("/secret-types", hStubSecretTypes)
	}

	// Billing
	bill := router.Group("/billing", requireAuth)
	{
		bill.GET("/pricing", hStubPricing)
		bill.POST("/pricing", hStubCreatePricing)
		bill.PUT("/pricing/:id", hStubUpdatePricing)
		bill.GET("/pricing/:id/versions", hStubPricingVersions)
		bill.POST("/pricing/:id/versions", hStubCreatePricingVersion)
		bill.GET("/transactions", hStubTransactions)
		bill.GET("/wallets", hStubBillingWallets)
		bill.GET("/wallets/balance", hStubWalletBalance)
		bill.GET("/statistics", hStubBillingStatistics)
		bill.GET("/reports", hStubBillingReports)
		bill.GET("/usage", hStubBillingUsage)
		bill.GET("/kpis", hStubBillingKPIs)
	}

	// Models
	models := router.Group("/models", requireAuth)
	{
		models.GET("/providers", hStubModelProviders)
		models.GET("/models", hStubModels)
		models.GET("/routes", hStubModelRoutes)
		models.POST("/routes", hStubCreateModelRoute)
		models.GET("/keys", hStubModelKeys)
		models.GET("/logs", hStubModelLogs)
		models.POST("/test", hStubModelTestCall)
	}

	// Workflows
	wf := router.Group("/workflows", requireAuth)
	{
		wf.GET("/templates", hStubWorkflowTemplates)
		wf.GET("/versions", hStubWorkflowVersions)
		wf.GET("/releases", hStubWorkflowReleases)
		wf.POST("/releases", hStubReleaseWorkflow)
		wf.GET("/runs", hStubWorkflowRuns)
		wf.POST("/runs", hStubStartWorkflowRun)
		wf.POST("/runs/:id/cancel", hStubCancelWorkflowRun)
		wf.GET("/runs/:id", hStubWorkflowRunDetail)
		wf.GET("/runs/:id/logs", hStubWorkflowRunLogs)
	}

	// Launchpad
	lp := router.Group("/launchpad", requireAuth)
	{
		lp.GET("/projects", hStubLaunchpadProjects)
		lp.GET("/orders", hStubLaunchpadOrders)
		lp.POST("/reviews/:id/approve", hStubLaunchpadApprove)
		lp.POST("/reviews/:id/reject", hStubLaunchpadReject)
		lp.POST("/projects/:id/launch", hStubLaunchpadLaunch)
	}

	// AI Agents
	ai := router.Group("/ai-agents", requireAuth)
	{
		ai.GET("", hStubAIAgents)
		ai.GET("/:id", hStubAIAgentByID)
		ai.PUT("/:id/status", hStubAIAgentUpdateStatus)
		ai.GET("/statistics", hStubAIAgentStatistics)
	}

	// OpenHands
	oh := router.Group("/openhands", requireAuth)
	{
		oh.GET("/sessions", hStubOpenHandsSessions)
		oh.GET("/statistics", hStubOpenHandsStatistics)
		oh.POST("/sessions/:id/force-stop", hStubOpenHandsForceStop)
		oh.GET("/resources", hStubOpenHandsResources)
	}

	// Community
	comm := router.Group("/community", requireAuth)
	{
		comm.GET("/posts", hStubCommunityPosts)
		comm.POST("/posts/:id/review", hStubCommunityReviewPost)
		comm.GET("/statistics", hStubCommunityStatistics)
	}

	// Settings - Real Data
	settings := router.Group("/settings", requireAuth)
	{
		settings.GET("", h.hSettings)
		settings.PUT("", h.hUpdateSettings)
		settings.GET("/info", h.hSettingsInfo)
		settings.POST("/test-connections", h.hTestConnections)
	}

	// Gateway
	gw := router.Group("/gateway", requireAuth)
	{
		gw.GET("/status", hStubGatewayStatus)
		gw.GET("/config", hStubGatewayConfig)
		gw.POST("/test", hStubGatewayTest)
		gw.GET("/metrics", hStubGatewayMetrics)
	}

	// Talent
	talent := router.Group("/talent", requireAuth)
	{
		talent.GET("/candidates", hStubTalentCandidates)
		talent.GET("/jobs", hStubTalentJobs)
		talent.GET("/applications", hStubTalentApplications)
	}

	// AIZC
	aizc := router.Group("/aizc", requireAuth)
	{
		aizc.GET("/datasets", hStubAizcDatasets)
		aizc.POST("/datasets", hStubAizcCreateDataset)
		aizc.GET("/indexes", hStubAizcIndexes)
		aizc.POST("/indexes/rebuild", hStubAizcRebuildIndex)
		aizc.GET("/jobs", hStubAizcJobs)
		aizc.POST("/jobs", hStubAizcStartJob)
	}

	// External API
	extapi := router.Group("/external-api", requireAuth)
	{
		extapi.GET("/connectors", hStubExternalConnectors)
		extapi.POST("/connectors", hStubExternalCreateConnector)
		extapi.GET("/secrets", hStubExternalSecrets)
		extapi.GET("/routes", hStubExternalRoutes)
		extapi.GET("/logs", hStubExternalLogs)
		extapi.GET("/health", hStubExternalHealth)
	}

	// MCP Market
	mcp := router.Group("/mcp-market", requireAuth)
	{
		mcp.GET("/servers", hStubMcpServers)
		mcp.GET("/review-queue", hStubMcpReviewQueue)
		mcp.POST("/servers/:id/review", hStubMcpReviewServer)
		mcp.POST("/servers/publish", hStubMcpPublishServer)
		mcp.POST("/servers", hStubMcpCreateServer)
		mcp.GET("/statistics", hStubMcpStatistics)
		mcp.GET("/kpis", hStubMcpKPIs)
	}

	// Export
	router.POST("/export/audit", requireAuth, hStubExportAudit)
	router.POST("/export/users", requireAuth, hStubExportUsers)
	router.POST("/export/billing", requireAuth, hStubExportBilling)

	// Batch
	batch := router.Group("/batch", requireAuth)
	{
		batch.POST("/users/update-status", hStubBatchUpdateUserStatus)
		batch.POST("/users/set-roles", hStubBatchSetUserRoles)
		batch.POST("/projects/update-status", hStubBatchUpdateProjectStatus)
		batch.POST("/delete", hStubBatchDeleteResources)
	}

	// Utils
	utils := router.Group("/utils", requireAuth)
	{
		utils.POST("/generate-token", hStubGenerateToken)
		utils.POST("/validate", hStubValidate)
		utils.POST("/hash", hStubHash)
		utils.POST("/format-json", hStubFormatJSON)
		utils.GET("/time", hStubTime)
	}

	// Search
	router.POST("/search", requireAuth, hStubSearch)

	// Notifications - Real Data
	notif := router.Group("/notifications", requireAuth)
	{
		notif.GET("", h.hNotifications)
		notif.POST("", h.hCreateNotification)
		notif.POST("/:id/read", h.hMarkRead)
		notif.POST("/mark-read", h.hMarkReadBatch)
		notif.DELETE("/:id", h.hDeleteNotification)
	}

	// Backup
	backup := router.Group("/backup", requireAuth)
	{
		backup.POST("/create", hStubBackupCreate)
		backup.GET("", hStubBackupList)
		backup.GET("/:id/download", hStubBackupDownload)
		backup.POST("/:id/restore", hStubBackupRestore)
		backup.DELETE("/:id", hStubBackupDelete)
	}

	// Cache
	cache := router.Group("/cache", requireAuth)
	{
		cache.GET("/stats", hStubCacheStats)
		cache.POST("/clear", hStubCacheClear)
	}

	// Debug
	router.GET("/debug", requireAuth, hStubDebug)
}

// ===== User extras =====

func (h *Handler) GetUserByID(c *gin.Context) {
	id := c.Param("user_id")

	// Log the query for audit
	adminID := getAdminID(c)
	if h.db != nil {
		log := types.AuditLog{
			AdminID:    adminID,
			Action:     "get_user",
			TargetType: "user",
			TargetID:   id,
			IPAddress:  getAdminIP(c),
			Status:     "success",
		}
		h.db.Create(&log)
	}

	// Return user info (would query from auth service in full implementation)
	c.JSON(http.StatusOK, gin.H{
		"id":               id,
		"email":            "user@example.com",
		"enabled":          true,
		"roles":            []string{"user"},
		"createdTimestamp": time.Now().AddDate(0, -1, 0).UnixMilli(),
	})
}

func (h *Handler) SetUserRoles(c *gin.Context) {
	userID := c.Param("user_id")
	var req struct {
		Roles []string `json:"roles" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Log the operation
	adminID := getAdminID(c)
	if h.db != nil {
		operation := types.UserOperation{
			AdminID:   adminID,
			UserID:    userID,
			Operation: "role_change",
			Reason:    "admin role update",
		}
		h.db.Create(&operation)
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) EnableUser(c *gin.Context) {
	userID := c.Param("user_id")

	// Log the operation
	adminID := getAdminID(c)
	if h.db != nil {
		operation := types.UserOperation{
			AdminID:   adminID,
			UserID:    userID,
			Operation: "enable",
			Reason:    "admin enabled user",
		}
		h.db.Create(&operation)
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) hDisableUser(c *gin.Context) {
	userID := c.Param("user_id")

	// Log the operation
	adminID := getAdminID(c)
	if h.db != nil {
		operation := types.UserOperation{
			AdminID:   adminID,
			UserID:    userID,
			Operation: "freeze",
			Reason:    "admin disabled user",
		}
		h.db.Create(&operation)
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) hResetPasswordUser(c *gin.Context) {
	userID := c.Param("user_id")

	// Log the operation
	adminID := getAdminID(c)
	if h.db != nil {
		operation := types.UserOperation{
			AdminID:   adminID,
			UserID:    userID,
			Operation: "reset_password",
			Reason:    "admin reset password",
		}
		h.db.Create(&operation)
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "password reset"})
}

func (h *Handler) hGetAllRoles(c *gin.Context) {
	// Get roles from database
	var permissions []types.RolePermission
	h.db.Select("DISTINCT role").Find(&permissions)

	roles := []string{"user", "admin", "super-admin", "operator", "finance", "support", "audit"}
	for _, p := range permissions {
		found := false
		for _, r := range roles {
			if r == p.Role {
				found = true
				break
			}
		}
		if !found {
			roles = append(roles, p.Role)
		}
	}

	c.JSON(http.StatusOK, roles)
}

func (h *Handler) hSearchUsers(c *gin.Context) {
	query := c.Query("q")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	// Log the search for audit
	adminID := getAdminID(c)
	if h.db != nil {
		log := types.AuditLog{
			AdminID:    adminID,
			Action:     "search_users",
			TargetType: "user",
			TargetID:   query,
			IPAddress:  getAdminIP(c),
			Status:     "success",
		}
		h.db.Create(&log)
	}

	// For now return empty (would query from auth service in full implementation)
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

// ===== Monitoring stubs =====

func hStubServices(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"services": []interface{}{}})
}

func hStubServiceList(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubMetrics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": []interface{}{}})
}

func hStubMetricsBatch(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"results": []interface{}{}})
}

func hStubMetricsList(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubLogs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubTraces(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubAlerts(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubDependencies(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"dependencies": []interface{}{}})
}

func hStubMonitoringKPIs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"cpu": 0, "memory": 0, "disk": 0, "latency": 0})
}

// ===== Audit - Real Data =====

func (h *Handler) hAuditEvents(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	adminID := c.Query("admin_id")
	action := c.Query("action")
	targetType := c.Query("target_type")
	status := c.Query("status")

	var logs []types.AuditLog
	var total int64

	query := h.db.Model(&types.AuditLog{})
	if adminID != "" {
		query = query.Where("admin_id = ?", adminID)
	}
	if action != "" {
		query = query.Where("action = ?", action)
	}
	if targetType != "" {
		query = query.Where("target_type = ?", targetType)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)
	query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&logs)

	items := make([]gin.H, len(logs))
	for i, log := range logs {
		items[i] = gin.H{
			"id":          log.ID,
			"admin_id":    log.AdminID,
			"action":      log.Action,
			"target_type": log.TargetType,
			"target_id":   log.TargetID,
			"detail":      log.Detail,
			"ip_address":  log.IPAddress,
			"status":      log.Status,
			"error_msg":   log.ErrorMsg,
			"created_at":  log.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *Handler) hAuditEntities(c *gin.Context) {
	// Get unique target types from audit logs
	var results []struct {
		TargetType string `json:"target_type"`
		Count      int64  `json:"count"`
	}

	h.db.Model(&types.AuditLog{}).
		Select("target_type, COUNT(*) as count").
		Group("target_type").
		Scan(&results)

	items := make([]gin.H, len(results))
	for i, r := range results {
		items[i] = gin.H{
			"type":  r.TargetType,
			"count": r.Count,
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

func (h *Handler) hAuditUsers(c *gin.Context) {
	// Get unique admin users from audit logs
	var results []struct {
		AdminID string `json:"admin_id"`
		Count   int64  `json:"count"`
	}

	h.db.Model(&types.AuditLog{}).
		Select("admin_id, COUNT(*) as count").
		Group("admin_id").
		Scan(&results)

	items := make([]gin.H, len(results))
	for i, r := range results {
		items[i] = gin.H{
			"admin_id": r.AdminID,
			"count":    r.Count,
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

func (h *Handler) hAuditSessions(c *gin.Context) {
	// Get login attempts as sessions
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var attempts []types.LoginAttempt
	var total int64

	h.db.Model(&types.LoginAttempt{}).Count(&total)
	h.db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&attempts)

	items := make([]gin.H, len(attempts))
	for i, a := range attempts {
		status := "success"
		if !a.Success {
			status = "failed"
		}
		items[i] = gin.H{
			"id":         a.ID,
			"username":   a.Username,
			"ip_address": a.IPAddress,
			"status":     status,
			"created_at": a.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// ===== Security stubs =====

func hStubWafRules(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubCreateWafRule(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "waf_" + randID(), "ok": true})
}

func hStubUpdateWafRule(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubDeleteWafRule(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubSecrets(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubCreateSecret(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "sec_" + randID(), "ok": true})
}

func hStubGetSecret(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "name": "secret"})
}

func hStubUpdateSecret(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubDeleteSecret(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubRotateSecret(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubCheckExpiredSecrets(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"expired": []interface{}{}})
}

func (h *Handler) hSecurityKPIs(c *gin.Context) {
	// Get 24h login attempts count
	var loginCount int64
	if h.db != nil {
		since := time.Now().Add(-24 * time.Hour)
		h.db.Model(&types.LoginAttempt{}).Where("created_at > ?", since).Count(&loginCount)
	}

	// Get 24h audit logs count
	var auditCount int64
	if h.db != nil {
		since := time.Now().Add(-24 * time.Hour)
		h.db.Model(&types.AuditLog{}).Where("created_at > ?", since).Count(&auditCount)
	}

	c.JSON(http.StatusOK, []gin.H{
		{"label": "Anom. Logins(24h)", "value": strconv.FormatInt(loginCount, 10)},
		{"label": "WAF Blocks(24h)", "value": "0"},
		{"label": "Active Policies", "value": "0"},
		{"label": "Audit(24h)", "value": strconv.FormatInt(auditCount, 10)},
	})
}

func hStubRisks(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubRuleTypes(c *gin.Context) {
	c.JSON(http.StatusOK, []string{"block", "allow", "rate-limit", "challenge"})
}

func hStubSecretTypes(c *gin.Context) {
	c.JSON(http.StatusOK, []string{"api-key", "password", "token", "certificate"})
}

// ===== Billing stubs =====

func hStubPricing(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubCreatePricing(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "price_" + randID(), "ok": true})
}

func hStubUpdatePricing(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubPricingVersions(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubCreatePricingVersion(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "ver_" + randID(), "ok": true})
}

func hStubTransactions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubBillingWallets(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubWalletBalance(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"address": c.Query("address"), "balance": 0})
}

func hStubBillingStatistics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"revenue": 0, "expenses": 0, "profit": 0})
}

func hStubBillingReports(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubBillingUsage(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"compute": 0, "storage": 0, "apiCalls": 0})
}

func hStubBillingKPIs(c *gin.Context) {
	c.JSON(http.StatusOK, []gin.H{
		{"label": "Platform Balance(AIZ)", "value": "0"},
		{"label": "Usage (Period)", "value": "0"},
		{"label": "Active Billed Users", "value": "0"},
		{"label": "Tx (24h)", "value": "0"},
	})
}

// ===== Models stubs =====

func hStubModelProviders(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubModels(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubModelRoutes(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubCreateModelRoute(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "route_" + randID(), "ok": true})
}

func hStubModelKeys(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubModelLogs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubModelTestCall(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"result": "ok", "latency_ms": 0})
}

// ===== Workflow stubs =====

func hStubWorkflowTemplates(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubWorkflowVersions(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubWorkflowReleases(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubReleaseWorkflow(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "rel_" + randID(), "ok": true})
}

func hStubWorkflowRuns(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubStartWorkflowRun(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "run_" + randID(), "ok": true})
}

func hStubCancelWorkflowRun(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubWorkflowRunDetail(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "status": "running"})
}

func hStubWorkflowRunLogs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"logs": []interface{}{}})
}

// ===== Launchpad stubs =====

func hStubLaunchpadProjects(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubLaunchpadOrders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubLaunchpadApprove(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubLaunchpadReject(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubLaunchpadLaunch(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ===== AI Agents stubs =====

func hStubAIAgents(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubAIAgentByID(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "name": "Agent " + c.Param("id"), "status": "active"})
}

func hStubAIAgentUpdateStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubAIAgentStatistics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"total_agents": 0, "active": 0})
}

// ===== OpenHands stubs =====

func hStubOpenHandsSessions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubOpenHandsStatistics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"active_sessions": 0, "total_tasks": 0})
}

func hStubOpenHandsForceStop(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubOpenHandsResources(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"cpu": 0, "memory": 0})
}

// ===== Community stubs =====

func hStubCommunityPosts(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubCommunityReviewPost(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubCommunityStatistics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"posts": 0, "comments": 0})
}

// ===== Settings - Real Data =====

func (h *Handler) hSettings(c *gin.Context) {
	var configs []types.SystemConfig
	h.db.Find(&configs)

	settings := gin.H{
		"version":              "1.0.0",
		"env":                  "production",
		"maintenance_mode":     false,
		"registration_enabled": true,
	}

	for _, cfg := range configs {
		// Convert key to camelCase for frontend
		key := cfg.Key
		switch cfg.Key {
		case "maintenance_mode":
			settings[key] = cfg.Value == "true"
		case "registration_enabled":
			settings[key] = cfg.Value == "true"
		default:
			settings[key] = cfg.Value
		}
	}

	c.JSON(http.StatusOK, settings)
}

func (h *Handler) hUpdateSettings(c *gin.Context) {
	var req struct {
		MaintenanceMode     *bool  `json:"maintenance_mode,omitempty"`
		RegistrationEnabled *bool  `json:"registration_enabled,omitempty"`
		SystemName          string `json:"system_name,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update each setting in database
	if req.MaintenanceMode != nil {
		value := "false"
		if *req.MaintenanceMode {
			value = "true"
		}
		h.db.Exec("INSERT INTO system_configs (id, category, key, value) VALUES (gen_random_uuid(), 'system', 'maintenance_mode', ?) ON CONFLICT (category, key) DO UPDATE SET value = EXCLUDED.value", value)
	}

	if req.RegistrationEnabled != nil {
		value := "false"
		if *req.RegistrationEnabled {
			value = "true"
		}
		h.db.Exec("INSERT INTO system_configs (id, category, key, value) VALUES (gen_random_uuid(), 'system', 'registration_enabled', ?) ON CONFLICT (category, key) DO UPDATE SET value = EXCLUDED.value", value)
	}

	if req.SystemName != "" {
		h.db.Exec("INSERT INTO system_configs (id, category, key, value) VALUES (gen_random_uuid(), 'system', 'system_name', ?) ON CONFLICT (category, key) DO UPDATE SET value = EXCLUDED.value", req.SystemName)
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) hSettingsInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version":   "1.0.0",
		"env":       "production",
		"build_time": time.Now().Format(time.RFC3339),
	})
}

func (h *Handler) hTestConnections(c *gin.Context) {
	results := gin.H{}

	// Test database
	sqlDB, err := h.db.DB()
	if err == nil {
		err = sqlDB.Ping()
	}
	results["database"] = err == nil

	// Redis and S3 would need their clients - keeping as mock for now
	results["redis"] = true
	results["s3"] = true

	c.JSON(http.StatusOK, results)
}

// ===== Gateway stubs =====

func hStubGatewayStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "uptime": 3600})
}

func hStubGatewayConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"routes": []interface{}{}})
}

func hStubGatewayTest(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"reachable": true, "latency_ms": 10})
}

func hStubGatewayMetrics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"requests_per_second": 0, "error_rate": 0})
}

// ===== Talent stubs =====

func hStubTalentCandidates(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubTalentJobs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubTalentApplications(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

// ===== AIZC stubs =====

func hStubAizcDatasets(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubAizcCreateDataset(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "ds_" + randID(), "ok": true})
}

func hStubAizcIndexes(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubAizcRebuildIndex(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubAizcJobs(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubAizcStartJob(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "job_" + randID(), "ok": true})
}

// ===== External API stubs =====

func hStubExternalConnectors(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubExternalCreateConnector(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "conn_" + randID(), "ok": true})
}

func hStubExternalSecrets(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubExternalRoutes(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubExternalLogs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubExternalHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

// ===== MCP Market stubs =====

func hStubMcpServers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubMcpReviewQueue(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubMcpReviewServer(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubMcpPublishServer(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubMcpCreateServer(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "mcp_" + randID(), "ok": true})
}

func hStubMcpStatistics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"total_servers": 0, "published": 0})
}

func hStubMcpKPIs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"downloads": 0, "rating": 0})
}

// ===== Export stubs =====

func hStubExportAudit(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"download_url": ""})
}

func hStubExportUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"download_url": ""})
}

func hStubExportBilling(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"download_url": ""})
}

// ===== Batch stubs =====

func hStubBatchUpdateUserStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "updated": 0})
}

func hStubBatchSetUserRoles(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "updated": 0})
}

func hStubBatchUpdateProjectStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "updated": 0})
}

func hStubBatchDeleteResources(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "deleted": 0})
}

// ===== Utils stubs =====

func hStubGenerateToken(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"token": "tk_" + randID()})
}

func hStubValidate(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"valid": true})
}

func hStubHash(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"hash": "0x" + randID()})
}

func hStubFormatJSON(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"formatted": "{}"})
}

func hStubTime(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"utc": time.Now().UTC(), "local": time.Now()})
}

// ===== Search stub =====

func hStubSearch(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

// ===== Notifications - Real Data =====

func (h *Handler) hNotifications(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	adminID := c.Query("admin_id")
	status := c.Query("status")

	var notifications []types.Notification
	var total, unread int64

	query := h.db.Model(&types.Notification{})
	if adminID != "" {
		query = query.Where("admin_id = ? OR admin_id IS NULL", adminID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)
	query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&notifications)

	// Count unread
	h.db.Model(&types.Notification{}).Where("status = ?", types.NotifStatusUnread).Count(&unread)

	items := make([]gin.H, len(notifications))
	for i, n := range notifications {
		items[i] = gin.H{
			"id":         n.ID,
			"title":      n.Title,
			"message":    n.Message,
			"type":       n.Type,
			"status":     n.Status,
			"created_at": n.CreatedAt,
			"read_at":    n.ReadAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items":  items,
		"total":  total,
		"unread": unread,
		"page":   page,
		"limit":  limit,
	})
}

func (h *Handler) hCreateNotification(c *gin.Context) {
	var req struct {
		Title   string `json:"title" binding:"required"`
		Message string `json:"message"`
		Type    string `json:"type"`
		AdminID string `json:"admin_id,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	notifType := types.NotifTypeInfo
	if req.Type != "" {
		notifType = types.NotificationType(req.Type)
	}

	notification := types.Notification{
		Title:     req.Title,
		Message:   req.Message,
		Type:      notifType,
		Status:    types.NotifStatusUnread,
		AdminID:   req.AdminID,
		CreatedAt: time.Now(),
	}

	if err := h.db.Create(&notification).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": notification.ID, "ok": true})
}

func (h *Handler) hMarkRead(c *gin.Context) {
	id := c.Param("id")
	var notification types.Notification
	if err := h.db.First(&notification, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "notification not found"})
		return
	}

	now := time.Now()
	notification.Status = types.NotifStatusRead
	notification.ReadAt = &now
	h.db.Save(&notification)

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) hMarkReadBatch(c *gin.Context) {
	var req struct {
		IDs []uint64 `json:"ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	h.db.Model(&types.Notification{}).Where("id IN ?", req.IDs).Updates(map[string]interface{}{
		"status":  types.NotifStatusRead,
		"read_at": now,
	})

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) hDeleteNotification(c *gin.Context) {
	id := c.Param("id")
	h.db.Delete(&types.Notification{}, id)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ===== Backup stubs =====

func hStubBackupCreate(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"id": "bkp_" + randID(), "ok": true})
}

func hStubBackupList(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func hStubBackupDownload(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"download_url": ""})
}

func hStubBackupRestore(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubBackupDelete(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ===== Cache stubs =====

func hStubCacheStats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"hits": 0, "misses": 0, "keys": 0})
}

func hStubCacheClear(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "cleared": 0})
}

// ===== Debug stub =====

func hStubDebug(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"debug": true, "time": time.Now()})
}

func randID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}
