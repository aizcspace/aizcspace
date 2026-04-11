# GAAS Platform 数据库 Schema

## 概述

本文档描述 GAAS Platform 的数据库表结构，使用 PostgreSQL 15+。

## 表结构

### 用户相关

```sql
-- 用户表
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    wallet_address VARCHAR(66) UNIQUE, -- Aptos 地址 0x + 64 hex
    username VARCHAR(50) UNIQUE,
    display_name VARCHAR(100),
    avatar_url TEXT,
    status VARCHAR(20) DEFAULT 'active', -- active, inactive, suspended
    role VARCHAR(20) DEFAULT 'user', -- user, admin, super_admin
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 用户钱包绑定
CREATE TABLE user_wallets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    wallet_type VARCHAR(20) NOT NULL, -- aptos, ethereum, etc.
    address VARCHAR(66) NOT NULL,
    is_primary BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, wallet_type, address)
);

-- 用户设置
CREATE TABLE user_settings (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    language VARCHAR(10) DEFAULT 'zh-CN',
    theme VARCHAR(20) DEFAULT 'dark',
    notifications JSONB DEFAULT '{}',
    preferences JSONB DEFAULT '{}',
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### 工作空间相关

```sql
-- 工作空间
CREATE TABLE workspaces (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    owner_id UUID REFERENCES users(id),
    status VARCHAR(20) DEFAULT 'active', -- active, archived, deleted
    settings JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 工作空间成员
CREATE TABLE workspace_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(20) DEFAULT 'member', -- owner, admin, member, guest
    permissions JSONB DEFAULT '{}',
    joined_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(workspace_id, user_id)
);

-- CLI 提供商配置
CREATE TABLE cli_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID REFERENCES workspaces(id) ON DELETE CASCADE,
    provider_type VARCHAR(20) NOT NULL, -- claude, openai, gemini, etc.
    name VARCHAR(100),
    config JSONB NOT NULL, -- 配置信息
    priority INTEGER DEFAULT 1,
    weight INTEGER DEFAULT 100,
    is_enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### 代币相关

```sql
-- 代币余额
CREATE TABLE token_balances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    token_type VARCHAR(10) NOT NULL, -- AIZC, AIT
    balance NUMERIC(78, 0) DEFAULT 0, -- uint256
    locked_balance NUMERIC(78, 0) DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, token_type)
);

-- 代币锁定记录
CREATE TABLE token_locks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    token_type VARCHAR(10) NOT NULL,
    amount NUMERIC(78, 0) NOT NULL,
    lock_time TIMESTAMP WITH TIME ZONE NOT NULL,
    unlock_time TIMESTAMP WITH TIME ZONE NOT NULL,
    is_released BOOLEAN DEFAULT false,
    released_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 代币交易记录
CREATE TABLE token_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tx_hash VARCHAR(128) UNIQUE, -- 链上交易哈希
    from_user_id UUID REFERENCES users(id),
    to_user_id UUID REFERENCES users(id),
    token_type VARCHAR(10) NOT NULL,
    amount NUMERIC(78, 0) NOT NULL,
    tx_type VARCHAR(20) NOT NULL, -- transfer, lock, unlock, mint, burn
    status VARCHAR(20) DEFAULT 'pending', -- pending, confirmed, failed
    block_number BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    confirmed_at TIMESTAMP WITH TIME ZONE
);

-- 创建索引
CREATE INDEX idx_token_transactions_from ON token_transactions(from_user_id);
CREATE INDEX idx_token_transactions_to ON token_transactions(to_user_id);
CREATE INDEX idx_token_transactions_tx_hash ON token_transactions(tx_hash);
```

### 计费相关

```sql
-- 账单
CREATE TABLE invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    invoice_number VARCHAR(50) UNIQUE NOT NULL,
    total_amount NUMERIC(78, 0) NOT NULL,
    currency VARCHAR(10) DEFAULT 'AIT',
    status VARCHAR(20) DEFAULT 'pending', -- pending, paid, overdue, cancelled
    due_date TIMESTAMP WITH TIME ZONE,
    paid_at TIMESTAMP WITH TIME ZONE,
    tx_hash VARCHAR(128), -- 支付交易哈希
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 账单项
CREATE TABLE invoice_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id UUID REFERENCES invoices(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    quantity NUMERIC(78, 0) NOT NULL,
    unit_price NUMERIC(78, 0) NOT NULL,
    amount NUMERIC(78, 0) NOT NULL,
    resource_type VARCHAR(50), -- model, storage, compute
    resource_id UUID,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 用量记录
CREATE TABLE usage_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    workspace_id UUID REFERENCES workspaces(id),
    resource_type VARCHAR(50) NOT NULL,
    resource_id UUID,
    quantity NUMERIC(78, 0) NOT NULL,
    unit_price NUMERIC(78, 0),
    cost NUMERIC(78, 0),
    recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 订阅
CREATE TABLE subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    plan_id VARCHAR(50) NOT NULL,
    plan_name VARCHAR(100),
    price NUMERIC(78, 0) NOT NULL,
    period VARCHAR(20) NOT NULL, -- monthly, yearly
    status VARCHAR(20) DEFAULT 'active', -- active, cancelled, expired
    start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    end_date TIMESTAMP WITH TIME ZONE NOT NULL,
    cancelled_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### 市场相关

```sql
-- 市场资源
CREATE TABLE marketplace_resources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource_type VARCHAR(20) NOT NULL, -- recipe, mcp, api, skill, cli
    name VARCHAR(200) NOT NULL,
    description TEXT,
    owner_id UUID REFERENCES users(id),
    price NUMERIC(78, 0),
    monthly_price NUMERIC(78, 0),
    yearly_price NUMERIC(78, 0),
    downloads INTEGER DEFAULT 0,
    rating DECIMAL(2, 1), -- 0-5
    review_count INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active', -- active, inactive, deleted
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 资源评价
CREATE TABLE resource_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource_id UUID REFERENCES marketplace_resources(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id),
    rating INTEGER NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(resource_id, user_id)
);

-- 人才市场项目
CREATE TABLE talent_projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id UUID REFERENCES users(id),
    title VARCHAR(200) NOT NULL,
    description TEXT,
    category VARCHAR(50), -- ai, blockchain, quant, data, dev
    skills TEXT[], -- PostgreSQL array
    budget_min NUMERIC(78, 0),
    budget_max NUMERIC(78, 0),
    duration INTEGER, -- 预计工期（天）
    status VARCHAR(20) DEFAULT 'open', -- draft, open, in_progress, completed, cancelled
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 投标
CREATE TABLE talent_proposals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID REFERENCES talent_projects(id) ON DELETE CASCADE,
    talent_id UUID REFERENCES users(id),
    cover_letter TEXT,
    proposed_budget NUMERIC(78, 0) NOT NULL,
    proposed_duration INTEGER, -- 天
    status VARCHAR(20) DEFAULT 'pending', -- pending, accepted, rejected, withdrawn
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 链上合同
CREATE TABLE talent_contracts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID REFERENCES talent_projects(id),
    client_id UUID REFERENCES users(id),
    talent_id UUID REFERENCES users(id),
    contract_address VARCHAR(66), -- 链上合约地址
    total_amount NUMERIC(78, 0) NOT NULL,
    escrow_address VARCHAR(66),
    status VARCHAR(20) DEFAULT 'active', -- active, completed, disputed, cancelled
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE
);
```

### 工作流相关

```sql
-- 工作流
CREATE TABLE workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID REFERENCES workspaces(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    definition JSONB NOT NULL, -- 工作流定义
    status VARCHAR(20) DEFAULT 'active', -- active, inactive, deleted
    trigger_type VARCHAR(20), -- manual, webhook, schedule
    trigger_config JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 工作流执行
CREATE TABLE workflow_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID REFERENCES workflows(id),
    status VARCHAR(20) DEFAULT 'pending', -- pending, running, completed, failed
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    output JSONB,
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### 矿工相关

```sql
-- 矿工节点
CREATE TABLE miners (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    name VARCHAR(100),
    node_type VARCHAR(20) NOT NULL, -- sub2api, edge_host, cloud_pod
    status VARCHAR(20) DEFAULT 'pending', -- pending, active, paused, error
    config JSONB NOT NULL,
    endpoint VARCHAR(255),
    last_heartbeat TIMESTAMP WITH TIME ZONE,
    total_earnings NUMERIC(78, 0) DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 矿工收益记录
CREATE TABLE miner_earnings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    miner_id UUID REFERENCES miners(id) ON DELETE CASCADE,
    amount NUMERIC(78, 0) NOT NULL,
    earning_type VARCHAR(20), -- mining, reward, bonus
    description TEXT,
    tx_hash VARCHAR(128),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

## 索引设计

```sql
-- 用户索引
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_wallet ON users(wallet_address);
CREATE INDEX idx_users_status ON users(status);

-- 工作空间索引
CREATE INDEX idx_workspaces_owner ON workspaces(owner_id);
CREATE INDEX idx_workspaces_status ON workspaces(status);
CREATE INDEX idx_workspace_members_workspace ON workspace_members(workspace_id);
CREATE INDEX idx_workspace_members_user ON workspace_members(user_id);

-- 代币索引
CREATE INDEX idx_token_locks_user ON token_locks(user_id);
CREATE INDEX idx_token_locks_unlock ON token_locks(unlock_time) WHERE NOT is_released;

-- 市场索引
CREATE INDEX idx_marketplace_resources_type ON marketplace_resources(resource_type);
CREATE INDEX idx_marketplace_resources_owner ON marketplace_resources(owner_id);
CREATE INDEX idx_marketplace_resources_status ON marketplace_resources(status);
CREATE INDEX idx_talent_projects_client ON talent_projects(client_id);
CREATE INDEX idx_talent_projects_status ON talent_projects(status);
CREATE INDEX idx_talent_proposals_project ON talent_proposals(project_id);
CREATE INDEX idx_talent_proposals_talent ON talent_proposals(talent_id);

-- 工作流索引
CREATE INDEX idx_workflows_workspace ON workflows(workspace_id);
CREATE INDEX idx_workflow_executions_workflow ON workflow_executions(workflow_id);
CREATE INDEX idx_workflow_executions_status ON workflow_executions(status);

-- 矿工索引
CREATE INDEX idx_miners_user ON miners(user_id);
CREATE INDEX idx_miners_status ON miners(status);
```

## 分区策略

```sql
-- 用量记录按月分区
CREATE TABLE usage_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    -- ...
    recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
) PARTITION BY RANGE (recorded_at);

-- 创建分区
CREATE TABLE usage_records_2024_01 PARTITION OF usage_records
    FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');

CREATE TABLE usage_records_2024_02 PARTITION OF usage_records
    FOR VALUES FROM ('2024-02-01') TO ('2024-03-01');

-- 自动创建分区的函数
CREATE OR REPLACE FUNCTION create_usage_partition()
RETURNS void AS $$
DECLARE
    start_date DATE;
    end_date DATE;
    partition_name TEXT;
BEGIN
    start_date := DATE_TRUNC('month', NOW());
    end_date := start_date + INTERVAL '1 month';
    partition_name := 'usage_records_' || TO_CHAR(start_date, 'YYYY_MM');

    EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF usage_records FOR VALUES FROM (%L) TO (%L)',
                   partition_name, start_date, end_date);
END;
$$ LANGUAGE plpgsql;
```

## 迁移策略

使用 [golang-migrate](https://github.com/golang-migrate/migrate) 管理数据库迁移：

```
migrations/
├── 001_init_users.sql
├── 002_init_workspaces.sql
├── 003_init_tokens.sql
├── 004_init_marketplace.sql
└── ...
```

## ER 图

```
users ||--o{ workspaces : owns
users ||--o{ workspace_members : member
users ||--o{ token_balances : has
users ||--o{ invoices : has
users ||--o{ miners : operates
users ||--o{ marketplace_resources : owns

workspaces ||--o{ cli_providers : has
workspaces ||--o{ workflows : contains
workspaces ||--o{ usage_records : generates

marketplace_resources ||--o{ resource_reviews : has
talent_projects ||--o{ talent_proposals : has
talent_projects ||--|| talent_contracts : has
```
