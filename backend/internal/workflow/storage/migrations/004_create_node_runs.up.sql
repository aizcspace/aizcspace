-- Create node_runs table
CREATE TABLE IF NOT EXISTS node_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL,
    node_id VARCHAR(255) NOT NULL,
    node_type VARCHAR(100) NOT NULL,
    node_name VARCHAR(255),
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    input JSONB DEFAULT '{}'::jsonb,
    output JSONB DEFAULT '{}'::jsonb,
    error TEXT,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    retry_count INT DEFAULT 0,
    max_retries INT DEFAULT 3,
    execution_order INT,
    dependencies JSONB DEFAULT '[]'::jsonb,
    duration BIGINT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Foreign key constraint
    CONSTRAINT fk_node_runs_workflow_run
        FOREIGN KEY (run_id)
        REFERENCES workflow_runs(id)
        ON DELETE CASCADE
);

-- Create indexes for node_runs table
CREATE INDEX IF NOT EXISTS idx_node_runs_run ON node_runs(run_id);
CREATE INDEX IF NOT EXISTS idx_node_runs_node_id ON node_runs(node_id);
CREATE INDEX IF NOT EXISTS idx_node_runs_node_type ON node_runs(node_type);
CREATE INDEX IF NOT EXISTS idx_node_runs_status ON node_runs(status);
CREATE INDEX IF NOT EXISTS idx_node_runs_execution_order ON node_runs(execution_order);
CREATE INDEX IF NOT EXISTS idx_node_runs_created_at ON node_runs(created_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_node_runs_run_node ON node_runs(run_id, node_id);
CREATE INDEX IF NOT EXISTS idx_node_runs_run_status ON node_runs(run_id, status);
CREATE INDEX IF NOT EXISTS idx_node_runs_run_order ON node_runs(run_id, execution_order);

-- Create GIN indexes for JSONB columns
CREATE INDEX IF NOT EXISTS idx_node_runs_input_gin ON node_runs USING GIN (input);
CREATE INDEX IF NOT EXISTS idx_node_runs_output_gin ON node_runs USING GIN (output);
CREATE INDEX IF NOT EXISTS idx_node_runs_dependencies_gin ON node_runs USING GIN (dependencies);

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER update_node_runs_updated_at
    BEFORE UPDATE ON node_runs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add partial index for nodes that can be retried
CREATE INDEX IF NOT EXISTS idx_node_runs_retryable
    ON node_runs(run_id, node_id, retry_count)
    WHERE status = 'failed' AND retry_count < max_retries;

-- Add table comments
COMMENT ON TABLE node_runs IS 'Stores execution records of individual nodes within workflow runs';
COMMENT ON COLUMN node_runs.id IS 'Unique identifier for the node run';
COMMENT ON COLUMN node_runs.run_id IS 'Reference to the parent workflow run';
COMMENT ON COLUMN node_runs.node_id IS 'ID of the node in the workflow definition';
COMMENT ON COLUMN node_runs.node_type IS 'Type of node: llm, condition, loop, http, code, rag, etc.';
COMMENT ON COLUMN node_runs.node_name IS 'Human-readable name of the node';
COMMENT ON COLUMN node_runs.status IS 'Node run status: pending, running, completed, failed, skipped, cancelled';
COMMENT ON COLUMN node_runs.input IS 'Input data for the node execution';
COMMENT ON COLUMN node_runs.output IS 'Output data from the node execution';
COMMENT ON COLUMN node_runs.error IS 'Error message if the node run failed';
COMMENT ON COLUMN node_runs.retry_count IS 'Number of retry attempts made';
COMMENT ON COLUMN node_runs.max_retries IS 'Maximum number of retry attempts allowed';
COMMENT ON COLUMN node_runs.execution_order IS 'Order of execution in the workflow';
COMMENT ON COLUMN node_runs.dependencies IS 'Array of node IDs that this node depends on';
COMMENT ON COLUMN node_runs.duration IS 'Execution duration in milliseconds';
