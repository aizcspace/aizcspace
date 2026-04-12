-- Migration: 住宅IP代理流量计费系统
-- Date: 2026-04-13
-- Description: 将代理管理从订阅制改为流量计费制

-- 1. 代理服务商配置表
CREATE TABLE proxy_providers (
    id                  VARCHAR(64) PRIMARY KEY,
    name                VARCHAR(256) NOT NULL COMMENT '服务商名称：Bright Data',
    type                VARCHAR(32) NOT NULL COMMENT '类型：brightdata, oxylabs, ipidea',
    host                VARCHAR(256) NOT NULL COMMENT '代理主机：brd.superproxy.io',
    port                INT DEFAULT 22225 COMMENT '代理端口',
    username            VARCHAR(256) COMMENT '服务商用户名',
    password            VARCHAR(512) COMMENT '服务商密码（加密存储）',
    api_key             VARCHAR(512) COMMENT '服务商API Key',
    api_endpoint        VARCHAR(512) COMMENT '服务商API端点',
    cost_per_gb         BIGINT NOT NULL COMMENT '每GB成本（单位：分）',
    status              VARCHAR(16) DEFAULT 'active' COMMENT '状态：active, inactive',
    priority            INT DEFAULT 0 COMMENT '优先级，数字越小优先级越高',
    session_sticky      BOOLEAN DEFAULT TRUE COMMENT '是否会话保持',
    session_ttl_minutes INT DEFAULT 10 COMMENT '会话保持时间（分钟）',
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW(),
    INDEX idx_type (type),
    INDEX idx_status (status),
    INDEX idx_priority (priority)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='代理服务商配置表';

-- 2. 流量套餐表
CREATE TABLE proxy_traffic_plans (
    id                  VARCHAR(64) PRIMARY KEY,
    name                VARCHAR(256) NOT NULL COMMENT '套餐名称：基础版、专业版',
    description         TEXT COMMENT '套餐描述',
    monthly_fee         BIGINT NOT NULL COMMENT '月费（单位：分）',
    included_traffic_gb BIGINT NOT NULL COMMENT '包含流量（GB）',
    overage_price_per_gb BIGINT NOT NULL COMMENT '超出流量单价（分/GB）',
    max_concurrent_ips  INT DEFAULT 1 COMMENT '最大并发IP数',
    max_bandwidth_mbps  INT DEFAULT 100 COMMENT '最大带宽（Mbps）',
    status              VARCHAR(16) DEFAULT 'active' COMMENT '状态：active, inactive',
    is_default          BOOLEAN DEFAULT FALSE COMMENT '是否默认套餐',
    sort_order          INT DEFAULT 0 COMMENT '排序顺序',
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW(),
    INDEX idx_status (status),
    INDEX idx_is_default (is_default)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='流量套餐表';

-- 3. 矿工流量额度表
CREATE TABLE proxy_traffic_quotas (
    id                  VARCHAR(64) PRIMARY KEY,
    miner_id            VARCHAR(64) NOT NULL UNIQUE COMMENT '矿工ID',
    subscription_id     VARCHAR(64) COMMENT '订阅ID',
    plan_id             VARCHAR(64) COMMENT '套餐ID',
    total_quota_gb      BIGINT NOT NULL COMMENT '总流量额度（GB）',
    used_quota_gb       DECIMAL(10,2) DEFAULT 0 COMMENT '已用流量（GB）',
    remaining_quota_gb  DECIMAL(10,2) DEFAULT 0 COMMENT '剩余流量（GB）',
    billing_cycle       VARCHAR(16) COMMENT '计费周期：monthly, yearly',
    period_start        TIMESTAMP NOT NULL COMMENT '周期开始时间',
    period_end          TIMESTAMP NOT NULL COMMENT '周期结束时间',
    reset_at            TIMESTAMP COMMENT '下次重置时间',
    allow_overage       BOOLEAN DEFAULT TRUE COMMENT '是否允许超额',
    overage_price_per_gb BIGINT COMMENT '超额单价（分/GB）',
    max_overage_gb      BIGINT DEFAULT 100 COMMENT '最大超额流量（GB）',
    status              VARCHAR(16) DEFAULT 'active' COMMENT '状态：active, suspended, exhausted',
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW(),
    INDEX idx_miner_id (miner_id),
    INDEX idx_plan_id (plan_id),
    INDEX idx_status (status),
    INDEX idx_period_end (period_end)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='矿工流量额度表';

-- 4. 流量使用记录表
CREATE TABLE proxy_traffic_usage (
    id                  VARCHAR(64) PRIMARY KEY,
    miner_id            VARCHAR(64) NOT NULL COMMENT '矿工ID',
    subscription_id     VARCHAR(64) COMMENT '订阅ID',
    provider_id         VARCHAR(64) COMMENT '服务商ID',
    pod_id              VARCHAR(64) COMMENT 'Pod ID',
    session_id          VARCHAR(64) COMMENT '会话ID',
    request_count       BIGINT DEFAULT 0 COMMENT '请求次数',
    request_size_bytes  BIGINT DEFAULT 0 COMMENT '请求大小（字节）',
    response_size_bytes BIGINT DEFAULT 0 COMMENT '响应大小（字节）',
    total_bytes         BIGINT DEFAULT 0 COMMENT '总流量（字节）',
    total_gb            DECIMAL(10,4) DEFAULT 0 COMMENT '总流量（GB）',
    target_host         VARCHAR(256) COMMENT '目标主机',
    target_country      VARCHAR(8) COMMENT '目标国家',
    proxy_ip            VARCHAR(64) COMMENT '使用的代理IP',
    started_at          TIMESTAMP COMMENT '开始时间',
    ended_at            TIMESTAMP COMMENT '结束时间',
    duration_ms         BIGINT COMMENT '持续时间（毫秒）',
    status_code         INT COMMENT 'HTTP状态码',
    status              VARCHAR(16) DEFAULT 'completed' COMMENT '状态：completed, failed',
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW(),
    INDEX idx_miner_id (miner_id),
    INDEX idx_session_id (session_id),
    INDEX idx_created_at (created_at),
    INDEX idx_miner_created (miner_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='流量使用记录表';

-- 5. 流量月度账单表
CREATE TABLE proxy_traffic_bills (
    id                  VARCHAR(64) PRIMARY KEY,
    miner_id            VARCHAR(64) NOT NULL COMMENT '矿工ID',
    subscription_id     VARCHAR(64) COMMENT '订阅ID',
    billing_period      VARCHAR(16) NOT NULL COMMENT '计费周期：2026-04',
    included_traffic_gb BIGINT COMMENT '套餐包含流量（GB）',
    used_traffic_gb     DECIMAL(10,2) DEFAULT 0 COMMENT '已用流量（GB）',
    overage_traffic_gb  DECIMAL(10,2) DEFAULT 0 COMMENT '超出流量（GB）',
    base_fee            BIGINT COMMENT '基础月费（分）',
    overage_fee         BIGINT DEFAULT 0 COMMENT '超出流量费用（分）',
    total_fee           BIGINT DEFAULT 0 COMMENT '总费用（分）',
    status              VARCHAR(16) DEFAULT 'pending' COMMENT '状态：pending, paid, overdue, waived',
    paid_at             TIMESTAMP COMMENT '支付时间',
    payment_tx_hash     VARCHAR(256) COMMENT '支付交易哈希',
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW(),
    INDEX idx_miner_id (miner_id),
    INDEX idx_billing_period (billing_period),
    INDEX idx_status (status),
    INDEX idx_miner_period (miner_id, billing_period)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='流量月度账单表';

-- 6. 矿工代理分配表
CREATE TABLE miner_proxy_assignments (
    id              VARCHAR(64) PRIMARY KEY,
    miner_id        VARCHAR(64) NOT NULL UNIQUE COMMENT '矿工ID',
    provider_id     VARCHAR(64) COMMENT '服务商ID',
    session_id      VARCHAR(64) COMMENT '会话ID',
    proxy_ip        VARCHAR(64) COMMENT '代理IP',
    proxy_port      INT COMMENT '代理端口',
    proxy_username  VARCHAR(256) COMMENT '代理用户名',
    proxy_password  VARCHAR(256) COMMENT '代理密码',
    country         VARCHAR(8) COMMENT '国家',
    region          VARCHAR(64) COMMENT '地区',
    assigned_at     TIMESTAMP COMMENT '分配时间',
    expires_at      TIMESTAMP COMMENT '过期时间',
    last_used_at    TIMESTAMP COMMENT '最后使用时间',
    request_count   BIGINT DEFAULT 0 COMMENT '请求次数',
    status          VARCHAR(16) DEFAULT 'active' COMMENT '状态：active, expired, revoked',
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW(),
    INDEX idx_miner_id (miner_id),
    INDEX idx_provider_id (provider_id),
    INDEX idx_session_id (session_id),
    INDEX idx_status (status),
    INDEX idx_expires_at (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='矿工代理分配表';

-- 插入默认流量套餐数据
INSERT INTO proxy_traffic_plans (id, name, description, monthly_fee, included_traffic_gb, overage_price_per_gb, max_concurrent_ips, max_bandwidth_mbps, status, is_default, sort_order) VALUES
('plan-basic', '基础版', '适合个人用户和小规模使用', 1000, 10, 100, 1, 50, 'active', false, 1),
('plan-pro', '专业版', '适合中小规模商业使用', 5000, 100, 50, 3, 100, 'active', true, 2),
('plan-enterprise', '企业版', '适合大规模商业使用', 20000, 500, 40, 10, 500, 'active', false, 3),
('plan-unlimited', '无限版', '适合超大规模商业使用', 50000, 2000, 30, 50, 1000, 'active', false, 4);

-- 插入示例服务商配置（需要管理员后续配置真实信息）
INSERT INTO proxy_providers (id, name, type, host, port, cost_per_gb, status, priority, session_sticky, session_ttl_minutes) VALUES
('pvd-brightdata', 'Bright Data', 'brightdata', 'brd.superproxy.io', 22225, 500, 'active', 1, true, 10),
('pvd-oxylabs', 'Oxylabs', 'oxylabs', 'pr.oxylabs.io', 7777, 450, 'active', 2, true, 10);
