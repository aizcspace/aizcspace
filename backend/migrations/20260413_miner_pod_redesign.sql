-- Migration: 矿工POD管理系统重新设计
-- Date: 2026-04-13
-- Description: 将VM管理改为矿工POD管理，去除模型部署功能

-- 1. 创建新的矿工POD表（替代virtual_machines）
CREATE TABLE miner_pods (
    id                  VARCHAR(64) PRIMARY KEY,
    miner_id            VARCHAR(64) NOT NULL COMMENT '矿工ID',
    user_id             VARCHAR(64) NOT NULL COMMENT '用户ID',
    subscription_id     VARCHAR(64) COMMENT '订阅ID',
    traffic_plan_id     VARCHAR(64) COMMENT '流量套餐ID',

    -- POD基本信息
    name                VARCHAR(256) NOT NULL COMMENT 'POD名称',
    status              VARCHAR(16) DEFAULT 'pending' COMMENT '状态：pending, running, stopped, error, terminated',
    pod_name            VARCHAR(256) COMMENT 'K8S POD名称',
    namespace           VARCHAR(256) DEFAULT 'gaas-miners' COMMENT 'K8S命名空间',
    node_name           VARCHAR(256) COMMENT 'K8S节点名称',

    -- 资源配置
    cpu_request         VARCHAR(16) DEFAULT '500m' COMMENT 'CPU请求',
    cpu_limit           VARCHAR(16) DEFAULT '2000m' COMMENT 'CPU限制',
    memory_request      VARCHAR(16) DEFAULT '512Mi' COMMENT '内存请求',
    memory_limit        VARCHAR(16) DEFAULT '2Gi' COMMENT '内存限制',
    storage_gb          INT DEFAULT 10 COMMENT '存储（GB）',

    -- 网络配置
    internal_ip         VARCHAR(64) COMMENT '内部IP',
    external_ip         VARCHAR(64) COMMENT '外部IP（如有）',
    service_endpoint    VARCHAR(512) COMMENT '服务端点',

    -- 代理配置
    proxy_enabled       BOOLEAN DEFAULT TRUE COMMENT '是否启用代理',
    proxy_provider_id   VARCHAR(64) COMMENT '代理服务商ID',
    proxy_session_id    VARCHAR(64) COMMENT '代理会话ID',

    -- 自动扩缩容
    auto_scale_enabled  BOOLEAN DEFAULT FALSE COMMENT '是否启用自动扩缩容',
    min_replicas        INT DEFAULT 1 COMMENT '最小副本数',
    max_replicas        INT DEFAULT 1 COMMENT '最大副本数',
    current_replicas    INT DEFAULT 1 COMMENT '当前副本数',

    -- 计费相关
    cpu_cost_per_hour   BIGINT DEFAULT 0 COMMENT 'CPU每小时费用（分）',
    memory_cost_per_hour BIGINT DEFAULT 0 COMMENT '内存每小时费用（分）',
    total_cost_per_hour BIGINT DEFAULT 0 COMMENT '总每小时费用（分）',
    total_runtime_minutes BIGINT DEFAULT 0 COMMENT '总运行时间（分钟）',
    current_month_cost  BIGINT DEFAULT 0 COMMENT '本月费用（分）',

    -- 时间戳
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW(),
    started_at          TIMESTAMP COMMENT '启动时间',
    stopped_at          TIMESTAMP COMMENT '停止时间',
    last_billed_at      TIMESTAMP COMMENT '上次计费时间',

    INDEX idx_miner_id (miner_id),
    INDEX idx_user_id (user_id),
    INDEX idx_subscription_id (subscription_id),
    INDEX idx_traffic_plan_id (traffic_plan_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='矿工POD表';

-- 2. POD日志表
CREATE TABLE miner_pod_logs (
    id                  BIGINT AUTO_INCREMENT PRIMARY KEY,
    pod_id              VARCHAR(64) NOT NULL COMMENT 'POD ID',
    miner_id            VARCHAR(64) NOT NULL COMMENT '矿工ID',

    -- 日志内容
    log_level           VARCHAR(16) DEFAULT 'info' COMMENT '日志级别：debug, info, warn, error',
    message             TEXT COMMENT '日志消息',
    source              VARCHAR(256) COMMENT '日志来源（容器名/组件）',

    -- 元数据
    timestamp           TIMESTAMP DEFAULT NOW() COMMENT '日志时间',
    created_at          TIMESTAMP DEFAULT NOW(),

    INDEX idx_pod_id (pod_id),
    INDEX idx_miner_id (miner_id),
    INDEX idx_timestamp (timestamp),
    INDEX idx_pod_timestamp (pod_id, timestamp)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='POD日志表';

-- 3. 矿工订阅检查表（记录订阅状态）
CREATE TABLE miner_subscription_checks (
    id                  VARCHAR(64) PRIMARY KEY,
    miner_id            VARCHAR(64) NOT NULL UNIQUE COMMENT '矿工ID',
    user_id             VARCHAR(64) NOT NULL COMMENT '用户ID',

    -- 订阅状态
    has_subscription    BOOLEAN DEFAULT FALSE COMMENT '是否有订阅',
    subscription_id     VARCHAR(64) COMMENT '订阅ID',
    traffic_plan_id     VARCHAR(64) COMMENT '流量套餐ID',
    plan_name           VARCHAR(256) COMMENT '套餐名称',

    -- 额度信息
    total_traffic_gb    BIGINT DEFAULT 0 COMMENT '总流量（GB）',
    used_traffic_gb     DECIMAL(10,2) DEFAULT 0 COMMENT '已用流量（GB）',
    remaining_traffic_gb DECIMAL(10,2) DEFAULT 0 COMMENT '剩余流量（GB）',

    -- 检查时间
    last_checked_at     TIMESTAMP DEFAULT NOW() COMMENT '上次检查时间',
    expires_at          TIMESTAMP COMMENT '订阅过期时间',

    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW(),

    INDEX idx_miner_id (miner_id),
    INDEX idx_user_id (user_id),
    INDEX idx_subscription_id (subscription_id),
    INDEX idx_expires_at (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='矿工订阅检查表';

-- 4. 添加入口检查配置表
CREATE TABLE miner_entry_configs (
    id                  VARCHAR(64) PRIMARY KEY,
    feature_name        VARCHAR(64) NOT NULL UNIQUE COMMENT '功能名称',

    -- 检查配置
    require_subscription BOOLEAN DEFAULT TRUE COMMENT '是否需要订阅',
    require_active_pod   BOOLEAN DEFAULT FALSE COMMENT '是否需要活跃POD',
    require_traffic_quota BOOLEAN DEFAULT TRUE COMMENT '是否需要流量额度',

    -- 重定向配置
    no_subscription_redirect VARCHAR(512) DEFAULT '/miner/subscription-required' COMMENT '无订阅重定向地址',
    no_pod_redirect         VARCHAR(512) DEFAULT '/miner/create-pod' COMMENT '无POD重定向地址',

    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='矿工入口检查配置表';

-- 5. 插入默认入口检查配置
INSERT INTO miner_entry_configs (id, feature_name, require_subscription, require_active_pod, require_traffic_quota, no_subscription_redirect, no_pod_redirect) VALUES
('entry-miner-center', 'miner_center', TRUE, FALSE, TRUE, '/console/miner/subscription-required', '/console/miner/create-pod'),
('entry-miner-settings', 'miner_settings', TRUE, FALSE, FALSE, '/console/miner/subscription-required', NULL),
('entry-miner-traffic', 'miner_traffic', TRUE, FALSE, TRUE, '/console/miner/subscription-required', NULL),
('entry-miner-pods', 'miner_pods', TRUE, TRUE, FALSE, '/console/miner/subscription-required', '/console/miner/create-pod');

-- 6. 修改现有的subscriptions表，添加流量套餐关联
ALTER TABLE subscriptions
ADD COLUMN traffic_plan_id VARCHAR(64) AFTER plan_id,
ADD COLUMN included_traffic_gb BIGINT DEFAULT 0 AFTER billing_cycle,
ADD COLUMN used_traffic_gb DECIMAL(10,2) DEFAULT 0 AFTER included_traffic_gb,
ADD COLUMN pod_id VARCHAR(64) AFTER miner_id,
ADD INDEX idx_traffic_plan_id (traffic_plan_id),
ADD INDEX idx_pod_id (pod_id);

-- 7. 创建触发器：当POD状态变更时记录日志
DELIMITER //
CREATE TRIGGER after_miner_pod_status_change
AFTER UPDATE ON miner_pods
FOR EACH ROW
BEGIN
    IF OLD.status != NEW.status THEN
        INSERT INTO miner_pod_logs (pod_id, miner_id, log_level, message, source, timestamp)
        VALUES (NEW.id, NEW.miner_id, 'info', CONCAT('POD status changed from ', OLD.status, ' to ', NEW.status), 'system', NOW());
    END IF;
END//
DELIMITER ;

-- 8. 从旧表迁移数据（如果virtual_machines表存在）
-- 注意：这段SQL需要在确认virtual_machines表存在且有数据时执行
-- INSERT INTO miner_pods (id, miner_id, user_id, name, status, namespace, cpu_request, memory_request, storage_gb, created_at, updated_at)
-- SELECT id, miner_id, miner_id as user_id, name, status, namespace, CONCAT(cpu, 'm') as cpu_request, CONCAT(memory_gb, 'Gi') as memory_request, storage_gb, created_at, updated_at
-- FROM virtual_machines WHERE mode = 'k8s';
