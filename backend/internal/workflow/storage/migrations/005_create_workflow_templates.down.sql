-- Drop trigger
DROP TRIGGER IF EXISTS update_workflow_templates_updated_at ON workflow_templates;

-- Drop indexes
DROP INDEX IF EXISTS idx_workflow_templates_search;
DROP INDEX IF EXISTS idx_workflow_templates_tags_gin;
DROP INDEX IF EXISTS idx_workflow_templates_edges_gin;
DROP INDEX IF EXISTS idx_workflow_templates_nodes_gin;
DROP INDEX IF EXISTS idx_workflow_templates_public_category;
DROP INDEX IF EXISTS idx_workflow_templates_builtin_category;
DROP INDEX IF EXISTS idx_workflow_templates_created_at;
DROP INDEX IF EXISTS idx_workflow_templates_deleted_at;
DROP INDEX IF EXISTS idx_workflow_templates_rating;
DROP INDEX IF EXISTS idx_workflow_templates_usage;
DROP INDEX IF EXISTS idx_workflow_templates_author;
DROP INDEX IF EXISTS idx_workflow_templates_is_public;
DROP INDEX IF EXISTS idx_workflow_templates_is_builtin;
DROP INDEX IF EXISTS idx_workflow_templates_category;
DROP INDEX IF EXISTS idx_workflow_templates_name;

-- Drop table
DROP TABLE IF EXISTS workflow_templates;
