# Federated - 联邦学习模块

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: 用户对话数据贡献度追踪，AIZC广告奖励，联邦学习核心功能

**核心业务**:
1. 贡献度记录与评估
2. 梯度上传与聚合
3. 全局模型管理
4. 差分隐私保护
5. 模型分发与同步
6. 奖励发放

## 📁 目录结构

```
federated/
├── api/                    # HTTP接口
│   ├── handler.go          # 请求处理
│   └── router.go           # 路由定义
│
├── service/                # 业务层
│   ├── contribution.go     # 贡献度服务
│   ├── calculator.go       # 奖励计算器
│   ├── distributor.go      # 模型分发服务
│   ├── aggregator.go       # 模型聚合服务
│   └── reward.go           # 奖励服务
│
├── tracker/                # 追踪与隐私
│   ├── tracker.go          # 贡献追踪器
│   ├── gradient.go         # 梯度协议
│   ├── privacy.go          # 差分隐私
│   └── time.go             # 时间工具
│
├── store/                  # 存储层
│   ├── contribution_repo.go # 贡献存储
│   └── reward_repo.go      # 奖励存储
│
└── types.go                # 类型定义
```

## 🔄 业务流程

### 联邦学习流程

```
┌─────────────────────────────────────────────────────────────────┐
│                        联邦学习流程                              │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  1. 模型分发                                                     │
│     Server ──────Global Model──────> Clients                     │
│                                                                  │
│  2. 本地训练                                                     │
│     Clients ──────Local Training──────> Gradients                │
│                                                                  │
│  3. 梯度上传                                                     │
│     Clients ──────Encrypted Gradients──────> Server              │
│                                                                  │
│  4. 安全聚合                                                     │
│     Server ──────FedAvg/SCAFFOLD──────> New Model                │
│                                                                  │
│  5. 贡献评估                                                     │
│     Server ──────Shapley Value──────> Rewards                    │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### 贡献度奖励流程

```
用户对话 → 贡献度记录 → 贡献评估 → AIZC发放
                ↓
         差分隐私保护
```

## 📡 API接口

### 贡献接口
```yaml
POST   /api/v1/federated/contributions           # 上报贡献
GET    /api/v1/federated/contributions           # 我的贡献
GET    /api/v1/federated/ranking                 # 贡献排行
```

### 奖励接口
```yaml
GET    /api/v1/federated/rewards                 # 我的奖励
POST   /api/v1/federated/rewards/claim           # 领取奖励
```

### 联邦学习接口
```yaml
POST   /api/v1/federated/gradients/upload        # 上传梯度
GET    /api/v1/federated/models/latest           # 获取最新模型
POST   /api/v1/federated/models/sync             # 同步模型
GET    /api/v1/federated/training/status         # 训练状态
```

## 🗄️ 数据库

### 贡献表
```sql
CREATE TABLE federated_contributions (
    id              BIGSERIAL PRIMARY KEY,
    user_id        VARCHAR(64) NOT NULL,
    user_ai_id     VARCHAR(128) NOT NULL, -- 用于广告定向
    type           VARCHAR(32) NOT NULL, -- conversation/ad_click/purchase
    amount         DECIMAL(10, 4) NOT NULL,
    quality_score  DECIMAL(5, 2) NOT NULL, -- 0-100
    created_at     TIMESTAMP DEFAULT NOW(),
    INDEX idx_user_id (user_id)
);
```

### 奖励表
```sql
CREATE TABLE federated_rewards (
    id              BIGSERIAL PRIMARY KEY,
    user_id        VARCHAR(64) NOT NULL,
    amount         BIGINT NOT NULL, -- AIZC数量
    source         VARCHAR(64) NOT NULL, -- ad_click/contribution
    status        VARCHAR(16) DEFAULT 'pending', -- pending/claimed
    created_at     TIMESTAMP DEFAULT NOW(),
    claimed_at     TIMESTAMP,
    INDEX idx_user_id (user_id)
);
```

### 梯度表
```sql
CREATE TABLE federated_gradients (
    id              VARCHAR(64) PRIMARY KEY,
    user_id        VARCHAR(64) NOT NULL,
    task_id        VARCHAR(64) NOT NULL,
    model_version  VARCHAR(32) NOT NULL,
    round          INT NOT NULL,
    data           BYTEA NOT NULL, -- 加密梯度数据
    metadata       JSONB NOT NULL,
    checksum       VARCHAR(64) NOT NULL,
    verified       BOOLEAN DEFAULT FALSE,
    created_at     TIMESTAMP DEFAULT NOW(),
    INDEX idx_user_task (user_id, task_id),
    INDEX idx_task_round (task_id, round)
);
```

### 全局模型表
```sql
CREATE TABLE federated_models (
    id              VARCHAR(64) PRIMARY KEY,
    task_id        VARCHAR(64) NOT NULL,
    version        VARCHAR(32) NOT NULL,
    round          INT NOT NULL,
    parameters     BYTEA NOT NULL,
    metadata       JSONB NOT NULL,
    checksum       VARCHAR(64) NOT NULL,
    parent_version VARCHAR(32),
    status         VARCHAR(16) DEFAULT 'active',
    created_at     TIMESTAMP DEFAULT NOW(),
    updated_at     TIMESTAMP DEFAULT NOW(),
    INDEX idx_task_version (task_id, version),
    INDEX idx_task_round (task_id, round)
);
```

## 🔐 核心功能

### 1. 梯度协议 (tracker/gradient.go)

**功能**:
- 梯度上传接口
- 梯度压缩（8位量化）
- 梯度加密（AES-GCM）
- 梯度验证（SHA256校验和）
- 梯度稀疏化（Top-k）
- 梯度裁剪（L2范数）

**使用示例**:
```go
// 创建梯度管理器
store := tracker.NewMemoryGradientStore()
manager := tracker.NewGradientManager(store, "encryption-key")

// 上传梯度
req := &tracker.GradientUploadRequest{
    UserID:       "user_001",
    TaskID:       "task_001",
    ModelVersion: "v1.0.0",
    Round:        1,
    Data:         gradients,
    Metadata: tracker.GradientMetadata{
        Samples: 100,
        Quality: 85.5,
    },
}
resp, err := manager.UploadGradient(req)

// 获取梯度
_, data, err := manager.GetGradient(resp.GradientID)
```

### 2. 全局模型聚合 (service/aggregator.go)

**支持算法**:
- **FedAvg**: 标准联邦平均算法
- **FedProx**: 带近端项的FedAvg
- **SCAFFOLD**: 带控制变量的算法
- **AsyncFed**: 异步联邦学习
- **PersonalizedFL**: 个性化联邦学习

**使用示例**:
```go
// 创建聚合服务
modelStore := service.NewMemoryModelStore()
jobStore := service.NewMemoryJobStore()
gradientStore := tracker.NewMemoryGradientStore()
config := service.DefaultAggregatorConfig()

svc := service.NewAggregatorService(modelStore, jobStore, gradientStore, config)

// 创建聚合任务
job, _ := svc.CreateAggregationJob(ctx, "task_001", 1, service.FedAvg, gradientIDs)

// 执行聚合
model, _ := svc.ExecuteAggregation(ctx, job.ID, manager)
```

### 3. 差分隐私 (tracker/privacy.go)

**功能**:
- 噪声注入（高斯/拉普拉斯）
- 隐私预算管理（ε-差分隐私）
- 敏感度计算
- 隐私损失统计
- 安全聚合（Secure Aggregation）

**使用示例**:
```go
// 创建隐私管理器
config := tracker.DefaultPrivacyConfig()
manager := tracker.NewPrivacyManager(config)

// 应用隐私保护
noisyGradients, err := manager.ApplyPrivacyToGradients(
    "user_001",
    gradients,
    "gradient",
)

// 获取隐私报告
report := manager.GetUserPrivacyReport("user_001")
```

### 4. 模型分发 (service/distributor.go)

**功能**:
- 全局模型下发
- 增量更新（Delta更新）
- 版本控制
- 回滚机制
- 自适应分发策略

**分发策略**:
- **FullDistribution**: 全量分发
- **IncrementalDistribution**: 增量分发
- **DeltaDistribution**: 差异分发
- **AdaptiveDistribution**: 自适应分发

**使用示例**:
```go
// 创建分发服务
svc := service.NewDistributorService(modelStore, distStore, nil)

// 注册客户端
svc.RegisterClient(ctx, &service.ClientInfo{
    UserID:         "user_001",
    CurrentVersion: "v0.0.0",
    Capabilities: service.ClientCapabilities{
        SupportsDelta: true,
    },
})

// 分发模型
dist, _ := svc.DistributeModel(ctx, "user_001", "task_001")
```

### 5. 贡献评估 (service/contribution.go)

**评估指标**:
- **Shapley值**: 衡量用户对模型性能提升的贡献
- **影响力分数**: 衡量用户贡献对其他用户的影响
- **数据质量分数**: 基于质量和一致性
- **参与度分数**: 基于贡献频率和数量
- **一致性分数**: 基于贡献时间的稳定性
- **及时性分数**: 基于贡献的及时程度

**使用示例**:
```go
// 创建评估器
evaluator := service.NewContributionEvaluator(repo)

// 评估贡献
evaluation, _ := evaluator.EvaluateContribution(ctx, "user_001", 1)

// 计算激励权重
weight := service.CalculateIncentiveWeight(evaluation)
```

## 📊 贡献度计算

```
┌─────────────────────────────────────────────────────────┐
│ 贡献度分数 = 广告费 × 贡献比例 × 质量分            │
│                                                     │
│ 示例:                                               │
│ 用户收到广告100 AIZC → 贡献度80% → 实际得80 AIZC   │
└─────────────────────────────────────────────────────────┘
```

## 🔒 隐私保护

### 差分隐私参数
- **Epsilon (ε)**: 隐私预算，默认1.0
- **Delta (δ)**: 失败概率，默认1e-5
- **噪声类型**: 高斯噪声或拉普拉斯噪声
- **裁剪范数**: 最大梯度L2范数，默认1.0

### 安全聚合
- 支持多方安全计算
- 掩码机制保护个体梯度
- 阈值解密确保隐私

## ✅ 开发任务

- [x] 贡献追踪
- [x] 隐私处理
- [x] 奖励计算
- [x] 梯度协议
- [x] 全局模型聚合
- [x] 差分隐私
- [x] 模型分发
- [x] 贡献评估
- [x] 单元测试

## 🔗 相关文档

- [ad](../ad/CLAUDE.md) - 广告系统
- [user](../user/CLAUDE.md) - 用户系统
- [RAG](../rag/CLAUDE.md) - RAG引擎

## 📝 测试

运行测试:
```bash
cd backend
go test ./internal/federated/... -v
```

测试覆盖:
- 梯度协议测试
- 模型聚合测试
- 差分隐私测试
- 模型分发测试
- 贡献评估测试
