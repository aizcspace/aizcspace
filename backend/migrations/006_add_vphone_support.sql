-- 虚拟手机支持

-- 项目表添加虚拟手机配置
ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS vphone_enabled BOOLEAN DEFAULT false,
    ADD COLUMN IF NOT EXISTS vphone_count INT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS vphone_strategy VARCHAR(32) DEFAULT 'platform_bind';

-- 虚拟手机表
CREATE TABLE IF NOT EXISTS virtual_phones (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id         VARCHAR(64) NOT NULL,
    status          VARCHAR(32) DEFAULT 'idle',
    phone_index     INT DEFAULT 0,
    platform        VARCHAR(64),
    ip              VARCHAR(64),
    device_model    VARCHAR(128) DEFAULT 'Android 13',
    last_used_at    TIMESTAMP,
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW(),
    UNIQUE(project_id, phone_index)
);

CREATE INDEX IF NOT EXISTS idx_virtual_phones_project ON virtual_phones(project_id);
CREATE INDEX IF NOT EXISTS idx_virtual_phones_user ON virtual_phones(user_id);
CREATE INDEX IF NOT EXISTS idx_virtual_phones_status ON virtual_phones(status);

-- 虚拟手机平台绑定表
CREATE TABLE IF NOT EXISTS vphone_platform_bindings (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    phone_id        VARCHAR(64) REFERENCES virtual_phones(id) ON DELETE SET NULL,
    phone_index     INT NOT NULL,
    platform        VARCHAR(64) NOT NULL,
    account_id      VARCHAR(256),
    account_name    VARCHAR(256),
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW(),
    UNIQUE(project_id, phone_index, platform)
);

CREATE INDEX IF NOT EXISTS idx_vphone_bindings_project ON vphone_platform_bindings(project_id);
CREATE INDEX IF NOT EXISTS idx_vphone_bindings_platform ON vphone_platform_bindings(platform);

-- 虚拟手机使用日志
CREATE TABLE IF NOT EXISTS vphone_usage_logs (
    id              BIGSERIAL PRIMARY KEY,
    phone_id        VARCHAR(64) NOT NULL REFERENCES virtual_phones(id) ON DELETE CASCADE,
    project_id      VARCHAR(64) NOT NULL,
    user_id         VARCHAR(64) NOT NULL,
    action          VARCHAR(64) NOT NULL,  -- use, release, bind, unbind
    platform        VARCHAR(64),
    duration_seconds INT,
    created_at      TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vphone_logs_phone ON vphone_usage_logs(phone_id);
CREATE INDEX IF NOT EXISTS idx_vphone_logs_project ON vphone_usage_logs(project_id);
CREATE INDEX IF NOT EXISTS idx_vphone_logs_created ON vphone_usage_logs(created_at);
