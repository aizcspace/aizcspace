-- Create workflow_schedules table
CREATE TABLE IF NOT EXISTS workflow_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    cron_expression VARCHAR(100) NOT NULL,
    timezone VARCHAR(50) DEFAULT 'UTC',
    input JSONB DEFAULT '{}'::jsonb,
    is_active BOOLEAN DEFAULT TRUE,
    last_run_at TIMESTAMP,
    next_run_at TIMESTAMP,
    run_count INT DEFAULT 0,
    created_by UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,

    -- Foreign key constraint
    CONSTRAINT fk_workflow_schedules_workflow
        FOREIGN KEY (workflow_id)
        REFERENCES workflows(id)
        ON DELETE CASCADE
);

-- Create indexes for workflow_schedules table
CREATE INDEX IF NOT EXISTS idx_workflow_schedules_workflow ON workflow_schedules(workflow_id);
CREATE INDEX IF NOT EXISTS idx_workflow_schedules_is_active ON workflow_schedules(is_active);
CREATE INDEX IF NOT EXISTS idx_workflow_schedules_created_by ON workflow_schedules(created_by);
CREATE INDEX IF NOT EXISTS idx_workflow_schedules_next_run ON workflow_schedules(next_run_at);
CREATE INDEX IF NOT EXISTS idx_workflow_schedules_deleted_at ON workflow_schedules(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_workflow_schedules_created_at ON workflow_schedules(created_at DESC);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_workflow_schedules_active_next ON workflow_schedules(is_active, next_run_at) WHERE is_active = TRUE;
CREATE INDEX IF NOT EXISTS idx_workflow_schedules_workflow_active ON workflow_schedules(workflow_id, is_active);

-- Create GIN indexes for JSONB columns
CREATE INDEX IF NOT EXISTS idx_workflow_schedules_input_gin ON workflow_schedules USING GIN (input);

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER update_workflow_schedules_updated_at
    BEFORE UPDATE ON workflow_schedules
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add table comments
COMMENT ON TABLE workflow_schedules IS 'Stores scheduled workflow execution configurations';
COMMENT ON COLUMN workflow_schedules.id IS 'Unique identifier for the schedule';
COMMENT ON COLUMN workflow_schedules.workflow_id IS 'Reference to the workflow to execute';
COMMENT ON COLUMN workflow_schedules.cron_expression IS 'Cron expression for scheduling (e.g., "0 0 * * *" for daily)';
COMMENT ON COLUMN workflow_schedules.timezone IS 'Timezone for the cron expression';
COMMENT ON COLUMN workflow_schedules.input IS 'Input data to pass to the workflow execution';
COMMENT ON COLUMN workflow_schedules.is_active IS 'Whether the schedule is currently active';
COMMENT ON COLUMN workflow_schedules.last_run_at IS 'Timestamp of the last execution';
COMMENT ON COLUMN workflow_schedules.next_run_at IS 'Calculated timestamp of the next execution';
COMMENT ON COLUMN workflow_schedules.run_count IS 'Total number of executions';
