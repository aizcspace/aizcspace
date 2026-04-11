-- Drop triggers
DROP TRIGGER IF EXISTS update_workflows_updated_at ON workflows;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop table (will cascade drop indexes)
DROP TABLE IF EXISTS workflows;
