-- Drop trigger
DROP TRIGGER IF EXISTS update_workflow_variables_updated_at ON workflow_variables;

-- Drop indexes
DROP INDEX IF EXISTS idx_workflow_variables_default_value_gin;
DROP INDEX IF EXISTS idx_workflow_variables_workflow_name;
DROP INDEX IF EXISTS idx_workflow_variables_created_at;
DROP INDEX IF EXISTS idx_workflow_variables_required;
DROP INDEX IF EXISTS idx_workflow_variables_type;
DROP INDEX IF EXISTS idx_workflow_variables_name;
DROP INDEX IF EXISTS idx_workflow_variables_workflow;

-- Drop table
DROP TABLE IF EXISTS workflow_variables;
