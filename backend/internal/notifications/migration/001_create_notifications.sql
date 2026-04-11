-- Migration: Create notifications table
-- Module: notifications
-- Created: 2026-04-07

CREATE TABLE IF NOT EXISTS notifications (
    id          VARCHAR(64)  PRIMARY KEY,
    user_id     VARCHAR(64)  NOT NULL,
    type        VARCHAR(32)  NOT NULL DEFAULT 'info',
    title       VARCHAR(256) NOT NULL,
    content     TEXT         NOT NULL,
    read        BOOLEAN      NOT NULL DEFAULT FALSE,
    priority    VARCHAR(16)  NOT NULL DEFAULT 'normal',
    category    VARCHAR(64)  NOT NULL DEFAULT 'system',
    action_url  VARCHAR(512),
    data        JSONB        NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    read_at     TIMESTAMPTZ
);

-- Indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_notifications_user_id     ON notifications (user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_user_read   ON notifications (user_id, read);
CREATE INDEX IF NOT EXISTS idx_notifications_user_type   ON notifications (user_id, type);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at  ON notifications (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notifications_priority    ON notifications (user_id, priority) WHERE read = FALSE;

COMMENT ON TABLE  notifications               IS 'User notification records';
COMMENT ON COLUMN notifications.type          IS 'Notification type: info, warning, success, error, system, billing, project, security';
COMMENT ON COLUMN notifications.priority      IS 'Notification priority: low, normal, high, urgent';
COMMENT ON COLUMN notifications.category      IS 'Notification category for frontend filtering';
COMMENT ON COLUMN notifications.data          IS 'Extra metadata in JSON format';
COMMENT ON COLUMN notifications.read_at       IS 'Timestamp when the notification was read, NULL if unread';
