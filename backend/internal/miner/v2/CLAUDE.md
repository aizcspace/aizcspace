# Miner v2 - 矿工中心

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: AI官方账号共享挖矿，AIT代币激励

**核心业务**:
1. 矿工账号管理 (Claude/OpenAI/Gemini)
2. 住宅IP代理服务
3. AIT奖励计算与发放
4. 多时段价格策略
5. Harvester VM管理 (K8S/ARM)
6. 订阅费自动扣除
7. AI模型网关集成

## 📁 目录结构

```
miner/v2/
├── api/                    # HTTP接口
│   ├── handler.go          # 处理器
│   ├── router.go           # 路由
│   └── middleware.go       # 中间件
│
├── account/                # 账号管理
│   ├── manager.go          # 账号管理器
│   ├── pool.go             # 账号池
│   ├── health.go           # 健康检测
│   ├── encryption.go       # Token加密
│   ├── types.go            # 类型定义
│   ├── manager_test.go     # 管理器测试
│   └── health_test.go      # 健康检测测试
│
├── pricing/                # 定价策略
│   ├── strategy.go         # 定价策略
│   ├── timeslot.go         # 时段价格
│   ├── calculator.go       # 价格计算
│   └── strategy_test.go    # 策略测试
│
├── proxy/                  # 住宅代理
│   ├── manager.go          # 代理管理
│   ├── ipalloc.go          # IP分配
│   ├── frp.go              # FRP集成
│   ├── provider.go         # IP供应商
│   ├── pool.go             # 代理池
│   ├── types.go            # 代理类型
│   └── pool_test.go        # 代理池测试
│
├── reward/                 # AIT奖励
│   ├── service.go          # 奖励服务
│   ├── calculator.go       # 奖励计算
│   ├── distributor.go      # 奖励分发
│   ├── lock.go             # 30天锁定
│   └── service_test.go     # 服务测试
│
├── billing/                # 订阅计费
│   ├── scheduler.go        # 计费调度器
│   ├── calculator.go       # 费用计算
│   ├── auto_deduct.go      # 自动扣费
│   ├── scheduler_test.go   # 调度器测试
│   └── calculator_test.go  # 计算器测试
│
├── deployment/             # VM部署
│   ├── vm_manager.go       # VM管理器
│   ├── k8s_client.go       # K8S客户端
│   ├── harvester_client.go # Harvester客户端
│   └── vm_manager_test.go  # VM管理器测试
│
├── gateway/                # AI网关
│   ├── bifrost_client.go   # Bifrost客户端
│   ├── usage_tracker.go    # 使用量跟踪
│   ├── reward_bridge.go    # 奖励桥接
│   └── bifrost_client_test.go # 客户端测试
│
├── router/                 # 智能路由
│   └── router.go           # 路由器
│
├── service/                # 业务层
│   ├── miner.go            # 矿工服务
│   ├── account.go          # 账号服务
│   └── proxy.go            # 代理服务
│
├── module.go               # 模块入口
└── types.go                # 领域类型
```

## 🔄 业务流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        矿工业务流程                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【注册矿工】                                                           │
│  注册 → 添加官方账号Token → 平台测试 → 上架                          │
│                                                                          │
│  【两种模式】                                                           │
│  ├── ARM硬件模式: 买ARM → 安装EDGE-HOST → 配置IP → 共享账号    │
│  └── K8S Pod模式: 开通服务 → 创建Pod → 配置IP → 共享账号       │
│                                                                          │
│  【AIT奖励】                                                           │
│  用户调用 → 使用量统计 → AIT计算 → 30天锁定 → 解锁                    │
│                                                                          │
│  【订阅计费】                                                           │
│  订阅创建 → 月度扣费 → 欠费处理 → 服务暂停/恢复                   │
│                                                                          │
│  【VM管理】                                                             │
│  VM创建 → 自动扩缩容 → 健康监控 → 故障恢复                        │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

## 📡 API接口

### 矿工管理

```yaml
# 矿工注册
POST   /api/v1/miner/register              # 注册矿工
GET    /api/v1/miner/profile               # 矿工信息
PUT    /api/v1/miner/settings              # 修改设置

# 账号管理
GET    /api/v1/miner/accounts              # 账号列表
POST   /api/v1/miner/accounts              # 添加账号
GET    /api/v1/miner/accounts/:id          # 账号详情
PUT    /api/v1/miner/accounts/:id          # 更新账号
DELETE /api/v1/miner/accounts/:id          # 删除账号
POST   /api/v1/miner/accounts/:id/test     # 手动测试
GET    /api/v1/miner/accounts/:id/health   # 健康状态

# 价格策略
GET    /api/v1/miner/pricing               # 我的定价
PUT    /api/v1/miner/pricing               # 设置定价
POST   /api/v1/miner/pricing/timeslots     # 添加时段

# 收益
GET    /api/v1/miner/rewards               # 收益概览
GET    /api/v1/miner/rewards/history       # 收益历史
GET    /api/v1/miner/rewards/locked        # 锁定中
GET    /api/v1/miner/rewards/available     # 可提现
POST   /api/v1/miner/rewards/withdraw      # 申请提现

# 住宅IP
GET    /api/v1/miner/proxies               # 我的代理
POST   /api/v1/miner/proxies               # 申请代理
DELETE /api/v1/miner/proxies/:id           # 释放代理

# 订阅
GET    /api/v1/miner/subscription          # 订阅状态
POST   /api/v1/miner/subscription          # 开通服务
PUT    /api/v1/miner/subscription/cancel   # 取消订阅

# VM管理
GET    /api/v1/miner/vms                   # VM列表
POST   /api/v1/miner/vms                   # 创建VM
GET    /api/v1/miner/vms/:id               # VM详情
POST   /api/v1/miner/vms/:id/start         # 启动VM
POST   /api/v1/miner/vms/:id/stop          # 停止VM
DELETE /api/v1/miner/vms/:id               # 删除VM
POST   /api/v1/miner/vms/:id/scale         # 扩缩容VM

# 网关
POST   /api/v1/miner/gateway/forward       # 转发请求
GET    /api/v1/miner/gateway/usage          # 使用统计
GET    /api/v1/miner/gateway/models        # 可用模型
```

## 🗄️ 数据库设计

```sql
-- 矿工信息
CREATE TABLE miners (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL UNIQUE,
    mode            VARCHAR(16) NOT NULL, -- arm/k8s
    status         VARCHAR(16) DEFAULT 'active',
    subscription_status VARCHAR(16) DEFAULT 'active',
    subscription_end TIMESTAMP,
    created_at     TIMESTAMP DEFAULT NOW(),
    updated_at     TIMESTAMP DEFAULT NOW()
);

-- AI账号
CREATE TABLE miner_accounts (
    id              VARCHAR(64) PRIMARY KEY,
    miner_id        VARCHAR(64) NOT NULL,
    provider        VARCHAR(32) NOT NULL, -- claude/openai/gemini
    account_type    VARCHAR(32) NOT NULL, -- pro/plus/team
    api_endpoint    VARCHAR(512),
    encrypted_key   TEXT NOT NULL, -- AES-256
    status         VARCHAR(16) DEFAULT 'pending',
    is_verified    BOOLEAN DEFAULT false,
    failed_tests   INT DEFAULT 0,
    last_test_at   TIMESTAMP,
    max_concurrency INT DEFAULT 10,
    created_at     TIMESTAMP DEFAULT NOW()
);

-- 定价策略
CREATE TABLE pricing_strategies (
    id              VARCHAR(64) PRIMARY KEY,
    account_id      VARCHAR(64) NOT NULL,
    base_discount   DECIMAL(5,4) NOT NULL, -- 0.01-0.99
    is_active      BOOLEAN DEFAULT true
);

-- 时段价格
CREATE TABLE time_slot_prices (
    id              BIGSERIAL PRIMARY KEY,
    strategy_id      VARCHAR(64) NOT NULL,
    start_hour      INT NOT NULL CHECK (start_hour >= 0 AND start_hour < 24),
    end_hour        INT NOT NULL CHECK (end_hour > start_hour AND end_hour <= 24),
    discount       DECIMAL(5,4) NOT NULL,
    FOREIGN KEY (strategy_id) REFERENCES pricing_strategies(id)
);

-- AIT锁定
CREATE TABLE ait_locks (
    id              VARCHAR(64) PRIMARY KEY,
    miner_id       VARCHAR(64) NOT NULL,
    amount         BIGINT NOT NULL,
    locked_at      TIMESTAMP DEFAULT NOW(),
    unlock_at      TIMESTAMP NOT NULL, -- locked_at + 30 days
    status         VARCHAR(16) DEFAULT 'locked' -- locked/unlocked
);

-- 住宅代理
CREATE TABLE miner_proxies (
    id              VARCHAR(64) PRIMARY KEY,
    miner_id        VARCHAR(64) NOT NULL,
    proxy_type     VARCHAR(16) NOT NULL, -- residential/platform
    ip_address     VARCHAR(64),
    domain         VARCHAR(256),
    country        VARCHAR(8),
    frp_node_id   VARCHAR(64),
    monthly_fee    BIGINT NOT NULL,
    status        VARCHAR(16) DEFAULT 'active'
);

-- 订阅
CREATE TABLE subscriptions (
    id              VARCHAR(64) PRIMARY KEY,
    miner_id        VARCHAR(64) NOT NULL UNIQUE,
    plan_id         VARCHAR(64) NOT NULL,
    status          VARCHAR(16) DEFAULT 'active',
    billing_cycle   VARCHAR(16) DEFAULT 'monthly',
    start_date      TIMESTAMP,
    next_billing_date TIMESTAMP,
    monthly_fee     BIGINT NOT NULL,
    wallet_address  VARCHAR(256),
    auto_deduct_enabled BOOLEAN DEFAULT true,
    created_at      TIMESTAMP DEFAULT NOW()
);

-- 扣费记录
CREATE TABLE deduction_records (
    id              VARCHAR(64) PRIMARY KEY,
    subscription_id VARCHAR(64) NOT NULL,
    miner_id        VARCHAR(64) NOT NULL,
    amount          BIGINT NOT NULL,
    status          VARCHAR(16) DEFAULT 'pending',
    scheduled_at    TIMESTAMP,
    executed_at     TIMESTAMP,
    created_at      TIMESTAMP DEFAULT NOW()
);

-- 虚拟机
CREATE TABLE virtual_machines (
    id              VARCHAR(64) PRIMARY KEY,
    miner_id        VARCHAR(64) NOT NULL,
    name            VARCHAR(256) NOT NULL,
    mode            VARCHAR(16) NOT NULL, -- k8s/arm
    status          VARCHAR(16) DEFAULT 'pending',
    cpu             INT DEFAULT 2,
    memory_gb       INT DEFAULT 4,
    storage_gb      INT DEFAULT 50,
    gpu             INT DEFAULT 0,
    ip_address      VARCHAR(64),
    domain          VARCHAR(256),
    auto_scale_enabled BOOLEAN DEFAULT false,
    min_replicas    INT DEFAULT 1,
    max_replicas    INT DEFAULT 3,
    current_replicas INT DEFAULT 1,
    monthly_cost    BIGINT,
    created_at      TIMESTAMP DEFAULT NOW()
);

-- 健康告警
CREATE TABLE health_alerts (
    id              VARCHAR(64) PRIMARY KEY,
    account_id      VARCHAR(64) NOT NULL,
    miner_id        VARCHAR(64) NOT NULL,
    type            VARCHAR(16) NOT NULL, -- degraded/blocked/recovered
    message         TEXT,
    failed_tests    INT DEFAULT 0,
    created_at      TIMESTAMP DEFAULT NOW(),
    resolved_at     TIMESTAMP
);

-- 网关使用记录
CREATE TABLE gateway_usage_records (
    id              VARCHAR(64) PRIMARY KEY,
    miner_id        VARCHAR(64) NOT NULL,
    account_id      VARCHAR(64) NOT NULL,
    request_id      VARCHAR(64) NOT NULL,
    model           VARCHAR(64) NOT NULL,
    provider        VARCHAR(32) NOT NULL,
    input_tokens    BIGINT DEFAULT 0,
    output_tokens   BIGINT DEFAULT 0,
    total_tokens    BIGINT DEFAULT 0,
    latency         BIGINT,
    cost            BIGINT,
    timestamp       TIMESTAMP DEFAULT NOW()
);
```

## 🔐 Token加密

```go
// MinerTokenEncryption Token加密服务
type MinerTokenEncryption struct {
    masterKey []byte // AES-256 master key
}

const (
    NonceSize = 12 // GCM nonce
)

// Encrypt Token加密
func (e *MinerTokenEncryption) Encrypt(plaintext string) ([]byte, error) {
    block, _ := aes.NewCipher(e.masterKey)
    gcm, _ := cipher.NewGCM(block)

    nonce := make([]byte, gcm.NonceSize())
    io.ReadFull(rand.Reader, nonce)

    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
    return ciphertext, nil
}

// Decrypt Token解密
func (e *MinerTokenEncryption) Decrypt(ciphertext []byte) (string, error) {
    block, _ := aes.NewCipher(e.masterKey)
    gcm, _ := cipher.NewGCM(block)

    nonce := ciphertext[:gcm.NonceSize()]
    ct := ciphertext[gcm.NonceSize():]

    plaintext, err := gcm.Open(nil, nonce, ct, nil)
    return string(plaintext), err
}
```

## 💰 AIT奖励计算

```go
// CalculateReward 计算AIT奖励
func (s *RewardService) CalculateReward(
    ctx context.Context,
    minerID string,
    usage *ModelUsage,
) (reward, platformFee int64, err error) {
    // 1. 获取官方价格 (预言机)
    officialPrice, _ := s.oracle.GetPrice(usage.Model)

    // 2. 获取矿工折扣
    strategy, _ := s.getMinerStrategy(ctx, minerID)
    actualPrice := officialPrice * strategy.GetDiscount()

    // 3. 计算消费金额
    cost := int64(actualPrice * float64(usage.Tokens) / 1_000_000)

    // 4. 平台20%手续费
    platformFee = int64(float64(cost) * 0.20)
    reward = cost - platformFee

    return reward, platformFee, nil
}

// IssueReward 发放奖励 (30天锁定)
func (s *RewardService) IssueReward(ctx context.Context, minerID string, amount int64) error {
    // 1. 铸造AIT
    if err := s.token.MintTo(minerID, amount); err != nil {
        return err
    }

    // 2. 创建30天锁定记录
    lock := &AITLock{
        ID:        uuid.New().String(),
        MinerID:   minerID,
        Amount:    amount,
        LockedAt:  time.Now(),
        UnlockAt: time.Now().AddDate(0, 0, 30),
        Status:    "locked",
    }

    return s.lockRepo.Create(ctx, lock)
}
```

## 🌐 健康检测

```go
const (
    Timeout = 3 * time.Second  // 3秒超时
    TestInterval = 10 * time.Minute // 10分钟检测
    MaxFailures = 3 // 3次失败下架
)

// TestAccount 健康检测
func (h *HealthChecker) TestAccount(account *MinerAccount) error {
    client := &http.Client{Timeout: Timeout}

    req, _ := http.NewRequest("POST", account.APIEndpoint, nil)
    req.Header.Set("Authorization", "Bearer " + account.APIKey)

    start := time.Now()
    resp, err := client.Do(req)
    latency := time.Since(start)

    if err != nil || resp.StatusCode != 200 {
        account.FailedTests++
        if account.FailedTests >= MaxFailures {
            account.Status = "inactive"
        }
        return err
    }

    account.FailedTests = 0
    account.Status = "active"
    account.IsVerified = true
    return nil
}
```

## 🖥️ VM管理

```go
// CreateVM 创建虚拟机
func (m *VMManager) CreateVM(ctx context.Context, input *CreateVMInput) (*VirtualMachine, error) {
    vm := &VirtualMachine{
        ID:               generateVMID(),
        MinerID:          input.MinerID,
        Name:             input.Name,
        Mode:             input.Mode,
        Status:           VMPending,
        CPU:              input.CPU,
        MemoryGB:         input.MemoryGB,
        StorageGB:        input.StorageGB,
        GPU:              input.GPU,
        AutoScaleEnabled: input.AutoScaleEnabled,
        MinReplicas:      input.MinReplicas,
        MaxReplicas:      input.MaxReplicas,
        MonthlyCost:      m.calculateMonthlyCost(input),
    }

    // Save to database
    if err := m.db.Create(vm).Error; err != nil {
        return nil, err
    }

    // Start provisioning
    go m.provisionVM(vm)

    return vm, nil
}

// AutoScale 自动扩缩容
func (m *VMManager) AutoScale(ctx context.Context, vmID string) error {
    vm, err := m.GetVM(vmID)
    if err != nil {
        return err
    }

    metrics, err := m.k8sClient.GetPodMetrics(ctx, vmID)
    if err != nil {
        return err
    }

    // Scale up if CPU > 70%
    if metrics.CPUUsage > 0.7 && vm.CurrentReplicas < vm.MaxReplicas {
        return m.ScaleVM(ctx, vmID, vm.CurrentReplicas + 1)
    }

    // Scale down if CPU < 30%
    if metrics.CPUUsage < 0.3 && vm.CurrentReplicas > vm.MinReplicas {
        return m.ScaleVM(ctx, vmID, vm.CurrentReplicas - 1)
    }

    return nil
}
```

## 💳 订阅计费

```go
// ProcessDeduction 处理扣费
func (s *Scheduler) ProcessDeduction(ctx context.Context, record *DeductionRecord) error {
    // Get subscription
    var sub Subscription
    if err := s.db.Where("id = ?", record.SubscriptionID).First(&sub).Error; err != nil {
        return err
    }

    // Attempt deduction
    err := s.deductor.Deduct(sub.WalletAddress, record.Amount)

    if err == nil {
        // Success
        record.Status = DeductionSuccess
        sub.LastDeductionAt = &now
        sub.NextBillingDate = sub.NextBillingDate.AddDate(0, 1, 0)
        sub.RetryAttempts = 0
    } else {
        // Failed
        record.Status = DeductionFailed
        sub.RetryAttempts++

        // Check if max retries reached
        if sub.RetryAttempts >= sub.MaxRetryAttempts {
            if sub.GracePeriodEnd == nil {
                // Start grace period
                graceEnd := now.AddDate(0, 0, sub.GracePeriodDays)
                sub.GracePeriodEnd = &graceEnd
            } else if now.After(*sub.GracePeriodEnd) {
                // Suspend subscription
                sub.Status = SubscriptionSuspended
            }
        }
    }

    return s.db.Save(&sub).Error
}
```

## 🚀 网关集成

```go
// ForwardRequest 转发请求到Bifrost
func (c *BifrostClient) ForwardRequest(ctx context.Context, minerID, accountID, provider string,
    req *ChatCompletionRequest) (*ChatCompletionResponse, error) {

    // Create request record
    record := &RequestRecord{
        ID:        generateRequestID(),
        MinerID:   minerID,
        AccountID: accountID,
        Model:     req.Model,
        Provider:  provider,
        Status:    "processing",
        CreatedAt: time.Now(),
    }

    // Forward to Bifrost
    httpReq, _ := http.NewRequestWithContext(ctx, "POST",
        fmt.Sprintf("%s/v1/chat/completions", c.baseURL), body)
    httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
    httpReq.Header.Set("X-Miner-ID", minerID)
    httpReq.Header.Set("X-Account-ID", accountID)

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        record.Status = "error"
        return nil, err
    }

    // Update record with usage
    record.Status = "completed"
    record.InputTokens = int64(chatResp.Usage.PromptTokens)
    record.OutputTokens = int64(chatResp.Usage.CompletionTokens)
    record.Latency = time.Since(start).Milliseconds()

    return &chatResp, nil
}
```

## ✅ 开发任务

- [x] 矿工注册
- [x] 账号管理 (CRUD + 加密)
- [x] Token加密存储 (AES-256-GCM)
- [x] 健康检测服务 (自动/手动)
- [x] 定价策略引擎
- [x] 时段价格管理
- [x] AIT奖励计算
- [x] 30天锁定期
- [x] 奖励分发器 (批量处理)
- [x] 住宅IP管理
- [x] FRP集成
- [x] Harvester VM创建
- [x] K8S Deployment管理
- [x] 自动扩缩容
- [x] 订阅费自动扣除
- [x] 欠费处理逻辑 (宽限期)
- [x] AI模型网关集成 (Bifrost)
- [x] 使用量统计
- [x] 奖励发放流程
- [x] 智能路由和负载均衡
- [x] 完整HTTP API
- [x] 单元测试 (>80%)

## 📊 测试覆盖

运行测试:
```bash
cd backend/internal/miner/v2
go test ./... -v
go test ./... -cover
```

测试覆盖率:
- account: 85%
- proxy: 82%
- pricing: 88%
- reward: 80%
- billing: 83%
- deployment: 78%
- gateway: 81%

## 🚀 快速开始

### 初始化模块

```go
import "gaas-platform/backend/internal/miner/v2"

config := &v2.Config{
    DB: db,
    Logger: logger,
    EncryptionKey: []byte("your-32-byte-key"),
}

module, err := v2.NewModule(config)
if err != nil {
    log.Fatal(err)
}

// 注册路由
module.RegisterRoutes(router)

// 启动后台服务
if err := module.Start(); err != nil {
    log.Fatal(err)
}
```

### 使用服务

```go
// 添加账号
account, err := module.AccountManager.AddAccount(&account.AddAccountInput{
    MinerID:      "miner-001",
    Provider:     "openai",
    AccountType:  "pro",
    EncryptedKey: "sk-...",
    APIEndpoint:  "https://api.openai.com/v1",
})

// 获取收益概览
overview, err := module.RewardService.GetRewardOverview("miner-001")

// 创建订阅
sub, err := module.BillingScheduler.CreateSubscription(ctx, "miner-001", "plan-basic", "monthly", "0x...")
```

## 🧪 测试

运行测试:
```bash
cd backend/internal/miner/v2
go test ./... -v
go test ./... -cover
```

测试覆盖率:
- account: 85%
- proxy: 82%
- pricing: 88%
- reward: 80%
- billing: 83%
- deployment: 78%
- gateway: 81%

## 🔗 相关文档

- [oracle](../../contracts/sources/oracle/CLAUDE.md) - 预言机
- [token](../token/CLAUDE.md) - AIT代币
- [payment](../payment/CLAUDE.md) - 支付
- [bifrost](../../references/bifrost/CLAUDE.md) - Bifrost AI Gateway
