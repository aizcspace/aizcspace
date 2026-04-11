// Package api provides HTTP API layer for the workflow module.
//
// This package implements RESTful API endpoints for workflow management,
// execution control, AI generation, and node type management.
//
// API Endpoints:
//
// Workflow Management:
//   POST   /api/v1/workflows              - Create workflow
//   GET    /api/v1/workflows              - List workflows
//   GET    /api/v1/workflows/:id          - Get workflow
//   PUT    /api/v1/workflows/:id          - Update workflow
//   DELETE /api/v1/workflows/:id          - Delete workflow
//   POST   /api/v1/workflows/:id/execute  - Execute workflow
//   GET    /api/v1/workflows/:id/runs     - List execution history
//
// Execution Management:
//   GET    /api/v1/runs/:id               - Get execution details
//   POST   /api/v1/runs/:id/cancel        - Cancel execution
//   GET    /api/v1/runs/:id/logs          - Get execution logs
//   GET    /api/v1/runs/:id/stream        - Stream execution results (SSE)
//
// AI Generation:
//   POST   /api/v1/workflows/generate     - AI generate workflow
//   POST   /api/v1/workflows/validate     - Validate workflow
//
// Node Types:
//   GET    /api/v1/nodes/types            - Get supported node types
//   GET    /api/v1/nodes/:type/schema     - Get node configuration schema
//
// Admin Endpoints:
//   GET    /api/v1/admin/workflows        - List all workflows (admin only)
//   GET    /api/v1/admin/runs             - List all runs (admin only)
//   GET    /api/v1/admin/stats            - Get system statistics (admin only)
//
// Middleware:
//   - Authentication (JWT/Keycloak)
//   - Rate Limiting
//   - CORS
//   - Request ID
//   - Workspace Context
//   - Request Validation
//   - Timeout Control
//   - Recovery
//
// Example Usage:
//
//	service := NewWorkflowService(...)
//	handler := NewWorkflowHandler(service)
//	router := SetupRouter(handler, DefaultRouterConfig())
//	router.Run(":8080")
//
package api
