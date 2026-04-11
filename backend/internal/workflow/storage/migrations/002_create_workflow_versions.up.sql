-- Create workflow_versions table
CREATE TABLE IF NOT EXISTS workflow_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL,
    version INT NOT NULL,
    nodes JSONB DEFAULT '[]'::jsonb,
    edges JSONB DEFAULT '[]'::jsonb,
    variables JSONB DEFAULT '{}'::jsonb,
    change_log TEXT,
    created_by UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Foreign key constraint
    CONSTRAINT fk_workflow_versions_workflow
        FOREIGN KEY (workflow_id)
        REFERENCES workflows(id)
        ON DELETE CASCADE
);

-- Create indexes for workflow_versions table
CREATE INDEX IF NOT EXISTS idx_workflow_versions_workflow ON workflow_versions(workflow_id);
CREATE INDEX IF NOT EXISTS idx_workflow_versions_version ON workflow_versions(version);
CREATE INDEX IF NOT EXISTS idx_workflow_versions_created_by ON workflow_versions(created_by);
CREATE INDEX IF NOT EXISTS idx_workflow_versions_created_at ON workflow_versions(created_at DESC);

-- Create unique constraint for workflow_id + version combination
CREATE UNIQUE INDEX IF NOT EXISTS idx_workflow_versions_unique
    ON workflow_versions(workflow_id, version);

-- Create GIN indexes for JSONB columns
CREATE INDEX IF NOT EXISTS idx_workflow_versions_nodes_gin ON workflow_versions USING GIN (nodes);
CREATE INDEX IF NOT EXISTS idx_workflow_versions_edges_gin ON workflow_versions USING GIN (edges);

-- Add table comments
COMMENT ON TABLE workflow_versions IS 'Stores version history of workflows';
COMMENT ON COLUMN workflow_versions.id IS 'Unique identifier for the version record';
COMMENT ON COLUMN workflow_versions.workflow_id IS 'Reference to the parent workflow';
COMMENT ON COLUMN workflow_versions.version IS 'Version number (incremental)';
COMMENT ON COLUMN workflow_versions.nodes IS 'Snapshot of nodes at this version';
COMMENT ON COLUMN workflow_versions.edges IS 'Snapshot of edges at this version';
COMMENT ON COLUMN workflow_versions.variables IS 'Snapshot of variables at this version';
COMMENT ON COLUMN workflow_versions.change_log IS 'Description of changes in this version';
COMMENT ON COLUMN workflow_versions.created_by IS 'ID of the user who created this version';
