# OpenClaw 插件系统架构

## 架构概述

OpenClaw 是 GAAS Platform 的边缘计算插件系统，让用户无需购买边缘服务器即可通过插件连接平台资源。

## 核心设计

### 1. AIZC CLI 主控工具

**角色**: AI 开发主控制器（类似 Claude Code / Kilocode）

**功能**:
- 统一调度多个 AI CLI 工具
- 自动化开发工作流
- 智能任务路由

```
AIZC CLI 主控
    ├── Claude CLI 代理
    ├── Gemini CLI 代理
    ├── Kimi CLI 代理
    ├── OpenAI CLI 代理
    └── Windsurf CLI 代理
```

**工作模式**:
```
用户指令 → AIZC CLI 分析 → 路由到最佳 AI CLI → 执行 → 返回结果
```

### 2. OpenClaw 插件系统

**角色**: 边缘计算连接插件

**用户场景**:
```
用户自有设备 + OpenClaw 插件 → 连接 GAAS 平台 → 使用 AIZC CLI 资源
```

**核心组件**:
- **Plugin Client**: 用户端部署的 OpenClaw 客户端
- **Plugin Server**: 平台端的插件管理服务
- **Resource Gateway**: 资源访问网关
- **Wallet Integration**: 钱包支付集成

### 3. 钱包集成

**功能**:
- AI Token 支付（AIT/AIZC）
- 云服务费用结算
- API 调用费用
- 平台服务费用
- 投资资金管理

**支付流程**:
```
OpenClaw Agent 发起请求
    ↓
检查钱包余额
    ↓
扣除 AIZC/支付费用
    ↓
执行服务
    ↓
矿工获得 AIT 收益（30天锁定）
```

## 技术架构

```
┌─────────────────────────────────────────────────────────────┐
│                    GAAS Platform 云端                        │
├─────────────────────────────────────────────────────────────┤
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   AIZC CLI   │  │   Plugin     │  │    Wallet    │      │
│  │   主控服务    │  │   Server     │  │   Service    │      │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘      │
│         │                 │                  │              │
│         └─────────────────┴──────────────────┘              │
│                           │                                 │
└───────────────────────────┼─────────────────────────────────┘
                            │ 插件协议
┌───────────────────────────┼─────────────────────────────────┐
│                    用户边缘设备                              │
│              ┌────────────┴────────────┐                   │
│              │      OpenClaw 插件       │                   │
│              │  ┌─────────────────────┐ │                   │
│              │  │   Plugin Client     │ │                   │
│              │  │   - CLI 代理管理     │ │                   │
│              │  │   - 任务本地执行     │ │                   │
│              │  │   - 资源缓存         │ │                   │
│              │  └─────────────────────┘ │                   │
│              │  ┌─────────────────────┐ │                   │
│              │  │   Wallet Client     │ │                   │
│              │  │   - 签名交易         │ │                   │
│              │  │   - 余额查询         │ │                   │
│              │  └─────────────────────┘ │                   │
│              └───────────────────────────┘                   │
└─────────────────────────────────────────────────────────────┘
```

## API 设计

### 插件注册
```
POST /api/v1/openclaw/plugins/register
{
    "name": "user-edge-device-1",
    "endpoint": "https://user-device.example.com",
    "capabilities": ["claude", "gemini", "kimi"],
    "wallet_address": "0x..."
}
```

### AIZC CLI 任务分发
```
POST /api/v1/openclaw/tasks
{
    "type": "code_generation",
    "description": "实现用户认证模块",
    "context": {...},
    "preferred_cli": "claude"
}
```

### 钱包支付
```
POST /api/v1/openclaw/payments
{
    "from": "user_wallet",
    "service": "ai_token_consumption",
    "amount": "100",
    "token": "AIT"
}
```

## 业务逻辑

### 1. CLI 路由策略

```go
func RouteTask(task *Task) (CLIType, error) {
    // 1. 检查用户首选 CLI
    if task.PreferredCLI != "" && isAvailable(task.PreferredCLI) {
        return task.PreferredCLI, nil
    }

    // 2. 基于任务类型路由
    switch task.Type {
    case "code_generation":
        return selectBestCodeCLI(task)
    case "analysis":
        return selectBestAnalysisCLI(task)
    case "creative":
        return selectBestCreativeCLI(task)
    }

    // 3. 基于价格路由
    return selectCheapestCLI(task)
}
```

### 2. 矿工收益结算

```go
func (s *Service) CalculateEarnings(pluginID string, usage Usage) (*Earnings, error) {
    // 1. 计算基础消耗
    baseCost := calculateCost(usage)

    // 2. 从用户钱包扣除 AIZC
    if err := s.walletService.Transfer(userWallet, platformWallet, baseCost); err != nil {
        return nil, err
    }

    // 3. 计算矿工收益（AIT）
    minerEarnings := baseCost * 0.9 // 90% 给矿工

    // 4. 创建锁定记录（30天）
    return s.earningsService.CreateLockedEarnings(pluginID, minerEarnings)
}
```

### 3. 自动支付流程

```go
func (s *Service) AutoPayForService(ctx context.Context, req *AutoPayRequest) error {
    // 1. 检查余额
    balance, err := s.walletService.GetBalance(req.WalletAddress)
    if err != nil || balance.Cmp(req.Amount) < 0 {
        return ErrInsufficientBalance
    }

    // 2. 签名交易（用户端签名）
    tx, err := s.walletService.CreateTransaction(req)
    if err != nil {
        return err
    }

    // 3. 链上确认
    if err := s.walletService.SubmitTransaction(ctx, tx); err != nil {
        return err
    }

    // 4. 记录支付
    return s.recordPayment(req, tx.Hash)
}
```

## 开发状态

### 已完成 ✅
- [x] Plugin 基础架构 (2,137 行代码)
- [x] 插件注册/连接/心跳
- [x] 任务分发系统
- [x] Worker/Master 角色管理
- [x] 数据库存储层

### 进行中 🟡
- [ ] 钱包集成服务
- [ ] AIZC CLI 路由逻辑
- [ ] 自动支付实现
- [ ] 收益结算系统

### 待开发 ⏳
- [ ] CLI 代理管理器
- [ ] 多 CLI 协调器
- [ ] 投资模块集成

## 下一步开发任务

**优先级 P1**:
1. 实现 WalletService 集成
2. 完成 Payment API 端点
3. 实现收益结算逻辑

**优先级 P2**:
4. 开发 CLI 路由策略
5. 实现任务队列管理
6. 添加支付回调机制

---

**最后更新**: 2026-03-26
**版本**: v1.0.0
