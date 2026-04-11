-- Create workflow_webhooks table
CREATE TABLE IF NOT EXISTS workflow_webhooks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    secret VARCHAR(255),
    is_active BOOLEAN DEFAULT TRUE,
    auth_type VARCHAR(50) DEFAULT 'none',
    allowed_ips JSONB DEFAULT '[]'::jsonb,
    run_count INT DEFAULT 0,
    last_run_at TIMESTAMP,
    created_by UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,

    -- Foreign key constraint
    CONSTRAINT fk_workflow_webhooks_workflow
        FOREIGN KEY (workflow_id)
        REFERENCES workflows(id)
        ON DELETE CASCADE
);

-- Create indexes for workflow_webhooks table
CREATE INDEX IF NOT EXISTS idx_workflow_webhooks_workflow ON workflow_webhooks(workflow_id);
CREATE INDEX IF NOT EXISTS idx_workflow_webhooks_is_active ON workflow_webhooks(is_active);
CREATE INDEX IF NOT EXISTS idx_workflow_webhooks_created_by ON workflow_webhooks(created_by);
CREATE INDEX IF NOT EXISTS idx_workflow_webhooks_deleted_at ON workflow_webhooks(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_workflow_webhooks_created_at ON workflow_webhooks(created_at DESC);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_workflow_webhooks_workflow_active ON workflow_webhooks(workflow_id, is_active);

-- Create GIN indexes for JSONB columns
CREATE INDEX IF NOT EXISTS idx_workflow_webhooks_allowed_ips_gin ON workflow_webhooks USING GIN (allowed_ips);

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER update_workflow_webhooks_updated_at
    BEFORE UPDATE ON workflow_webhooks
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add table comments
COMMENT ON TABLE workflow_webhooks IS 'Stores webhook configurations for triggering workflow executions';
COMMENT ON COLUMN workflow_webhooks.id IS 'Unique identifier for the webhook';
COMMENT ON COLUMN workflow_webhooks.workflow_id IS 'Reference to the workflow to trigger';
COMMENT ON COLUMN workflow_webhooks.secret IS 'Secret key for webhook signature verification';
COMMENT ON COLUMN workflow_webhooks.is_active IS 'Whether the webhook is currently active';
COMMENT ON COLUMN workflow_webhooks.auth_type IS 'Authentication type: none, secret, jwt, api_key';
COMMENT ON COLUMN workflow_webhooks.allowed_ips IS 'JSON array of allowed IP addresses for security';
COMMENT ON COLUMN workflow_webhooks.run_count IS 'Total number of webhook-triggered executions';
COMMENT ON COLUMN workflow_webhooks.last_run_at IS 'Timestamp of the last webhook-triggered execution';
