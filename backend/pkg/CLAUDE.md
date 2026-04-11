# GAAS Platform - Shared Libraries (pkg/)

> 版本: v1.0 | 更新: 2026-03-30 | 状态: ✅

## 概述

`pkg/` 目录包含 GAAS 平台后端共享库，提供跨模块的通用功能，避免代码重复。

## 目录结构

```
backend/pkg/
├── reward/         # 收益计算
├── usage/          # 使用追踪
├── router/         # 路由策略
└── k8srunner/      # K8S 运行器
```

## 模块说明

### 1. pkg/reward - 收益计算

统一的收益计算服务，用于矿工收益、联邦学习奖励、代币分配等场景。

```go
import "gaas-platform/backend/pkg/reward"

// 创建计算器
calc := reward.NewCalculator(reward.CalculatorConfig{
    PlatformFeeRate:  0.2,  // 平台收取 20%
    LockDurationDays: 30,   // 锁定 30 天
    MinPayoutAmount:  1000,
    TokenDecimals:    8,
})

// 计算收益
result, err := calc.Calculate(ctx, reward.CalculationInput{
    EntityID:   "miner-001",
    EntityType: "miner",
    Amount:     100,
    UnitPrice:  10,
    BonusMultiplier: 1.5,
})

// 结果
// result.GrossAmount  // 总金额
// result.PlatformFee  // 平台费用
// result.NetAmount    // 净收益
// result.UnlockTime   // 解锁时间
```

### 2. pkg/usage - 使用追踪

统一的使用量追踪服务，用于计费、统计、限流等场景。

```go
import "gaas-platform/backend/pkg/usage"

// 创建追踪器
tracker := usage.NewTracker(usage.DefaultConfig(), nil)
defer tracker.Stop()

// 记录使用
type TrackSimple(ctx, "user-001", "user", "api_call", 1, "requests")

// 查询使用记录
records, err := tracker.Query(ctx, usage.QueryFilter{
    EntityID:   "user-001",
    EntityType: "user",
    Resource:   "api_call",
})

// 获取聚合统计
agg, err := tracker.GetAggregation(ctx, "user-001", "user", "api_call", "day", startTime, endTime)
```

### 3. pkg/router - 路由策略

智能路由和负载均衡策略，用于矿工路由、API网关、服务发现等场景。

```go
import "gaas-platform/backend/pkg/router"

// 创建路由器
r := router.NewRouter(router.RouterConfig{
    Strategy: router.StrategyWeighted,
}, nil)

// 添加节点
r.AddNode(&router.BaseNode{
    ID:      "miner-001",
    Address: "10.0.0.1:8080",
    Weight:  1.0,
    Latency: 50 * time.Millisecond,
    Load:    0.3,
    Healthy: true,
})

// 路由到节点
node, err := r.Route(ctx, "request-key")

// 策略支持
// - StrategyRoundRobin    轮询
// - StrategyWeighted      加权
// - StrategyLeastLatency  最低延迟
// - StrategyLeastLoad     最低负载
// - StrategyRandom        随机
// - StrategyConsistentHash 一致性哈希
```

### 4. pkg/k8srunner - K8S 运行器

统一的 Kubernetes Pod/VM 生命周期管理，用于矿工部署、AI模型服务、视频处理等场景。

```go
import "gaas-platform/backend/pkg/k8srunner"

// 创建运行器
runner, err := k8srunner.NewRunner(k8srunner.RunnerConfig{
    Namespace:    "default",
    DefaultCPU:   "2",
    DefaultMemory: "4Gi",
})

// 创建 Pod
status, err := runner.CreatePod(ctx, k8srunner.PodSpec{
    Name:    "ai-model-001",
    Image:   "gaas/ai-model:latest",
    CPU:     "4",
    Memory:  "8Gi",
    GPU:     1,
    GPUType: "nvidia.com/gpu",
    Env: map[string]string{
        "MODEL_NAME": "gpt-4",
    },
})

// 获取 Pod 状态
status, err = runner.GetPod(ctx, "ai-model-001")

// 等待 Pod 就绪
err = runner.WaitForPodReady(ctx, "ai-model-001", 5*time.Minute)

// 删除 Pod
err = runner.DeletePod(ctx, "ai-model-001")
```

## 使用原则

1. **单一职责** - 每个 pkg 只负责一个领域
2. **接口设计** - 定义清晰的接口，便于测试和替换
3. **配置化** - 通过 Config 结构体进行配置
4. **错误处理** - 返回详细的错误信息
5. **上下文支持** - 所有方法接受 context.Context

## 迁移计划

### 已替换的模块代码

| 原位置 | 新位置 | 状态 |
|--------|--------|------|
| `miner/v2/reward/calculator.go` | `pkg/reward/calculator.go` | ✅ 已创建 |
| `miner/earnings/calculator.go` | `pkg/reward/calculator.go` | 🔄 待迁移 |
| `federated/service/calculator.go` | `pkg/reward/calculator.go` | 🔄 待迁移 |
| `miner/v2/gateway/usage_tracker.go` | `pkg/usage/tracker.go` | ✅ 已创建 |
| `miner/v2/router/strategy.go` | `pkg/router/strategy.go` | ✅ 已创建 |
| `workspace/router/router.go` | `pkg/router/strategy.go` | 🔄 待迁移 |
| `harvester/service/vm.go` | `pkg/k8srunner/runner.go` | 🔄 待迁移 |
| `aizc/pod/manager.go` | `pkg/k8srunner/runner.go` | 🔄 待迁移 |
| `miner/v2/deployment/vm_manager.go` | `pkg/k8srunner/runner.go` | 🔄 待迁移 |

## 相关文档

- [后端架构优化报告](../../docs/BACKEND_ARCHITECTURE_OPTIMIZATION.md)
- [收益计算设计](reward/calculator.go)
- [使用追踪设计](usage/tracker.go)
- [路由策略设计](router/strategy.go)
- [K8S运行器设计](k8srunner/runner.go)
