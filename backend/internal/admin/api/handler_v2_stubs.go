package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// RegisterV2Stubs registers all v2 admin stub routes that frontend expects
func (h *Handler) RegisterV2Stubs(router *gin.RouterGroup) {
	requireAuth := h.authMiddleware()

	// User management extras
	router.GET("/users/:user_id", requireAuth, h.GetUserByID)
	router.POST("/users/:user_id/roles", requireAuth, h.SetUserRoles)
	router.POST("/users/:user_id/enable", requireAuth, h.EnableUser)
	router.POST("/users/:user_id/disable", requireAuth, hDisableUser)
	router.POST("/users/:user_id/reset-password", requireAuth, hResetPasswordUser)
	router.GET("/users/roles/all", requireAuth, hGetAllRoles)
	router.GET("/users/search", requireAuth, hSearchUsers)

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

	// Audit extras
	router.GET("/audit/events", requireAuth, hStubAuditEvents)
	router.GET("/audit/entities", requireAuth, hStubAuditEntities)
	router.GET("/audit/users", requireAuth, hStubAuditUsers)
	router.GET("/audit/sessions", requireAuth, hStubAuditSessions)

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
		sec.GET("/kpis", hStubSecurityKPIs)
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

	// Settings
	settings := router.Group("/settings", requireAuth)
	{
		settings.GET("", hStubSettings)
		settings.PUT("", hStubUpdateSettings)
		settings.GET("/info", hStubSettingsInfo)
		settings.POST("/test-connections", hStubTestConnections)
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

	// Notifications
	notif := router.Group("/notifications", requireAuth)
	{
		notif.GET("", hStubNotifications)
		notif.POST("", hStubCreateNotification)
		notif.POST("/:id/read", hStubMarkRead)
		notif.POST("/mark-read", hStubMarkReadBatch)
		notif.DELETE("/:id", hStubDeleteNotification)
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
	c.JSON(http.StatusOK, gin.H{
		"id":        id,
		"email":     "user@example.com",
		"enabled":   true,
		"roles":     []string{"user"},
		"createdTimestamp": time.Now().AddDate(0, -1, 0).UnixMilli(),
	})
}

func (h *Handler) SetUserRoles(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) EnableUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hDisableUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hResetPasswordUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "password reset"})
}

func hGetAllRoles(c *gin.Context) {
	c.JSON(http.StatusOK, []string{"user", "admin", "super-admin", "operator", "finance", "support", "audit"})
}

func hSearchUsers(c *gin.Context) {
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

// ===== Audit stubs =====

func hStubAuditEvents(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0, "page": 1, "limit": 20})
}

func hStubAuditEntities(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubAuditUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func hStubAuditSessions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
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

func hStubSecurityKPIs(c *gin.Context) {
	c.JSON(http.StatusOK, []gin.H{
		{"label": "Anom. Logins(24h)", "value": "0"},
		{"label": "WAF Blocks(24h)", "value": "0"},
		{"label": "Active Policies", "value": "0"},
		{"label": "Audit(24h)", "value": "0"},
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

// ===== Settings stubs =====

func hStubSettings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"maintenance_mode": false, "registration_enabled": true})
}

func hStubUpdateSettings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubSettingsInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"version": "1.0.0", "env": "production"})
}

func hStubTestConnections(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"database": true, "redis": true, "s3": true})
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

// ===== Notifications stubs =====

func hStubNotifications(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0, "unread": 0})
}

func hStubCreateNotification(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"id": "notif_" + randID(), "ok": true})
}

func hStubMarkRead(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubMarkReadBatch(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func hStubDeleteNotification(c *gin.Context) {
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
