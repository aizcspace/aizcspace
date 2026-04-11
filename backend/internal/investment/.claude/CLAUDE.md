# Investment 模块 - 投资管理

## 模块概述

Investment 模块提供投资组合管理和量化交易功能。支持资产配置、风险管理、回测分析和自动交易。

**核心特性**:
- 投资组合管理
- 资产配置优化
- 风险评估和控制
- 回测和模拟
- 自动交易执行

## 核心功能

### 1. 组合管理
管理投资组合和持仓。

**技术实现**:
```go
type PortfolioService struct {
    repo repository.PortfolioRepository
    dex  *dex.Service
}

func (s *PortfolioService) CreatePortfolio(ctx context.Context, req *CreatePortfolioRequest) (*Portfolio, error) {
    // 创建投资组合
    // 初始化资产配置
    // 设置风险参数
}
```

### 2. 资产配置
优化资产配置策略。

### 3. 风险管理
评估和控制投资风险。

### 4. 回测分析
回测投资策略的历史表现。

### 5. 自动交易
自动执行交易策略。

## 技术架构

### 依赖模块
- dex: DEX 交易
- domain: 投资模型

### 被依赖模块
- frontend/investment: 投资界面

### 数据流
```
策略定义 → 回测验证 → 资产配置 → 自动交易 → 绩效评估
```

## API 接口

### HTTP 接口
```
POST   /api/v1/investment/portfolios        创建组合
GET    /api/v1/investment/portfolios        查询组合列表
POST   /api/v1/investment/backtest          回测策略
POST   /api/v1/investment/rebalance         再平衡
GET    /api/v1/investment/performance       查询绩效
```

## 配置说明

```yaml
investment:
  portfolio:
    max_assets: 50
    rebalance_threshold: 0.05
  risk:
    max_drawdown: 0.2
    var_confidence: 0.95
  trading:
    auto_execute: true
    slippage: 0.001
```

## 部署要求

- 端口: 内部服务
- 副本数: 2
- 资源限制: CPU 2 核, 内存 4GB

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 组合管理、回测准确性
- 性能测试: 回测速度、交易延迟

## 相关文档

- [DEX 模块](../dex/.claude/CLAUDE.md)
- [前端投资界面](../../../frontend/src/features/console/investment/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
