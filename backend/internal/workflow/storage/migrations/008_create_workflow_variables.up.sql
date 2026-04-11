-- Create workflow_variables table
CREATE TABLE IF NOT EXISTS workflow_variables (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL,
    default_value JSONB DEFAULT '{}'::jsonb,
    required BOOLEAN DEFAULT FALSE,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Foreign key constraint
    CONSTRAINT fk_workflow_variables_workflow
        FOREIGN KEY (workflow_id)
        REFERENCES workflows(id)
        ON DELETE CASCADE
);

-- Create indexes for workflow_variables table
CREATE INDEX IF NOT EXISTS idx_workflow_variables_workflow ON workflow_variables(workflow_id);
CREATE INDEX IF NOT EXISTS idx_workflow_variables_name ON workflow_variables(name);
CREATE INDEX IF NOT EXISTS idx_workflow_variables_type ON workflow_variables(type);
CREATE INDEX IF NOT EXISTS idx_workflow_variables_required ON workflow_variables(required);
CREATE INDEX IF NOT EXISTS idx_workflow_variables_created_at ON workflow_variables(created_at);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_workflow_variables_workflow_name ON workflow_variables(workflow_id, name);

-- Create GIN indexes for JSONB columns
CREATE INDEX IF NOT EXISTS idx_workflow_variables_default_value_gin ON workflow_variables USING GIN (default_value);

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER update_workflow_variables_updated_at
    BEFORE UPDATE ON workflow_variables
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add table comments
COMMENT ON TABLE workflow_variables IS 'Stores variable definitions for workflows';
COMMENT ON COLUMN workflow_variables.id IS 'Unique identifier for the variable';
COMMENT ON COLUMN workflow_variables.workflow_id IS 'Reference to the parent workflow';
COMMENT ON COLUMN workflow_variables.name IS 'Variable name';
COMMENT ON COLUMN workflow_variables.type IS 'Variable type: string, number, boolean, object, array';
COMMENT ON COLUMN workflow_variables.default_value IS 'Default value for the variable';
COMMENT ON COLUMN workflow_variables.required IS 'Whether the variable is required';
COMMENT ON COLUMN workflow_variables.description IS 'Description of the variable';
