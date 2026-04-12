-- Migration: Add system tables for admin module
-- Date: 2026-04-12

-- System Secrets table
CREATE TABLE IF NOT EXISTS system_secrets (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
    type VARCHAR(32) NOT NULL,
    value VARCHAR(1024),
    description VARCHAR(512),
    expires_at TIMESTAMP,
    last_used_at TIMESTAMP,
    created_by VARCHAR(64),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_system_secrets_type ON system_secrets(type);
CREATE INDEX IF NOT EXISTS idx_system_secrets_expires ON system_secrets(expires_at);

-- System Alerts table
CREATE TABLE IF NOT EXISTS system_alerts (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(256) NOT NULL,
    message TEXT,
    level VARCHAR(16) DEFAULT 'info',
    status VARCHAR(16) DEFAULT 'active',
    source VARCHAR(64),
    resolved_at TIMESTAMP,
    resolved_by VARCHAR(64),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_system_alerts_level ON system_alerts(level);
CREATE INDEX IF NOT EXISTS idx_system_alerts_status ON system_alerts(status);
CREATE INDEX IF NOT EXISTS idx_system_alerts_created ON system_alerts(created_at);

-- Monitoring Logs table
CREATE TABLE IF NOT EXISTS monitoring_logs (
    id BIGSERIAL PRIMARY KEY,
    service VARCHAR(64) NOT NULL,
    level VARCHAR(16) NOT NULL,
    message TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_monitoring_logs_service ON monitoring_logs(service);
CREATE INDEX IF NOT EXISTS idx_monitoring_logs_level ON monitoring_logs(level);
CREATE INDEX IF NOT EXISTS idx_monitoring_logs_created ON monitoring_logs(created_at);

-- Usage Statistics table
CREATE TABLE IF NOT EXISTS usage_stats (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(64),
    resource_type VARCHAR(32) NOT NULL,
    amount FLOAT DEFAULT 0,
    unit VARCHAR(16),
    cost FLOAT DEFAULT 0,
    period VARCHAR(16) DEFAULT 'daily',
    date TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_usage_stats_user ON usage_stats(user_id);
CREATE INDEX IF NOT EXISTS idx_usage_stats_resource ON usage_stats(resource_type);
CREATE INDEX IF NOT EXISTS idx_usage_stats_date ON usage_stats(date);

-- Notifications table (if not exists)
CREATE TABLE IF NOT EXISTS notifications (
    id BIGSERIAL PRIMARY KEY,
    admin_id VARCHAR(64),
    title VARCHAR(256) NOT NULL,
    message TEXT,
    type VARCHAR(32) DEFAULT 'info',
    status VARCHAR(16) DEFAULT 'unread',
    created_at TIMESTAMP DEFAULT NOW(),
    read_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notifications_admin ON notifications(admin_id);
CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications(status);
CREATE INDEX IF NOT EXISTS idx_notifications_created ON notifications(created_at);

-- Backups table (if not exists)
CREATE TABLE IF NOT EXISTS backups (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
    type VARCHAR(32) NOT NULL DEFAULT 'full',
    size BIGINT DEFAULT 0,
    path VARCHAR(512),
    status VARCHAR(16) DEFAULT 'pending',
    created_by VARCHAR(64),
    created_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_backups_status ON backups(status);
CREATE INDEX IF NOT EXISTS idx_backups_created ON backups(created_at);

-- Export Records table (if not exists)
CREATE TABLE IF NOT EXISTS export_records (
    id BIGSERIAL PRIMARY KEY,
    admin_id VARCHAR(64),
    type VARCHAR(32) NOT NULL,
    format VARCHAR(16) DEFAULT 'csv',
    file_path VARCHAR(512),
    file_size BIGINT DEFAULT 0,
    status VARCHAR(16) DEFAULT 'pending',
    filters JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_export_records_admin ON export_records(admin_id);
CREATE INDEX IF NOT EXISTS idx_export_records_type ON export_records(type);
CREATE INDEX IF NOT EXISTS idx_export_records_status ON export_records(status);

-- Batch Operations table (if not exists)
CREATE TABLE IF NOT EXISTS batch_operations (
    id BIGSERIAL PRIMARY KEY,
    admin_id VARCHAR(64) NOT NULL,
    operation VARCHAR(32) NOT NULL,
    target_type VARCHAR(32) NOT NULL,
    target_ids JSONB,
    params JSONB,
    status VARCHAR(16) DEFAULT 'processing',
    success_count INT DEFAULT 0,
    fail_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_batch_operations_admin ON batch_operations(admin_id);
CREATE INDEX IF NOT EXISTS idx_batch_operations_status ON batch_operations(status);
CREATE INDEX IF NOT EXISTS idx_batch_operations_created ON batch_operations(created_at);

-- Insert some default alerts
INSERT INTO system_alerts (title, message, level, status, source) VALUES
('System initialized', 'Admin system has been initialized', 'info', 'active', 'system'),
('Database connected', 'Successfully connected to PostgreSQL', 'info', 'active', 'database')
ON CONFLICT DO NOTHING;

-- Insert some default monitoring logs
INSERT INTO monitoring_logs (service, level, message, metadata) VALUES
('admin-api', 'info', 'System startup completed', '{"version": "1.0.0"}'::jsonb),
('database', 'info', 'Database connection established', '{"host": "localhost"}'::jsonb)
ON CONFLICT DO NOTHING;
