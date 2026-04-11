-- Create workflows table
CREATE TABLE IF NOT EXISTS workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    version INT NOT NULL DEFAULT 1,
    nodes JSONB DEFAULT '[]'::jsonb,
    edges JSONB DEFAULT '[]'::jsonb,
    variables JSONB DEFAULT '{}'::jsonb,
    settings JSONB DEFAULT '{}'::jsonb,
    owner_id UUID NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    tags JSONB DEFAULT '[]'::jsonb,
    category VARCHAR(100),
    is_public BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Create indexes for workflows table
CREATE INDEX IF NOT EXISTS idx_workflows_name ON workflows(name);
CREATE INDEX IF NOT EXISTS idx_workflows_status ON workflows(status);
CREATE INDEX IF NOT EXISTS idx_workflows_owner ON workflows(owner_id);
CREATE INDEX IF NOT EXISTS idx_workflows_category ON workflows(category);
CREATE INDEX IF NOT EXISTS idx_workflows_is_public ON workflows(is_public);
CREATE INDEX IF NOT EXISTS idx_workflows_deleted_at ON workflows(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_workflows_created_at ON workflows(created_at DESC);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_workflows_owner_status ON workflows(owner_id, status);
CREATE INDEX IF NOT EXISTS idx_workflows_public_category ON workflows(is_public, category) WHERE is_public = TRUE;

-- Create GIN indexes for JSONB columns (for efficient JSON queries)
CREATE INDEX IF NOT EXISTS idx_workflows_nodes_gin ON workflows USING GIN (nodes);
CREATE INDEX IF NOT EXISTS idx_workflows_edges_gin ON workflows USING GIN (edges);
CREATE INDEX IF NOT EXISTS idx_workflows_variables_gin ON workflows USING GIN (variables);
CREATE INDEX IF NOT EXISTS idx_workflows_tags_gin ON workflows USING GIN (tags);

-- Create full-text search index on name and description
CREATE INDEX IF NOT EXISTS idx_workflows_search ON workflows USING GIN(to_tsvector('english', name || ' ' || COALESCE(description, '')));

-- Create trigger to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_workflows_updated_at
    BEFORE UPDATE ON workflows
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add table comment
COMMENT ON TABLE workflows IS 'Stores workflow definitions';
COMMENT ON COLUMN workflows.id IS 'Unique identifier for the workflow';
COMMENT ON COLUMN workflows.name IS 'Human-readable name of the workflow';
COMMENT ON COLUMN workflows.version IS 'Current version number of the workflow';
COMMENT ON COLUMN workflows.nodes IS 'JSON array of node definitions for the workflow graph';
COMMENT ON COLUMN workflows.edges IS 'JSON array of edge definitions connecting nodes';
COMMENT ON COLUMN workflows.variables IS 'JSON object defining workflow-level variables';
COMMENT ON COLUMN workflows.settings IS 'JSON object containing workflow settings';
COMMENT ON COLUMN workflows.owner_id IS 'ID of the user who owns this workflow';
COMMENT ON COLUMN workflows.status IS 'Workflow status: draft, active, archived, deprecated';
COMMENT ON COLUMN workflows.tags IS 'JSON array of tags for categorization';
COMMENT ON COLUMN workflows.category IS 'Primary category of the workflow';
COMMENT ON COLUMN workflows.is_public IS 'Whether the workflow is publicly visible';
