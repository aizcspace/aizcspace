-- 工作空间首页表
CREATE TABLE IF NOT EXISTS workspace_homes (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL,
    name            VARCHAR(256) NOT NULL,
    description     TEXT,
    icon            VARCHAR(128),
    color           VARCHAR(32),
    layout          VARCHAR(32) DEFAULT 'grid',
    widgets         JSONB DEFAULT '[]',
    config          JSONB DEFAULT '{}',
    is_default      BOOLEAN DEFAULT false,
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_workspace_homes_user ON workspace_homes(user_id);
CREATE INDEX idx_workspace_homes_default ON workspace_homes(user_id, is_default);

-- 最近访问项表
CREATE TABLE IF NOT EXISTS recent_items (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL,
    item_type       VARCHAR(64) NOT NULL,
    item_id         VARCHAR(64) NOT NULL,
    item_name       VARCHAR(256) NOT NULL,
    item_icon       VARCHAR(256),
    project_id      VARCHAR(64),
    accessed_at     TIMESTAMP DEFAULT NOW(),
    access_count    INT DEFAULT 1,
    UNIQUE(user_id, item_type, item_id)
);

CREATE INDEX idx_recent_items_user ON recent_items(user_id);
CREATE INDEX idx_recent_items_accessed ON recent_items(user_id, accessed_at DESC);

-- 快捷访问表
CREATE TABLE IF NOT EXISTS quick_access (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL,
    name            VARCHAR(256) NOT NULL,
    icon            VARCHAR(256),
    url             VARCHAR(512) NOT NULL,
    item_type       VARCHAR(64) NOT NULL,
    item_id         VARCHAR(64) NOT NULL,
    order_num       INT DEFAULT 0,
    config          JSONB DEFAULT '{}',
    created_at      TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_quick_access_user ON quick_access(user_id);
CREATE INDEX idx_quick_access_order ON quick_access(user_id, order_num);
