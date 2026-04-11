-- Drop indexes
DROP INDEX IF EXISTS idx_workflow_versions_unique;
DROP INDEX IF EXISTS idx_workflow_versions_nodes_gin;
DROP INDEX IF EXISTS idx_workflow_versions_edges_gin;
DROP INDEX IF EXISTS idx_workflow_versions_created_at;
DROP INDEX IF EXISTS idx_workflow_versions_created_by;
DROP INDEX IF EXISTS idx_workflow_versions_version;
DROP INDEX IF EXISTS idx_workflow_versions_workflow;

-- Drop table
DROP TABLE IF EXISTS workflow_versions;
