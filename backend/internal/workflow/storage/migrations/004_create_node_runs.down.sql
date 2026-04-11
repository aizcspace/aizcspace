-- Drop trigger
DROP TRIGGER IF EXISTS update_node_runs_updated_at ON node_runs;

-- Drop indexes
DROP INDEX IF EXISTS idx_node_runs_retryable;
DROP INDEX IF EXISTS idx_node_runs_dependencies_gin;
DROP INDEX IF EXISTS idx_node_runs_output_gin;
DROP INDEX IF EXISTS idx_node_runs_input_gin;
DROP INDEX IF EXISTS idx_node_runs_run_order;
DROP INDEX IF EXISTS idx_node_runs_run_status;
DROP INDEX IF EXISTS idx_node_runs_run_node;
DROP INDEX IF EXISTS idx_node_runs_created_at;
DROP INDEX IF EXISTS idx_node_runs_execution_order;
DROP INDEX IF EXISTS idx_node_runs_status;
DROP INDEX IF EXISTS idx_node_runs_node_type;
DROP INDEX IF EXISTS idx_node_runs_node_id;
DROP INDEX IF EXISTS idx_node_runs_run;

-- Drop table
DROP TABLE IF EXISTS node_runs;
