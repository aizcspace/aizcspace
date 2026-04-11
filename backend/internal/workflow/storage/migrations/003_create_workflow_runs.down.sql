-- Drop trigger
DROP TRIGGER IF EXISTS update_workflow_runs_updated_at ON workflow_runs;

-- Drop indexes
DROP INDEX IF EXISTS idx_workflow_runs_active;
DROP INDEX IF EXISTS idx_workflow_runs_trigger_info_gin;
DROP INDEX IF EXISTS idx_workflow_runs_output_gin;
DROP INDEX IF EXISTS idx_workflow_runs_input_gin;
DROP INDEX IF EXISTS idx_workflow_runs_creator_status;
DROP INDEX IF EXISTS idx_workflow_runs_workflow_created;
DROP INDEX IF EXISTS idx_workflow_runs_workflow_status;
DROP INDEX IF EXISTS idx_workflow_runs_trigger_type;
DROP INDEX IF EXISTS idx_workflow_runs_completed_at;
DROP INDEX IF EXISTS idx_workflow_runs_started_at;
DROP INDEX IF EXISTS idx_workflow_runs_created_at;
DROP INDEX IF EXISTS idx_workflow_runs_created_by;
DROP INDEX IF EXISTS idx_workflow_runs_status;
DROP INDEX IF EXISTS idx_workflow_runs_workflow;

-- Drop table
DROP TABLE IF EXISTS workflow_runs;
