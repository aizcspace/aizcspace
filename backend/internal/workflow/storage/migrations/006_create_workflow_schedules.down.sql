-- Drop trigger
DROP TRIGGER IF EXISTS update_workflow_schedules_updated_at ON workflow_schedules;

-- Drop indexes
DROP INDEX IF EXISTS idx_workflow_schedules_input_gin;
DROP INDEX IF EXISTS idx_workflow_schedules_workflow_active;
DROP INDEX IF EXISTS idx_workflow_schedules_active_next;
DROP INDEX IF EXISTS idx_workflow_schedules_created_at;
DROP INDEX IF EXISTS idx_workflow_schedules_deleted_at;
DROP INDEX IF EXISTS idx_workflow_schedules_next_run;
DROP INDEX IF EXISTS idx_workflow_schedules_created_by;
DROP INDEX IF EXISTS idx_workflow_schedules_is_active;
DROP INDEX IF EXISTS idx_workflow_schedules_workflow;

-- Drop table
DROP TABLE IF EXISTS workflow_schedules;
