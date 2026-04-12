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

-- WAF Rules table
CREATE TABLE IF NOT EXISTS waf_rules (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
    type VARCHAR(32) NOT NULL,
    pattern VARCHAR(512),
    action VARCHAR(16) DEFAULT 'block',
    status VARCHAR(16) DEFAULT 'active',
    priority INT DEFAULT 0,
    description TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_waf_rules_type ON waf_rules(type);
CREATE INDEX IF NOT EXISTS idx_waf_rules_status ON waf_rules(status);

-- Pricing table
CREATE TABLE IF NOT EXISTS pricing (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
    service_type VARCHAR(32) NOT NULL,
    tier VARCHAR(32) DEFAULT 'basic',
    price FLOAT DEFAULT 0,
    currency VARCHAR(8) DEFAULT 'AIZC',
    unit VARCHAR(32) DEFAULT 'per_call',
    limits JSONB,
    features JSONB,
    status VARCHAR(16) DEFAULT 'active',
    version INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pricing_type ON pricing(service_type);
CREATE INDEX IF NOT EXISTS idx_pricing_tier ON pricing(tier);

-- Pricing versions table
CREATE TABLE IF NOT EXISTS pricing_versions (
    id BIGSERIAL PRIMARY KEY,
    pricing_id BIGINT REFERENCES pricing(id),
    version INT NOT NULL,
    price FLOAT,
    limits JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Transactions table
CREATE TABLE IF NOT EXISTS transactions (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(64),
    type VARCHAR(32) NOT NULL,
    amount FLOAT DEFAULT 0,
    currency VARCHAR(8) DEFAULT 'AIZC',
    status VARCHAR(16) DEFAULT 'pending',
    reference_id VARCHAR(128),
    description TEXT,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_transactions_user ON transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_transactions_type ON transactions(type);
CREATE INDEX IF NOT EXISTS idx_transactions_status ON transactions(status);

-- Wallets table
CREATE TABLE IF NOT EXISTS wallets (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64),
    type VARCHAR(16) DEFAULT 'aizc',
    balance FLOAT DEFAULT 0,
    frozen FLOAT DEFAULT 0,
    address VARCHAR(128),
    status VARCHAR(16) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wallets_user ON wallets(user_id);
CREATE INDEX IF NOT EXISTS idx_wallets_type ON wallets(type);

-- Talent candidates table
CREATE TABLE IF NOT EXISTS talent_candidates (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64),
    name VARCHAR(256),
    title VARCHAR(256),
    bio TEXT,
    skills JSONB,
    experience INT DEFAULT 0,
    hourly_rate FLOAT DEFAULT 0,
    currency VARCHAR(8) DEFAULT 'AIZC',
    status VARCHAR(16) DEFAULT 'active',
    rating FLOAT DEFAULT 0,
    projects INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_talent_candidates_user ON talent_candidates(user_id);
CREATE INDEX IF NOT EXISTS idx_talent_candidates_status ON talent_candidates(status);

-- Talent jobs table
CREATE TABLE IF NOT EXISTS talent_jobs (
    id BIGSERIAL PRIMARY KEY,
    employer_id VARCHAR(64),
    title VARCHAR(512) NOT NULL,
    description TEXT,
    requirements TEXT,
    skills JSONB,
    budget FLOAT DEFAULT 0,
    currency VARCHAR(8) DEFAULT 'AIZC',
    status VARCHAR(16) DEFAULT 'open',
    views INT DEFAULT 0,
    applications INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_talent_jobs_employer ON talent_jobs(employer_id);
CREATE INDEX IF NOT EXISTS idx_talent_jobs_status ON talent_jobs(status);

-- Talent applications table
CREATE TABLE IF NOT EXISTS talent_applications (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT REFERENCES talent_jobs(id),
    candidate_id VARCHAR(64),
    cover_letter TEXT,
    proposed_rate FLOAT DEFAULT 0,
    currency VARCHAR(8) DEFAULT 'AIZC',
    status VARCHAR(16) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_talent_applications_job ON talent_applications(job_id);
CREATE INDEX IF NOT EXISTS idx_talent_applications_candidate ON talent_applications(candidate_id);

-- AIZC datasets table
CREATE TABLE IF NOT EXISTS aizc_datasets (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
    description TEXT,
    type VARCHAR(32) DEFAULT 'training',
    format VARCHAR(32) DEFAULT 'json',
    size BIGINT DEFAULT 0,
    records BIGINT DEFAULT 0,
    source VARCHAR(256),
    status VARCHAR(16) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_aizc_datasets_type ON aizc_datasets(type);
CREATE INDEX IF NOT EXISTS idx_aizc_datasets_status ON aizc_datasets(status);

-- AIZC indexes table
CREATE TABLE IF NOT EXISTS aizc_indexes (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
    type VARCHAR(32) DEFAULT 'faiss',
    dimensions INT DEFAULT 768,
    vectors BIGINT DEFAULT 0,
    status VARCHAR(16) DEFAULT 'active',
    last_built_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_aizc_indexes_type ON aizc_indexes(type);

-- AIZC jobs table
CREATE TABLE IF NOT EXISTS aizc_jobs (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
    type VARCHAR(32) NOT NULL,
    status VARCHAR(16) DEFAULT 'pending',
    progress FLOAT DEFAULT 0,
    dataset_id VARCHAR(64),
    config JSONB,
    result JSONB,
    error TEXT,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_aizc_jobs_type ON aizc_jobs(type);
CREATE INDEX IF NOT EXISTS idx_aizc_jobs_status ON aizc_jobs(status);

-- External connectors table
CREATE TABLE IF NOT EXISTS external_connectors (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
    type VARCHAR(32) DEFAULT 'rest',
    base_url VARCHAR(512),
    auth_type VARCHAR(32) DEFAULT 'none',
    status VARCHAR(16) DEFAULT 'active',
    last_used_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_external_connectors_type ON external_connectors(type);
CREATE INDEX IF NOT EXISTS idx_external_connectors_status ON external_connectors(status);

-- Gateway configs table
CREATE TABLE IF NOT EXISTS gateway_configs (
    id BIGSERIAL PRIMARY KEY,
    key VARCHAR(128) NOT NULL UNIQUE,
    value TEXT,
    category VARCHAR(32),
    description TEXT,
    updated_by VARCHAR(64),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gateway_configs_category ON gateway_configs(category);

-- Insert default gateway configs
INSERT INTO gateway_configs (key, value, category, description) VALUES
('rate_limit', '1000', 'limits', 'Requests per minute per user'),
('timeout', '30', 'limits', 'Request timeout in seconds'),
('max_body_size', '10MB', 'limits', 'Maximum request body size'),
('cache_ttl', '300', 'cache', 'Cache TTL in seconds')
ON CONFLICT (key) DO NOTHING;
