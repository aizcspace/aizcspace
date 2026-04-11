-- Drop trigger
DROP TRIGGER IF EXISTS update_workflow_webhooks_updated_at ON workflow_webhooks;

-- Drop indexes
DROP INDEX IF EXISTS idx_workflow_webhooks_allowed_ips_gin;
DROP INDEX IF EXISTS idx_workflow_webhooks_workflow_active;
DROP INDEX IF EXISTS idx_workflow_webhooks_created_at;
DROP INDEX IF EXISTS idx_workflow_webhooks_deleted_at;
DROP INDEX IF EXISTS idx_workflow_webhooks_created_by;
DROP INDEX IF EXISTS idx_workflow_webhooks_is_active;
DROP INDEX IF EXISTS idx_workflow_webhooks_workflow;

-- Drop table
DROP TABLE IF EXISTS workflow_webhooks;
