-- Create workflow_templates table
CREATE TABLE IF NOT EXISTS workflow_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100) NOT NULL,
    nodes JSONB DEFAULT '[]'::jsonb,
    edges JSONB DEFAULT '[]'::jsonb,
    variables JSONB DEFAULT '{}'::jsonb,
    icon VARCHAR(255),
    is_builtin BOOLEAN DEFAULT FALSE,
    is_public BOOLEAN DEFAULT TRUE,
    tags JSONB DEFAULT '[]'::jsonb,
    author_id UUID,
    usage_count INT DEFAULT 0,
    rating DECIMAL(3,2) DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Create indexes for workflow_templates table
CREATE INDEX IF NOT EXISTS idx_workflow_templates_name ON workflow_templates(name);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_category ON workflow_templates(category);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_is_builtin ON workflow_templates(is_builtin);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_is_public ON workflow_templates(is_public);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_author ON workflow_templates(author_id);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_usage ON workflow_templates(usage_count DESC);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_rating ON workflow_templates(rating DESC);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_deleted_at ON workflow_templates(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_workflow_templates_created_at ON workflow_templates(created_at DESC);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_workflow_templates_builtin_category ON workflow_templates(is_builtin, category) WHERE is_builtin = TRUE;
CREATE INDEX IF NOT EXISTS idx_workflow_templates_public_category ON workflow_templates(is_public, category) WHERE is_public = TRUE;

-- Create GIN indexes for JSONB columns
CREATE INDEX IF NOT EXISTS idx_workflow_templates_nodes_gin ON workflow_templates USING GIN (nodes);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_edges_gin ON workflow_templates USING GIN (edges);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_tags_gin ON workflow_templates USING GIN (tags);

-- Create full-text search index
CREATE INDEX IF NOT EXISTS idx_workflow_templates_search ON workflow_templates USING GIN(to_tsvector('english', name || ' ' || COALESCE(description, '')));

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER update_workflow_templates_updated_at
    BEFORE UPDATE ON workflow_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add table comments
COMMENT ON TABLE workflow_templates IS 'Stores workflow templates for quick workflow creation';
COMMENT ON COLUMN workflow_templates.id IS 'Unique identifier for the template';
COMMENT ON COLUMN workflow_templates.name IS 'Human-readable name of the template';
COMMENT ON COLUMN workflow_templates.category IS 'Category of the template: ai, automation, data, integration, marketing, development, business';
COMMENT ON COLUMN workflow_templates.nodes IS 'JSON array of node definitions';
COMMENT ON COLUMN workflow_templates.edges IS 'JSON array of edge definitions';
COMMENT ON COLUMN workflow_templates.variables IS 'JSON object defining template variables';
COMMENT ON COLUMN workflow_templates.icon IS 'Icon identifier for the template';
COMMENT ON COLUMN workflow_templates.is_builtin IS 'Whether this is a built-in system template';
COMMENT ON COLUMN workflow_templates.is_public IS 'Whether the template is publicly visible';
COMMENT ON COLUMN workflow_templates.tags IS 'JSON array of tags for categorization';
COMMENT ON COLUMN workflow_templates.author_id IS 'ID of the user who created this template (NULL for built-in)';
COMMENT ON COLUMN workflow_templates.usage_count IS 'Number of times this template has been used';
COMMENT ON COLUMN workflow_templates.rating IS 'Average user rating (0-5)';
