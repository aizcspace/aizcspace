-- Create workflow_runs table
CREATE TABLE IF NOT EXISTS workflow_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    input JSONB DEFAULT '{}'::jsonb,
    output JSONB DEFAULT '{}'::jsonb,
    error TEXT,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_by UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    duration BIGINT,
    trigger_type VARCHAR(50) DEFAULT 'manual',
    trigger_info JSONB DEFAULT '{}'::jsonb,

    -- Foreign key constraint
    CONSTRAINT fk_workflow_runs_workflow
        FOREIGN KEY (workflow_id)
        REFERENCES workflows(id)
        ON DELETE CASCADE
);

-- Create indexes for workflow_runs table
CREATE INDEX IF NOT EXISTS idx_workflow_runs_workflow ON workflow_runs(workflow_id);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_status ON workflow_runs(status);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_created_by ON workflow_runs(created_by);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_created_at ON workflow_runs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_started_at ON workflow_runs(started_at);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_completed_at ON workflow_runs(completed_at);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_trigger_type ON workflow_runs(trigger_type);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_workflow_runs_workflow_status ON workflow_runs(workflow_id, status);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_workflow_created ON workflow_runs(workflow_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_creator_status ON workflow_runs(created_by, status);

-- Create GIN indexes for JSONB columns
CREATE INDEX IF NOT EXISTS idx_workflow_runs_input_gin ON workflow_runs USING GIN (input);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_output_gin ON workflow_runs USING GIN (output);
CREATE INDEX IF NOT EXISTS idx_workflow_runs_trigger_info_gin ON workflow_runs USING GIN (trigger_info);

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER update_workflow_runs_updated_at
    BEFORE UPDATE ON workflow_runs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add partial index for active runs (running or pending)
CREATE INDEX IF NOT EXISTS idx_workflow_runs_active
    ON workflow_runs(workflow_id, created_by)
    WHERE status IN ('pending', 'running', 'paused');

-- Add table comments
COMMENT ON TABLE workflow_runs IS 'Stores execution records of workflows';
COMMENT ON COLUMN workflow_runs.id IS 'Unique identifier for the run';
COMMENT ON COLUMN workflow_runs.workflow_id IS 'Reference to the workflow definition';
COMMENT ON COLUMN workflow_runs.status IS 'Run status: pending, running, completed, failed, cancelled, paused';
COMMENT ON COLUMN workflow_runs.input IS 'Input data for the workflow execution';
COMMENT ON COLUMN workflow_runs.output IS 'Output data from the workflow execution';
COMMENT ON COLUMN workflow_runs.error IS 'Error message if the run failed';
COMMENT ON COLUMN workflow_runs.started_at IS 'Timestamp when the run started';
COMMENT ON COLUMN workflow_runs.completed_at IS 'Timestamp when the run completed';
COMMENT ON COLUMN workflow_runs.created_by IS 'ID of the user who triggered this run';
COMMENT ON COLUMN workflow_runs.duration IS 'Execution duration in milliseconds';
COMMENT ON COLUMN workflow_runs.trigger_type IS 'How the run was triggered: manual, webhook, schedule, event, api';
COMMENT ON COLUMN workflow_runs.trigger_info IS 'Additional information about the trigger';
