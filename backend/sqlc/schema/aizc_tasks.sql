-- AIZC Task Queue Schema
-- Reference implementation for sqlc + PostgreSQL
-- Aligned with backend/internal/aizc/model/task.go GORM model

CREATE TYPE task_status AS ENUM ('pending', 'claimed', 'running', 'completed', 'failed', 'cancelled');

CREATE TABLE IF NOT EXISTS aizc_tasks (
    id              BIGSERIAL PRIMARY KEY,
    task_id         VARCHAR(64) NOT NULL UNIQUE,
    user_id         VARCHAR(64) NOT NULL,
    workspace_id    VARCHAR(64),
    session_id      VARCHAR(64),
    prior_session_id VARCHAR(64),
    type            VARCHAR(32) NOT NULL,
    payload         TEXT,
    status          task_status NOT NULL DEFAULT 'pending',
    daemon_id       VARCHAR(64),
    result          TEXT,
    error_msg       TEXT,
    duration_ms     BIGINT DEFAULT 0,
    claimed_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX idx_aizc_tasks_user_id ON aizc_tasks(user_id);
CREATE INDEX idx_aizc_tasks_status ON aizc_tasks(status);
CREATE INDEX idx_aizc_tasks_session_id ON aizc_tasks(session_id);
CREATE INDEX idx_aizc_tasks_prior_session_id ON aizc_tasks(prior_session_id);
CREATE INDEX idx_aizc_tasks_daemon_id ON aizc_tasks(daemon_id);
CREATE INDEX idx_aizc_tasks_created_at ON aizc_tasks(created_at);
CREATE INDEX idx_aizc_tasks_claim_resume ON aizc_tasks(status, created_at) WHERE status = 'pending';

CREATE TABLE IF NOT EXISTS aizc_task_messages (
    id              BIGSERIAL PRIMARY KEY,
    task_id         VARCHAR(64) NOT NULL,
    type            VARCHAR(32) NOT NULL,
    content         TEXT,
    metadata        TEXT,
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_aizc_task_messages_task_id ON aizc_task_messages(task_id);
CREATE INDEX idx_aizc_task_messages_created_at ON aizc_task_messages(created_at);

CREATE TABLE IF NOT EXISTS aizc_session_checkpoints (
    id              BIGSERIAL PRIMARY KEY,
    session_id      VARCHAR(64) NOT NULL,
    payload         TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_aizc_session_checkpoints_session_id ON aizc_session_checkpoints(session_id);
CREATE INDEX idx_aizc_session_checkpoints_created_at ON aizc_session_checkpoints(created_at);
