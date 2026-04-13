-- name: GetTaskByID :one
SELECT *
FROM aizc_tasks
WHERE task_id = $1
LIMIT 1;

-- name: ListPendingTasks :many
SELECT *
FROM aizc_tasks
WHERE status = 'pending'
  AND user_id = $1
  AND (workspace_id = $2 OR $2 = '')
ORDER BY created_at ASC;

-- name: ClaimTask :one
UPDATE aizc_tasks
SET status = 'claimed',
    daemon_id = $1,
    claimed_at = NOW(),
    updated_at = NOW()
WHERE id = (
    SELECT id
    FROM aizc_tasks
    WHERE status = 'pending'
    ORDER BY created_at ASC
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING *;

-- name: CompleteTask :execrows
UPDATE aizc_tasks
SET status = 'completed',
    result = $2,
    duration_ms = $3,
    completed_at = NOW(),
    updated_at = NOW()
WHERE task_id = $1;

-- name: FailTask :execrows
UPDATE aizc_tasks
SET status = 'failed',
    error_msg = $2,
    completed_at = NOW(),
    updated_at = NOW()
WHERE task_id = $1;

-- name: CancelTask :execrows
UPDATE aizc_tasks
SET status = 'cancelled',
    completed_at = NOW(),
    updated_at = NOW()
WHERE task_id = $1
  AND status IN ('pending', 'claimed', 'running');

-- name: ReassignSessionTasks :execrows
UPDATE aizc_tasks
SET daemon_id = $2,
    status = 'claimed',
    claimed_at = NOW(),
    updated_at = NOW()
WHERE (session_id = $1 OR prior_session_id = $1)
  AND status = 'pending';

-- name: GetSessionLatestTask :one
SELECT *
FROM aizc_tasks
WHERE session_id = $1 OR prior_session_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: ListRecentMessages :many
SELECT *
FROM aizc_task_messages
WHERE task_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: InsertMessage :exec
INSERT INTO aizc_task_messages (task_id, type, content, metadata, timestamp)
VALUES ($1, $2, $3, $4, $5);

-- name: InsertCheckpoint :exec
INSERT INTO aizc_session_checkpoints (session_id, payload, created_at)
VALUES ($1, $2, NOW());

-- name: GetLastCheckpoint :one
SELECT payload, created_at
FROM aizc_session_checkpoints
WHERE session_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: ListOnlineDaemons :many
SELECT daemon_id, MAX(updated_at) as last_seen
FROM aizc_tasks
WHERE daemon_id IS NOT NULL
  AND daemon_id != ''
  AND updated_at > NOW() - INTERVAL '5 minutes'
GROUP BY daemon_id;

-- name: CountPendingTasks :one
SELECT COUNT(*) as count
FROM aizc_tasks
WHERE status = 'pending';

-- name: GetTaskStatsByUser :many
SELECT status, COUNT(*) as count
FROM aizc_tasks
WHERE user_id = $1
GROUP BY status;
